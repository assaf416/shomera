package main

import (
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

const employersPerPage = 30

// GET /employers?q=&page= — searchable, paginated admin list.
func employersPage(c *gin.Context) {
	d := base("employers", "מעסיקים ומנהלים")
	q := strings.TrimSpace(c.Query("q"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}

	// filters
	fLogo := c.Query("logo") == "1"
	fStamp := c.Query("stamp") == "1"
	fExec := c.Query("exec") == "1"

	conds, args := []string{}, []interface{}{}
	if q != "" {
		conds = append(conds, `(e.name LIKE ? OR e.uid LIKE ? OR e.phone LIKE ? OR e.email LIKE ? OR e.contact LIKE ?)`)
		like := "%" + q + "%"
		args = append(args, like, like, like, like, like)
	}
	if fLogo {
		conds = append(conds, `EXISTS(SELECT 1 FROM employer_assets s WHERE s.employer_id=e.id AND s.kind='logo' AND s.data_base64<>'')`)
	}
	if fStamp {
		conds = append(conds, `EXISTS(SELECT 1 FROM employer_assets s WHERE s.employer_id=e.id AND s.kind='stamp' AND s.data_base64<>'')`)
	}
	if fExec {
		conds = append(conds, `EXISTS(SELECT 1 FROM managers m WHERE m.employer_id=e.id)`)
	}
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	// total for pagination
	total := 0
	db.QueryRow(`SELECT COUNT(*) FROM employers e `+where, args...).Scan(&total)
	pages := (total + employersPerPage - 1) / employersPerPage
	if pages < 1 {
		pages = 1
	}
	if page > pages {
		page = pages
	}
	offset := (page - 1) * employersPerPage

	listArgs := append(append([]interface{}{}, args...), employersPerPage, offset)
	emps := query(`
		SELECT e.id, e.name, e.uid, e.phone, e.email, e.contact, e.address, e.industry,
			(SELECT COUNT(*) FROM managers m WHERE m.employer_id=e.id) AS managers_count,
			(SELECT COUNT(*) FROM employer_agreements a WHERE a.employer_id=e.id) AS agreements_count,
			(SELECT COUNT(*) FROM employer_assets s WHERE s.employer_id=e.id) AS assets_count
		FROM employers e `+where+`
		ORDER BY e.name COLLATE NOCASE LIMIT ? OFFSET ?`, listArgs...)

	// preserve active filters in pagination links
	qs := ""
	if fLogo {
		qs += "&logo=1"
	}
	if fStamp {
		qs += "&stamp=1"
	}
	if fExec {
		qs += "&exec=1"
	}

	d["employers"] = emps
	d["q"] = q
	d["fLogo"] = fLogo
	d["fStamp"] = fStamp
	d["fExec"] = fExec
	d["filterQS"] = qs
	d["page"] = "employers"
	d["cur"] = page
	d["pages"] = pages
	d["total"] = total
	d["prev"] = page - 1
	d["next"] = page + 1
	d["hasPrev"] = page > 1
	d["hasNext"] = page < pages
	c.HTML(http.StatusOK, "layout.html", d)
}

// GET /employers/:id — employer detail + manager admin.
func employerDetailPage(c *gin.Context) {
	id := c.Param("id")
	rows := query(`SELECT id,perla_id,name,uid,english_name,address,city,street,industry,contact,phone,email,must_fill_medical_form
		FROM employers WHERE id=?`, id)
	if len(rows) == 0 {
		c.String(404, "מעסיק לא נמצא")
		return
	}
	d := base("employer_detail", "מעסיק")
	d["emp"] = rows[0]
	d["managers"] = query(`SELECT id,name,name_eng,uid,role,role_eng,email,phone,is_lawyer,lawyer_license
		FROM managers WHERE employer_id=? ORDER BY is_lawyer, id`, id)
	d["agreements"] = query(`SELECT a.agreement_no,a.status,a.renew_days,a.policy_end_date,a.signed_at,c.name AS company
		FROM employer_agreements a JOIN insurance_companies c ON c.id=a.insurance_company_id WHERE a.employer_id=?`, id)
	// which branding assets exist (kind only — image bytes are served separately)
	assets := query(`SELECT kind,filename,content_type FROM employer_assets WHERE employer_id=?`, id)
	am := map[string]interface{}{}
	for _, a := range assets {
		am[str(a["kind"])] = a
	}
	d["assets"] = am
	d["assetKinds"] = []gin.H{
		{"key": "logo", "label": "לוגו"},
		{"key": "stamp", "label": "חותמת"},
		{"key": "lawyer_sig", "label": "חתימת עו״ד"},
	}
	c.HTML(http.StatusOK, "layout.html", d)
}

// GET /employers/:id/asset/:kind — serve a stored branding image (data lives base64 in DB).
func employerAssetFile(c *gin.Context) {
	rows := query(`SELECT content_type,data_base64 FROM employer_assets WHERE employer_id=? AND kind=?`,
		c.Param("id"), c.Param("kind"))
	if len(rows) == 0 || str(rows[0]["data_base64"]) == "" {
		c.Status(404)
		return
	}
	ct := str(rows[0]["content_type"])
	if ct == "" {
		ct = "image/jpeg"
	}
	raw, err := base64.StdEncoding.DecodeString(str(rows[0]["data_base64"]))
	if err != nil {
		c.Status(500)
		return
	}
	c.Data(http.StatusOK, ct, raw)
}

// --- write APIs -----------------------------------------------------------

func apiCreateEmployer(c *gin.Context) {
	var in employerInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if strings.TrimSpace(in.Name) == "" {
		c.JSON(400, gin.H{"error": "שם המעסיק חובה"})
		return
	}
	res, err := db.Exec(`INSERT INTO employers(name,uid,english_name,address,city,street,industry,contact,phone,email,must_fill_medical_form)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		in.Name, in.UID, in.EnglishName, in.Address, in.City, in.Street, in.Industry, in.Contact, in.Phone, in.Email, b2i(in.MustFillMedicalForm))
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	c.JSON(200, gin.H{"ok": true, "id": id})
}

func apiUpdateEmployer(c *gin.Context) {
	var in employerInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	_, err := db.Exec(`UPDATE employers SET name=?,uid=?,english_name=?,address=?,city=?,street=?,industry=?,contact=?,phone=?,email=?,must_fill_medical_form=? WHERE id=?`,
		in.Name, in.UID, in.EnglishName, in.Address, in.City, in.Street, in.Industry, in.Contact, in.Phone, in.Email, b2i(in.MustFillMedicalForm), c.Param("id"))
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"ok": true})
}

func apiAddManager(c *gin.Context) {
	var in managerInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if strings.TrimSpace(in.Name) == "" {
		c.JSON(400, gin.H{"error": "שם המנהל חובה"})
		return
	}
	res, err := db.Exec(`INSERT INTO managers(employer_id,name,name_eng,uid,role,role_eng,email,phone,is_lawyer,lawyer_license)
		VALUES(?,?,?,?,?,?,?,?,?,?)`,
		c.Param("id"), in.Name, in.NameEng, in.UID, in.Role, in.RoleEng, in.Email, in.Phone, b2i(in.IsLawyer), in.LawyerLicense)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	c.JSON(200, gin.H{"ok": true, "id": id})
}

func apiUpdateManager(c *gin.Context) {
	var in managerInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	_, err := db.Exec(`UPDATE managers SET name=?,name_eng=?,uid=?,role=?,role_eng=?,email=?,phone=?,is_lawyer=?,lawyer_license=? WHERE id=?`,
		in.Name, in.NameEng, in.UID, in.Role, in.RoleEng, in.Email, in.Phone, b2i(in.IsLawyer), in.LawyerLicense, c.Param("mid"))
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"ok": true})
}

func apiDeleteManager(c *gin.Context) {
	if _, err := db.Exec(`DELETE FROM managers WHERE id=?`, c.Param("mid")); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"ok": true})
}

type employerInput struct {
	Name                string `json:"name"`
	UID                 string `json:"uid"`
	EnglishName         string `json:"english_name"`
	Address             string `json:"address"`
	City                string `json:"city"`
	Street              string `json:"street"`
	Industry            string `json:"industry"`
	Contact             string `json:"contact"`
	Phone               string `json:"phone"`
	Email               string `json:"email"`
	MustFillMedicalForm bool   `json:"must_fill_medical_form"`
}

type managerInput struct {
	Name          string `json:"name"`
	NameEng       string `json:"name_eng"`
	UID           string `json:"uid"`
	Role          string `json:"role"`
	RoleEng       string `json:"role_eng"`
	Email         string `json:"email"`
	Phone         string `json:"phone"`
	IsLawyer      bool   `json:"is_lawyer"`
	LawyerLicense string `json:"lawyer_license"`
}
