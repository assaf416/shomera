package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

// defaultEmployersImportPath — the export the user drops next to the repo.
const defaultEmployersImportPath = "../import data/employers_list.json"

type impAsset struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	DataBase64  string `json:"data_base64"`
	Error       string `json:"error"`
}

type impEmployer struct {
	ID         int                      `json:"id"`
	UID        *string                  `json:"uid"`
	Name       *string                  `json:"name"`
	Address    *string                  `json:"address"`
	Industry   *string                  `json:"industry"`
	Contact    *string                  `json:"contact"`
	Phone      *string                  `json:"phone"`
	Email      *string                  `json:"email"`
	Logo       *impAsset                `json:"logo"`
	Stamp      *impAsset                `json:"stamp"`
	LawyerSig  *impAsset                `json:"lawyer_signiture"`
	Executives []map[string]interface{} `json:"executives"`
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func strField(m map[string]interface{}, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
		}
	}
	return ""
}

// importEmployersList upserts every employer in the export by perla_id, replacing
// its assets and (re)loading its executives into the normalised managers table.
// Returns (employers upserted, managers inserted, assets stored).
func importEmployersList(path string) (int, int, int, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, 0, 0, err
	}
	var payload struct {
		Employers []impEmployer `json:"employers"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return 0, 0, 0, err
	}

	tx, err := db.Begin()
	if err != nil {
		return 0, 0, 0, err
	}
	defer tx.Rollback()

	upEmp, err := tx.Prepare(`
		INSERT INTO employers(perla_id,name,uid,phone,email,contact,industry,address)
		VALUES(?,?,?,?,?,?,?,?)
		ON CONFLICT(perla_id) DO UPDATE SET
			name=excluded.name, uid=excluded.uid, phone=excluded.phone,
			email=excluded.email, contact=excluded.contact,
			industry=excluded.industry, address=excluded.address`)
	if err != nil {
		return 0, 0, 0, err
	}
	defer upEmp.Close()

	upAsset, err := tx.Prepare(`
		INSERT INTO employer_assets(employer_id,kind,filename,content_type,data_base64)
		VALUES(?,?,?,?,?)
		ON CONFLICT(employer_id,kind) DO UPDATE SET
			filename=excluded.filename, content_type=excluded.content_type, data_base64=excluded.data_base64`)
	if err != nil {
		return 0, 0, 0, err
	}
	defer upAsset.Close()

	var nEmp, nMgr, nAsset int
	for _, e := range payload.Employers {
		if _, err := upEmp.Exec(e.ID, deref(e.Name), deref(e.UID), deref(e.Phone),
			deref(e.Email), deref(e.Contact), deref(e.Industry), deref(e.Address)); err != nil {
			return nEmp, nMgr, nAsset, fmt.Errorf("employer %d: %w", e.ID, err)
		}
		var empID int
		if err := tx.QueryRow(`SELECT id FROM employers WHERE perla_id=?`, e.ID).Scan(&empID); err != nil {
			return nEmp, nMgr, nAsset, fmt.Errorf("resolve employer %d: %w", e.ID, err)
		}
		nEmp++

		// assets — only store ones that actually carry image data
		for kind, a := range map[string]*impAsset{"logo": e.Logo, "stamp": e.Stamp, "lawyer_sig": e.LawyerSig} {
			if a == nil || a.DataBase64 == "" {
				continue
			}
			if _, err := upAsset.Exec(empID, kind, a.Filename, a.ContentType, a.DataBase64); err != nil {
				return nEmp, nMgr, nAsset, fmt.Errorf("asset %s for %d: %w", kind, e.ID, err)
			}
			nAsset++
		}

		// executives -> managers (replace the set so re-import is idempotent)
		if _, err := tx.Exec(`DELETE FROM managers WHERE employer_id=?`, empID); err != nil {
			return nEmp, nMgr, nAsset, err
		}
		for _, x := range e.Executives {
			isLawyer := 0
			if v, ok := x["is_lawyer"].(bool); ok && v {
				isLawyer = 1
			}
			if _, err := tx.Exec(`INSERT INTO managers(employer_id,name,name_eng,uid,role,role_eng,email,phone,is_lawyer,lawyer_license)
				VALUES(?,?,?,?,?,?,?,?,?,?)`,
				empID,
				strField(x, "name", "full_name"),
				strField(x, "name_eng", "english_name"),
				strField(x, "uid", "id_number"),
				strField(x, "role", "title", "position"),
				strField(x, "role_eng"),
				strField(x, "email"),
				strField(x, "phone"),
				isLawyer,
				strField(x, "lawyer_license", "license")); err != nil {
				return nEmp, nMgr, nAsset, err
			}
			nMgr++
		}
	}

	if err := tx.Commit(); err != nil {
		return nEmp, nMgr, nAsset, err
	}
	return nEmp, nMgr, nAsset, nil
}

// POST /api/v1/employers/import  {"path": "..."} (optional) — one-shot bulk import.
func apiImportEmployers(c *gin.Context) {
	var in struct {
		Path string `json:"path"`
	}
	_ = c.ShouldBindJSON(&in)
	path := in.Path
	if path == "" {
		path = defaultEmployersImportPath
	}
	emp, mgr, asset, err := importEmployersList(path)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error(), "employers": emp, "managers": mgr, "assets": asset})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "employers": emp, "managers": mgr, "assets": asset})
}
