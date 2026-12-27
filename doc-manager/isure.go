package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

// ---- scaffold: data-driven insurer certificate templates -------------------
// Add a new insurer by adding an entry to data/isure-templates.json + its logo.

type isureColumn struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}
type isureNote struct {
	Text  string `json:"text"`
	Style string `json:"style"` // normal | center | box
}
type isureTemplate struct {
	Name        string        `json:"name"`
	Logo        string        `json:"logo"`
	DateAlign   string        `json:"date_align"`
	Addressee   []string      `json:"addressee"`
	Subject     string        `json:"subject"`
	Body        string        `json:"body"`
	DateLine    string        `json:"date_line"`
	Columns     []isureColumn `json:"columns"`
	Notes       []isureNote   `json:"notes"`
	Signature   []string      `json:"signature"`
	BottomImage string        `json:"bottom_image"`
}

var isureTemplates map[string]isureTemplate

// co-brand (customer) logos offered when generating a certificate
var brandLogos = []gin.H{
	{"key": "", "name": "ללא לוגו לקוח"},
	{"key": "/static/img/tako-sinai.png", "name": "טאקו סיני"},
	{"key": "/static/img/taco.png", "name": "טאקו"},
}

func loadIsureTemplates() {
	b, err := os.ReadFile("data/isure-templates.json")
	if err != nil {
		log.Fatalf("isure-templates: %v", err)
	}
	if err := json.Unmarshal(b, &isureTemplates); err != nil {
		log.Fatalf("isure-templates parse: %v", err)
	}
}

func insurerList() []gin.H {
	out := []gin.H{}
	for _, k := range []string{"menora", "ayalon", "hachshara"} {
		if t, ok := isureTemplates[k]; ok {
			out = append(out, gin.H{"key": k, "name": t.Name, "logo": t.Logo})
		}
	}
	// any additional templates beyond the known order
	for k, t := range isureTemplates {
		if k != "menora" && k != "ayalon" && k != "hachshara" {
			out = append(out, gin.H{"key": k, "name": t.Name, "logo": t.Logo})
		}
	}
	return out
}

// GET /isure-certs — list + generate
func isurePage(c *gin.Context) { isureRender(c, "isure", "אישורי ביטוח — תבניות") }

// GET /isure-certs/created — generate + list certificates issued for policies
func isureCreatedPage(c *gin.Context) { isureRender(c, "isure_created", "אישורי ביטוח — אישורים שהופקו") }

func isureRender(c *gin.Context, page, title string) {
	d := base(page, title)
	d["certs"] = query(`SELECT token,insurer,employee_name,passport,policy_no,start_date,end_date,created_at FROM isure_certificates ORDER BY id DESC LIMIT 100`)
	d["insurers"] = insurerList()
	d["brandLogos"] = brandLogos
	d["base"] = cfg.Server.PublicBaseURL
	c.HTML(http.StatusOK, "layout.html", d)
}

// GET /isure/:token — rendered certificate in the real insurer letter format
func isureViewPage(c *gin.Context) {
	rows := query(`SELECT * FROM isure_certificates WHERE token=?`, c.Param("token"))
	if len(rows) == 0 {
		c.String(404, "האישור לא נמצא")
		return
	}
	renderIsure(c, rows[0], false)
}

// GET /isure-certs/preview/:key — preview a template with demo data (web + phone via ?phone=1)
func isurePreviewPage(c *gin.Context) {
	key := c.Param("key")
	if _, ok := isureTemplates[key]; !ok {
		c.String(404, "תבנית אישור לא נמצאה")
		return
	}
	demo := map[string]interface{}{
		"insurer": key, "employee_name": "IVAN PETROV", "passport": "AB1385251",
		"kp_no": "9731770632", "policy_no": "POL-2026-0001",
		"start_date": "01/01/2026", "end_date": "31/12/2026",
		"brand_logo": "/static/img/tako-sinai.png", "created_at": now(),
	}
	renderIsure(c, demo, c.Query("phone") != "")
}

// renderIsure builds the letter from the insurer template + certificate data.
func renderIsure(c *gin.Context, cert map[string]interface{}, phone bool) {
	ins := str(cert["insurer"])
	t, ok := isureTemplates[ins]
	if !ok {
		c.String(500, "תבנית אישור חסרה עבור "+ins)
		return
	}
	start, end := str(cert["start_date"]), str(cert["end_date"])
	sub := func(s string) string {
		s = strings.ReplaceAll(s, "{{start}}", start)
		return strings.ReplaceAll(s, "{{end}}", end)
	}
	// ordered table cells in the insurer's column order
	cells := []gin.H{}
	for _, col := range t.Columns {
		cells = append(cells, gin.H{"label": col.Label, "value": str(cert[col.Key])})
	}
	notes := []gin.H{}
	for _, n := range t.Notes {
		notes = append(notes, gin.H{"text": sub(n.Text), "style": n.Style})
	}
	c.HTML(http.StatusOK, "isure-view.html", gin.H{
		"title":       "אישור ביטוח — " + t.Name,
		"t":           t,
		"cert":        cert,
		"brandLogo":   str(cert["brand_logo"]),
		"bodyText":    sub(t.Body),
		"dateLine":    sub(t.DateLine),
		"cells":       cells,
		"notes":       notes,
		"phone":       phone,
	})
}

// POST /api/v1/isure — generate a certificate (called from Perla or UI)
func apiCreateIsure(c *gin.Context) {
	var in struct {
		Insurer      string `json:"insurer"`
		EmployeeID   int    `json:"employee_id"`
		EmployerID   int    `json:"employer_id"`
		EmployeeName string `json:"employee_name"`
		Passport     string `json:"passport"`
		KpNo         string `json:"kp_no"`
		PolicyNo     string `json:"policy_no"`
		StartDate    string `json:"start_date"`
		EndDate      string `json:"end_date"`
		BrandLogo    string `json:"brand_logo"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if _, ok := isureTemplates[in.Insurer]; !ok {
		c.JSON(400, gin.H{"error": "unknown insurer: " + in.Insurer})
		return
	}
	token := newToken()
	_, err := db.Exec(`INSERT INTO isure_certificates(token,insurer,employee_id,employer_id,employee_name,passport,kp_no,policy_no,start_date,end_date,brand_logo,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`,
		token, in.Insurer, in.EmployeeID, in.EmployerID, in.EmployeeName, in.Passport, in.KpNo, in.PolicyNo, in.StartDate, in.EndDate, in.BrandLogo, now())
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"token": token, "isure_url": cfg.Server.PublicBaseURL + "/isure/" + token})
}

// GET /api/v1/isure/:token — fetch certificate data
func apiIsureByToken(c *gin.Context) {
	rows := query(`SELECT token,insurer,employee_name,passport,kp_no,policy_no,start_date,end_date,created_at FROM isure_certificates WHERE token=?`, c.Param("token"))
	if len(rows) == 0 {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}
	c.JSON(200, rows[0])
}
