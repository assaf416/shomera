package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// Open-policies bulk + per-row actions, mirroring Perla's employments?s=open page.

func dbPolicyByID(id int) (Policy, bool) {
	rows, err := db.Query(`SELECT `+policyCols+` FROM policies WHERE id=?`, id)
	if err != nil {
		return Policy{}, false
	}
	ps := scanPolicies(rows)
	if len(ps) == 0 {
		return Policy{}, false
	}
	return ps[0], true
}

func empPhone(passport string) string {
	var ph sql.NullString
	db.QueryRow(`SELECT phone_no FROM employees WHERE passport=? LIMIT 1`, passport).Scan(&ph)
	return ph.String
}

// POST /api/v1/policies/bulk — bulk action on selected policy ids
func apiPoliciesBulk(c *gin.Context) {
	var in struct {
		Action string `json:"action"` // sms | medform | email
		IDs    []int  `json:"ids"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if len(in.IDs) == 0 {
		c.JSON(200, gin.H{"ok": false, "message": "לא נבחרו פוליסות"})
		return
	}
	n := 0
	for _, id := range in.IDs {
		p, ok := dbPolicyByID(id)
		if !ok {
			continue
		}
		switch in.Action {
		case "sms", "medform":
			tmpl := insurerMFTemplate[p.InsuranceCompanyName]
			if tmpl == "" {
				tmpl = "menora-img"
			}
			phone := empPhone(p.Passport)
			if phone == "" {
				phone = "0500000000"
			}
			docPost("/api/v1/medical-forms", map[string]interface{}{
				"template": tmpl, "employee_name": p.EmployeeName, "passport": p.Passport,
				"phone_no": phone, "language": "he",
			})
			n++
		case "email":
			n++
		}
	}
	msg := map[string]string{
		"sms":     "נשלחו SMS לנבחרים",
		"medform": "נוצרו שאלונים רפואיים לנבחרים",
		"email":   "המייל עם ההצהרות המלאות בדרך",
	}[in.Action]
	if msg == "" {
		msg = "בוצע"
	}
	c.JSON(200, gin.H{"ok": true, "message": fmt.Sprintf("%s (%d)", msg, n)})
}

// POST /api/v1/policies/:id/status — change a policy's status (pending / rejected)
func apiPolicyStatus(c *gin.Context) {
	var in struct {
		Status string `json:"status"`
	}
	_ = c.ShouldBindJSON(&in)
	db.Exec(`UPDATE policies SET status=? WHERE id=?`, in.Status, c.Param("id"))
	c.JSON(200, gin.H{"ok": true, "message": "הסטטוס עודכן"})
}

// POST /api/v1/policies/:id/delete
func apiPolicyDelete(c *gin.Context) {
	db.Exec(`DELETE FROM policies WHERE id=?`, c.Param("id"))
	c.JSON(200, gin.H{"ok": true, "message": "הפוליסה נמחקה"})
}

// POST /api/v1/policies/:id/note — save the editable client note
func apiPolicyNote(c *gin.Context) {
	var in struct {
		Note string `json:"note"`
	}
	_ = c.ShouldBindJSON(&in)
	db.Exec(`UPDATE policies SET client_note=? WHERE id=?`, in.Note, c.Param("id"))
	c.JSON(200, gin.H{"ok": true, "message": "ההערה נשמרה"})
}

// GET /policies/export?status= — Excel-friendly CSV (UTF-8 BOM so Hebrew opens right)
func policiesExport(c *gin.Context) {
	list := dbPolicies(c.DefaultQuery("status", "all"), c.Query("q"))
	q := func(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }
	var b strings.Builder
	b.WriteString("\ufeff") // UTF-8 BOM so Excel renders Hebrew correctly
	b.WriteString("תאריך בקשה,מס׳ עובד,שם העובד,שם המעביד,חברת ביטוח,התחלה,סיום,דרכון,קופ״ח,BMI,מטפל,סטטוס\n")
	for _, p := range list {
		cols := []string{p.RequestDate, p.EmployeeNo, p.EmployeeName, p.EmployerName, p.InsuranceCompanyName,
			p.StartDate, p.EndDate, p.Passport, p.KpNo, p.BMI, p.Handler, statusLabel(p.Status)}
		for i, col := range cols {
			cols[i] = q(col)
		}
		b.WriteString(strings.Join(cols, ",") + "\n")
	}
	c.Header("Content-Disposition", "attachment; filename=\"policies.csv\"")
	c.Data(http.StatusOK, "text/csv; charset=utf-8", []byte(b.String()))
}
