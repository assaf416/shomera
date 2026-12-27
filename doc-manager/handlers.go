package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// ---------- helpers ----------

func base(page, title string) gin.H {
	return gin.H{"page": page, "title": title}
}

func rowsToMaps(rows *sql.Rows) []map[string]interface{} {
	cols, _ := rows.Columns()
	out := []map[string]interface{}{}
	for rows.Next() {
		vals := make([]interface{}, len(cols))
		ptrs := make([]interface{}, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		rows.Scan(ptrs...)
		m := map[string]interface{}{}
		for i, c := range cols {
			v := vals[i]
			if b, ok := v.([]byte); ok {
				m[c] = string(b)
			} else {
				m[c] = v
			}
		}
		out = append(out, m)
	}
	return out
}

func query(sqlStr string, args ...interface{}) []map[string]interface{} {
	rows, err := db.Query(sqlStr, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	return rowsToMaps(rows)
}

// ---------- pages ----------

func dashboardPage(c *gin.Context) {
	d := base("home", "דשבורד")
	d["stats"] = gin.H{
		"templates":     dbCount("aggrement_templates"),
		"medforms":      dbCount("medical_forms"),
		"aggrements":    dbCount("aggrements"),
		"employers":     dbCount("employers"),
		"questions":     dbCount("questions"),
		"companies":     dbCount("insurance_companies"),
		"api_calls":     dbCount("api_calls"),
		"medtemplates":  len(formTemplates),
		"kpcards":       dbCount("kp_cards"),
		"isure":         dbCount("isure_certificates"),
	}
	d["companies"] = query(`SELECT name,logo_url FROM insurance_companies ORDER BY id`)
	c.HTML(http.StatusOK, "layout.html", d)
}

func agreementTemplatesPage(c *gin.Context) {
	d := base("templates", "תבניות חוזים")
	lang := strings.TrimSpace(c.Query("lang"))
	year := strings.TrimSpace(c.Query("year"))

	conds, args := []string{}, []interface{}{}
	if lang != "" {
		conds = append(conds, "language=?")
		args = append(args, lang)
	}
	if year != "" {
		conds = append(conds, "year=?")
		args = append(args, year)
	}
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}
	d["templates"] = query(`SELECT id,name,code,language,year FROM aggrement_templates `+where+` ORDER BY year DESC, name`, args...)
	// distinct values for the filter dropdowns (unfiltered, so all options stay available)
	d["langs"] = query(`SELECT DISTINCT language FROM aggrement_templates WHERE language<>'' ORDER BY language`)
	d["years"] = query(`SELECT DISTINCT year FROM aggrement_templates WHERE year IS NOT NULL AND year<>0 ORDER BY year DESC`)
	d["fLang"] = lang
	d["fYear"] = year
	c.HTML(http.StatusOK, "layout.html", d)
}

func agreementTemplateEditPage(c *gin.Context) {
	rows := query(`SELECT id,name,code,language,year,body FROM aggrement_templates WHERE id=?`, c.Param("id"))
	if len(rows) == 0 {
		c.String(404, "תבנית לא נמצאה")
		return
	}
	d := base("template-edit", "עריכת תבנית")
	d["tmpl"] = rows[0]
	c.HTML(http.StatusOK, "layout.html", d)
}

// GET /agreement-templates/:id/raw — the template body served as a standalone HTML doc (for the iframe)
func agreementTemplateRaw(c *gin.Context) {
	rows := query(`SELECT body FROM aggrement_templates WHERE id=?`, c.Param("id"))
	if len(rows) == 0 {
		c.String(404, "תבנית לא נמצאה")
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(str(rows[0]["body"])))
}

// GET /agreement-templates/:id/preview — preview the rendered template (web + phone via ?phone=1)
func agreementTemplatePreviewPage(c *gin.Context) {
	rows := query(`SELECT id,name,code,language,year FROM aggrement_templates WHERE id=?`, c.Param("id"))
	if len(rows) == 0 {
		c.String(404, "תבנית לא נמצאה")
		return
	}
	c.HTML(http.StatusOK, "agr-preview.html", gin.H{
		"title": "תצוגה מקדימה — " + str(rows[0]["name"]),
		"tmpl":  rows[0],
		"phone": c.Query("phone") != "",
	})
}

// GET /signed-agreements — agreement instances and their signing status
func signedAgreementsPage(c *gin.Context) {
	d := base("signedagr", "חוזים חתומים")
	d["agreements"] = query(`SELECT token,employee_name,passport,language,status,created_at,COALESCE(signed_at,'') AS signed_at FROM aggrements ORDER BY id DESC LIMIT 200`)
	c.HTML(http.StatusOK, "layout.html", d)
}

func medicalFormsPage(c *gin.Context) {
	d := base("medforms", "שאלונים רפואיים חתומים")
	d["forms"] = query(`SELECT token,employee_name,passport,language,status,created_at FROM medical_forms ORDER BY id DESC LIMIT 100`)
	d["medtemplates"] = medTemplateList()
	d["base"] = cfg.Server.PublicBaseURL
	c.HTML(http.StatusOK, "layout.html", d)
}

func apiLogPage(c *gin.Context) {
	d := base("apilog", "מעקב קריאות API")
	d["calls"] = query(`SELECT ts,method,path,status,duration_ms,caller,request_body FROM api_calls ORDER BY id DESC LIMIT 200`)
	c.HTML(http.StatusOK, "layout.html", d)
}

// medTemplateList returns {key,title} for the medical overlay templates (for the request dropdown)
func medTemplateList() []gin.H {
	out := []gin.H{}
	for k, raw := range formTemplates {
		var t struct {
			Title string `json:"title"`
		}
		_ = json.Unmarshal(raw, &t)
		out = append(out, gin.H{"key": k, "title": t.Title})
	}
	return out
}

// ---------- medical form token flow ----------

func medFillPage(c *gin.Context) {
	rows := query(`SELECT token,template_key,employee_name,passport,status FROM medical_forms WHERE token=?`, c.Param("token"))
	if len(rows) == 0 {
		c.String(404, "הטופס לא נמצא")
		return
	}
	m := rows[0]
	if m["status"] == "signed" {
		c.Redirect(http.StatusFound, "/m/"+c.Param("token")+"/signed")
		return
	}
	key, _ := m["template_key"].(string)
	tmpl, ok := formTemplates[key]
	if !ok {
		c.String(500, "תבנית טופס חסרה: "+key)
		return
	}
	first, last := splitName(str(m["employee_name"]))
	c.HTML(http.StatusOK, "med-fill.html", gin.H{
		"title":    "מילוי שאלון רפואי",
		"tmplJSON": tmpl,
		"token":    m["token"],
		"postUrl":  "/api/v1/m/" + str(m["token"]),
		"prefill":  gin.H{"employee_name": m["employee_name"], "first_name": first, "last_name": last, "passport": m["passport"]},
	})
}

func medSubmit(c *gin.Context) {
	var body struct {
		Answers   map[string]string `json:"answers"`
		Signature string            `json:"signature"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	// map answers -> the real Perla medical_forms columns
	set := []string{"status='signed'", "signed_at=?", "updated_at=?", "signiture=?"}
	args := []interface{}{now(), now(), body.Signature}
	colset := map[string]bool{}
	for _, col := range medicalFormCols {
		colset[col] = true
	}
	for k, v := range body.Answers {
		if colset[k] {
			set = append(set, k+"=?")
			args = append(args, v)
		}
	}
	args = append(args, c.Param("token"))
	res, err := db.Exec(`UPDATE medical_forms SET `+strings.Join(set, ",")+` WHERE token=?`, args...)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(404, gin.H{"error": "token not found"})
		return
	}
	// notify Perla the form is signed so it can pull the data back
	var empID, employerID int
	db.QueryRow(`SELECT employee_id, employer_id FROM medical_forms WHERE token=?`, c.Param("token")).Scan(&empID, &employerID)
	fireWebhook("medical_form.signed", c.Param("token"), map[string]interface{}{"employee_id": empID, "employer_id": employerID})
	markInvitationCompleted(c.Param("token"))
	c.JSON(200, gin.H{"token": c.Param("token"), "url": "/m/" + c.Param("token") + "/signed"})
}

func medSignedPage(c *gin.Context) {
	rows := query(`SELECT * FROM medical_forms WHERE token=?`, c.Param("token"))
	if len(rows) == 0 {
		c.String(404, "לא נמצא")
		return
	}
	m := rows[0]
	if m["status"] != "signed" {
		c.Redirect(http.StatusFound, "/m/"+c.Param("token"))
		return
	}
	key := str(m["template_key"])
	// rebuild answers map from the columns for the overlay renderer
	ans := gin.H{}
	for _, col := range medicalFormCols {
		if v := str(m[col]); v != "" {
			ans[col] = v
		}
	}
	ans["employee_name"] = m["employee_name"]
	ans["passport"] = m["passport"]
	c.HTML(http.StatusOK, "med-signed.html", gin.H{
		"title": "שאלון חתום", "tmplJSON": formTemplates[key],
		"answers": ans, "signature": m["signiture"], "token": m["token"],
	})
}

// ---------- APIs (called from Perla) ----------

func apiCreateMedicalForm(c *gin.Context) {
	var in struct {
		Template     string `json:"template"`
		EmployeeID   int    `json:"employee_id"`
		EmployerID   int    `json:"employer_id"`
		EmploymentID int    `json:"employment_id"`
		CompanyID    int    `json:"insurance_company_id"`
		EmployeeName string `json:"employee_name"`
		Passport     string `json:"passport"`
		PhoneNo      string `json:"phone_no"`
		Email        string `json:"email"`
		Language     string `json:"language"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if in.Template == "" {
		in.Template = "menora-img"
	}
	if _, ok := formTemplates[in.Template]; !ok {
		c.JSON(400, gin.H{"error": "unknown template: " + in.Template})
		return
	}
	if in.PhoneNo == "" && in.Email == "" {
		c.JSON(400, gin.H{"error": "phone_no or email required"})
		return
	}
	if in.Language == "" {
		in.Language = "he"
	}
	token := newToken()
	_, err := db.Exec(`INSERT INTO medical_forms(token,employee_id,employer_id,employment_id,insurance_company_id,template_key,language,status,employee_name,passport,phone_no,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?, 'pending', ?,?,?,?,?)`,
		token, in.EmployeeID, in.EmployerID, in.EmploymentID, in.CompanyID, in.Template, in.Language,
		in.EmployeeName, in.Passport, in.PhoneNo, now(), now())
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	fill := cfg.Server.PublicBaseURL + "/m/" + token
	delivery := sendInvite(in.Language, in.EmployeeName, in.PhoneNo, in.Email, fill, "medical")
	c.JSON(200, gin.H{"token": token, "fill_url": fill, "signed_url": fill + "/signed", "delivery": delivery})
}

func apiMedicalFormByToken(c *gin.Context) {
	rows := query(`SELECT * FROM medical_forms WHERE token=?`, c.Param("token"))
	if len(rows) == 0 {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}
	c.JSON(200, rows[0]) // all Perla columns + signiture, as the old system expects
}

func apiCreateAggrement(c *gin.Context) {
	var in struct {
		TemplateID   int    `json:"template_id"`
		EmployeeID   int    `json:"employee_id"`
		EmployerID   int    `json:"employer_id"`
		EmployeeName string `json:"employee_name"`
		Passport     string `json:"passport"`
		PhoneNo      string `json:"phone_no"`
		Email        string `json:"email"`
		Language     string `json:"language"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if in.PhoneNo == "" && in.Email == "" {
		c.JSON(400, gin.H{"error": "phone_no or email required"})
		return
	}
	token := newToken()
	_, err := db.Exec(`INSERT INTO aggrements(token,template_id,employer_id,employee_id,passport,employee_name,phone_no,email,language,status,created_at)
		VALUES(?,?,?,?,?,?,?,?,?, 'pending', ?)`,
		token, in.TemplateID, in.EmployerID, in.EmployeeID, in.Passport, in.EmployeeName, in.PhoneNo, in.Email, in.Language, now())
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	sign := cfg.Server.PublicBaseURL + "/a/" + token
	delivery := sendInvite(in.Language, in.EmployeeName, in.PhoneNo, in.Email, sign, "aggrement")
	c.JSON(200, gin.H{"token": token, "sign_url": sign, "pdf_url": cfg.Server.PublicBaseURL + "/api/v1/aggrements/" + token + "/pdf", "delivery": delivery})
}

// apiAggrementPDF renders the template body with the employee/employer merge fields.
// (HTML render now; an HTML->PDF step can wrap this later.)
func apiAggrementPDF(c *gin.Context) {
	html, _, ok := renderAgreement(c.Param("token"), true)
	if !ok {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}
	c.Data(200, "text/html; charset=utf-8", []byte(html))
}

func apiSaveTemplate(c *gin.Context) {
	var in struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		Code     string `json:"code"`
		Language string `json:"language"`
		Year     int    `json:"year"`
		Body     string `json:"body"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if in.ID > 0 {
		db.Exec(`UPDATE aggrement_templates SET name=?,code=?,language=?,year=?,body=?,updated_at=? WHERE id=?`,
			in.Name, in.Code, in.Language, in.Year, in.Body, now(), in.ID)
		c.JSON(200, gin.H{"id": in.ID, "saved": true})
		return
	}
	res, _ := db.Exec(`INSERT INTO aggrement_templates(name,code,language,year,body,updated_at) VALUES(?,?,?,?,?,?)`,
		in.Name, in.Code, in.Language, in.Year, in.Body, now())
	id, _ := res.LastInsertId()
	c.JSON(200, gin.H{"id": id, "saved": true})
}

// ---------- small utils ----------

func str(v interface{}) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func splitName(full string) (string, string) {
	p := strings.Fields(full)
	if len(p) == 0 {
		return "", ""
	}
	if len(p) == 1 {
		return p[0], ""
	}
	return p[0], strings.Join(p[1:], " ")
}
