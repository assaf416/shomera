package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

var injuryTemplates map[string]json.RawMessage

func loadInjuryTemplates() {
	b, err := os.ReadFile("data/injury-templates.json")
	if err != nil {
		log.Fatalf("injury-templates: %v", err)
	}
	if err := json.Unmarshal(b, &injuryTemplates); err != nil {
		log.Fatalf("injury-templates parse: %v", err)
	}
}

func injuryTemplateList() []gin.H {
	out := []gin.H{}
	for k, raw := range injuryTemplates {
		var t struct {
			Name string `json:"name"`
		}
		_ = json.Unmarshal(raw, &t)
		out = append(out, gin.H{"key": k, "name": t.Name})
	}
	return out
}

// answers map used by the overlay engine, built from a stored injury_forms row.
func injuryAnswers(r map[string]interface{}) gin.H {
	return gin.H{
		"employer_name": str(r["employer_name"]), "employer_phone": str(r["employer_phone"]),
		"employer_fax": str(r["employer_fax"]), "employer_tax_no": str(r["employer_tax_no"]),
		"employer_street": str(r["employer_street"]), "employer_house_no": str(r["employer_house_no"]),
		"employer_city": str(r["employer_city"]), "employer_postal_code": str(r["employer_postal_code"]),
		"employee_first_name": str(r["employee_first_name"]), "employee_last_name": str(r["employee_last_name"]),
		"employee_passport": str(r["employee_passport"]), "employee_kp": str(r["employee_kp"]),
		"employee_occupation": str(r["employee_occupation"]),
		"gender_male":         iff(str(r["gender"]) == "male", "X", ""),
		"gender_female":       iff(str(r["gender"]) == "female", "X", ""),
		"mark_type":           "X",
		"injury_date":         str(r["injury_date"]), "injury_time": str(r["injury_time"]),
		"injury_location": str(r["injury_location"]), "injury_address": str(r["injury_address"]),
		"injury_description": str(r["injury_description"]), "injured_limb": str(r["injured_limb"]),
		"disclaimer": str(r["disclaimer"]), "signed_by": str(r["signed_by"]), "role": str(r["role"]),
		"form_date": str(r["created_at"]), "confirm_date": str(r["signed_at"]),
		"employee_signature": str(r["signature"]), "employer_stamp": str(r["employer_stamp"]),
	}
}

func iff(c bool, a, b string) string {
	if c {
		return a
	}
	return b
}

// GET /injury-forms — list + generate
func injuryPage(c *gin.Context) {
	d := base("injury", "טפסי פגיעה (T-250)")
	d["forms"] = query(`SELECT token,template_key,employee_first_name,employee_last_name,employee_passport,injury_date,status,perla_id,created_at FROM injury_forms ORDER BY id DESC LIMIT 100`)
	d["templates"] = injuryTemplateList()
	d["base"] = cfg.Server.PublicBaseURL
	c.HTML(http.StatusOK, "layout.html", d)
}

// GET /injury-forms/editor?template=t250-2026 — drag editor for field positions
func injuryEditorPage(c *gin.Context) {
	key := c.DefaultQuery("template", "t250-2026")
	tmpl, ok := injuryTemplates[key]
	if !ok {
		c.String(404, "תבנית טופס פגיעה לא נמצאה")
		return
	}
	c.HTML(http.StatusOK, "injury-editor.html", gin.H{
		"title": "עורך טופס פגיעה — " + key, "tmplKey": key, "tmplJSON": tmpl, "templates": injuryTemplateList(),
	})
}

// GET /injury-forms/preview/:key — preview with demo data (web + phone via ?phone=1)
func injuryPreviewPage(c *gin.Context) {
	key := c.Param("key")
	tmpl, ok := injuryTemplates[key]
	if !ok {
		c.String(404, "תבנית לא נמצאה")
		return
	}
	demo := map[string]interface{}{
		"employer_name": "ינאי פרסונל בע\"מ", "employer_phone": "0509910241", "employer_tax_no": "516906864",
		"employer_city": "תל אביב", "employer_street": "הרצל", "employer_house_no": "10", "employer_postal_code": "61000",
		"employee_first_name": "IVAN", "employee_last_name": "PETROV", "employee_passport": "AB1385251",
		"employee_kp": "מנורה - 9731770632", "employee_occupation": "בניין", "gender": "male",
		"injury_date": "01/03/2026", "injury_time": "09:30", "injury_location": "אתר בנייה",
		"injury_address": "רחוב הבניין 5, תל אביב", "injury_description": "נפילה מפיגום בזמן עבודה",
		"injured_limb": "יד ימין", "disclaimer": "הפרטים נכונים", "signed_by": "משה כהן", "role": "מנהל",
		"signed_at": now(), "created_at": now(),
		"signature": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==",
	}
	c.HTML(http.StatusOK, "injury-view.html", gin.H{
		"title": "תצוגה מקדימה — טופס פגיעה", "tmplJSON": tmpl,
		"answers": injuryAnswers(demo), "phone": c.Query("phone") != "", "preview": true,
	})
}

// GET /injury/:token — rendered injury form (overlay over the T-250 image)
func injuryViewPage(c *gin.Context) {
	rows := query(`SELECT * FROM injury_forms WHERE token=?`, c.Param("token"))
	if len(rows) == 0 {
		c.String(404, "הטופס לא נמצא")
		return
	}
	r := rows[0]
	tmpl, ok := injuryTemplates[str(r["template_key"])]
	if !ok {
		c.String(500, "תבנית טופס פגיעה חסרה")
		return
	}
	c.HTML(http.StatusOK, "injury-view.html", gin.H{
		"title": "טופס תביעה לדמי פגיעה", "tmplJSON": tmpl,
		"answers": injuryAnswers(r), "token": str(r["token"]), "perlaID": r["perla_id"],
	})
}

// POST /api/v1/injury-form-templates/:key — editor saves new field coordinates
func apiSaveInjuryTemplate(c *gin.Context) {
	key := c.Param("key")
	if _, ok := injuryTemplates[key]; !ok {
		c.JSON(404, gin.H{"error": "unknown template"})
		return
	}
	raw, err := c.GetRawData()
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	var check map[string]interface{}
	if err := json.Unmarshal(raw, &check); err != nil {
		c.JSON(400, gin.H{"error": "invalid json"})
		return
	}
	injuryTemplates[key] = json.RawMessage(raw)
	b, _ := json.MarshalIndent(injuryTemplates, "", " ")
	if err := os.WriteFile("data/injury-templates.json", b, 0644); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"saved": true, "template": key})
}

type injuryInput struct {
	TemplateKey        string `json:"template_key"`
	EmployeeID         int    `json:"employee_id"`
	EmployerID         int    `json:"employer_id"`
	EmployerName       string `json:"employer_name"`
	EmployerPhone      string `json:"employer_phone"`
	EmployerFax        string `json:"employer_fax"`
	EmployerTaxNo      string `json:"employer_tax_no"`
	EmployerStreet     string `json:"employer_street"`
	EmployerHouseNo    string `json:"employer_house_no"`
	EmployerCity       string `json:"employer_city"`
	EmployerPostalCode string `json:"employer_postal_code"`
	EmployeeFirstName  string `json:"employee_first_name"`
	EmployeeLastName   string `json:"employee_last_name"`
	EmployeePassport   string `json:"employee_passport"`
	EmployeeKp         string `json:"employee_kp"`
	EmployeeOccupation string `json:"employee_occupation"`
	Gender             string `json:"gender"`
	InjuryDate         string `json:"injury_date"`
	InjuryTime         string `json:"injury_time"`
	InjuryLocation     string `json:"injury_location"`
	InjuryAddress      string `json:"injury_address"`
	InjuryDescription  string `json:"injury_description"`
	InjuredLimb        string `json:"injured_limb"`
	Disclaimer         string `json:"disclaimer"`
	SignedBy           string `json:"signed_by"`
	Role               string `json:"role"`
	Signature          string `json:"signature"`
	EmployerStamp      string `json:"employer_stamp"`
	PushToPerla        bool   `json:"push_to_perla"`
}

// POST /api/v1/injury-forms — create a form and optionally push it to the legacy Perla app
func apiCreateInjury(c *gin.Context) {
	var in injuryInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if in.TemplateKey == "" {
		in.TemplateKey = "t250-2026"
	}
	if _, ok := injuryTemplates[in.TemplateKey]; !ok {
		c.JSON(400, gin.H{"error": "unknown template: " + in.TemplateKey})
		return
	}
	token := newToken()
	res, err := db.Exec(`INSERT INTO injury_forms(token,template_key,employee_id,employer_id,
		employer_name,employer_phone,employer_fax,employer_tax_no,employer_street,employer_house_no,employer_city,employer_postal_code,
		employee_first_name,employee_last_name,employee_passport,employee_kp,employee_occupation,gender,
		injury_date,injury_time,injury_location,injury_address,injury_description,injured_limb,disclaimer,
		signed_by,role,signed_at,signature,employer_stamp,status,created_at)
		VALUES(?,?,?,?, ?,?,?,?,?,?,?,?, ?,?,?,?,?,?, ?,?,?,?,?,?,?, ?,?,?,?,?,?,?)`,
		token, in.TemplateKey, in.EmployeeID, in.EmployerID,
		in.EmployerName, in.EmployerPhone, in.EmployerFax, in.EmployerTaxNo, in.EmployerStreet, in.EmployerHouseNo, in.EmployerCity, in.EmployerPostalCode,
		in.EmployeeFirstName, in.EmployeeLastName, in.EmployeePassport, in.EmployeeKp, in.EmployeeOccupation, in.Gender,
		in.InjuryDate, in.InjuryTime, in.InjuryLocation, in.InjuryAddress, in.InjuryDescription, in.InjuredLimb, in.Disclaimer,
		in.SignedBy, in.Role, now(), in.Signature, in.EmployerStamp, "generated", now())
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	resp := gin.H{"token": token, "injury_url": cfg.Server.PublicBaseURL + "/injury/" + token}

	if in.PushToPerla {
		perlaID, perr := pushInjuryToPerla(in)
		if perr != nil {
			resp["perla_error"] = perr.Error()
		} else {
			resp["perla_id"] = perlaID
			db.Exec(`UPDATE injury_forms SET perla_id=?, pushed_at=?, status='pushed' WHERE id=?`, perlaID, now(), id)
		}
	}
	c.JSON(200, resp)
}

// pushInjuryToPerla POSTs to the legacy Rails app's existing  POST /injury_forms.json .
// No Perla code changes required — this calls the endpoint that already exists there.
// When cfg.Perla.BaseURL is empty it's a dry-run (logs the payload, returns id 0).
func pushInjuryToPerla(in injuryInput) (int, error) {
	payload := map[string]interface{}{
		"injury_form": map[string]interface{}{
			"employer_id":        in.EmployerID,
			"employee_id":        in.EmployeeID,
			"injury_date":        in.InjuryDate,
			"injury_time":        in.InjuryTime,
			"injury_description": in.InjuryDescription,
			"injured_limb":       in.InjuredLimb,
			"injury_location":    in.InjuryLocation,
			"injury_address":     in.InjuryAddress,
			"disclaimer":         in.Disclaimer,
			"signed_by":          in.SignedBy,
			"role":               in.Role,
			"signiture":          in.Signature,
			"kp":                 in.EmployeeKp,
		},
	}
	body, _ := json.Marshal(payload)
	if cfg.Perla.BaseURL == "" {
		log.Printf("[perla injury] DRY-RUN (no perla.base_url) payload=%s", string(body))
		return 0, nil
	}
	req, err := http.NewRequest("POST", cfg.Perla.BaseURL+"/injury_forms.json", bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.Perla.APIToken != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.Perla.APIToken)
	}
	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	var out struct {
		ID int `json:"id"`
	}
	json.NewDecoder(resp.Body).Decode(&out)
	log.Printf("[perla injury] POST /injury_forms.json -> %d (perla id %d)", resp.StatusCode, out.ID)
	return out.ID, nil
}

// GET /api/v1/injury-forms/:token — fetch a form
func apiInjuryByToken(c *gin.Context) {
	rows := query(`SELECT * FROM injury_forms WHERE token=?`, c.Param("token"))
	if len(rows) == 0 {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}
	c.JSON(200, rows[0])
}
