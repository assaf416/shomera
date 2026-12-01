package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"perla/shared/messaging"
)

// ---------- Overlay form templates (field maps) ----------

var formTemplates map[string]json.RawMessage

func loadFormTemplates() {
	b, err := os.ReadFile("data/form-templates.json")
	if err != nil {
		log.Fatalf("cannot read form-templates.json: %v", err)
	}
	if err := json.Unmarshal(b, &formTemplates); err != nil {
		log.Fatalf("cannot parse form-templates.json: %v", err)
	}
}

// ---------- messaging ----------

var (
	msgCfg      *messaging.Config
	sendEnabled bool
)

func publicBase() string {
	if v := os.Getenv("PUBLIC_BASE_URL"); v != "" {
		return v
	}
	return "http://localhost:3004"
}

// sendFormLinks sends the fill link by SMS and/or email.
// Gated by PERLA_SEND=1 — otherwise it logs a dry-run (so tests never hit live providers).
func sendFormLinks(m MedicalForm, fillURL string) map[string]string {
	out := map[string]string{}
	var smsText, emailSubj, emailBody string
	if m.Language == "en" {
		smsText = fmt.Sprintf("Hello %s, please fill and sign your health declaration: %s", m.EmployeeName, fillURL)
		emailSubj = "Health declaration form"
		emailBody = fmt.Sprintf(`<p>Hello %s,</p><p>Please fill and sign your health declaration:</p><p><a href="%s">%s</a></p>`, m.EmployeeName, fillURL, fillURL)
	} else {
		smsText = fmt.Sprintf("שלום %s, למילוי וחתימה על הצהרת בריאות: %s", m.EmployeeName, fillURL)
		emailSubj = "הצהרת בריאות למילוי"
		emailBody = fmt.Sprintf(`<p dir="rtl">שלום %s,</p><p dir="rtl">למילוי וחתימה על הצהרת הבריאות:</p><p><a href="%s">%s</a></p>`, m.EmployeeName, fillURL, fillURL)
	}

	if m.PhoneNo != "" {
		if sendEnabled && msgCfg != nil {
			if _, err := msgCfg.SendSMS(m.PhoneNo, smsText); err != nil {
				out["sms"] = "error: " + err.Error()
			} else {
				out["sms"] = "sent to " + m.PhoneNo
			}
		} else {
			out["sms"] = "DRY-RUN → " + m.PhoneNo
			log.Printf("[DRY-RUN SMS] to %s: %s", m.PhoneNo, smsText)
		}
	}
	if m.Email != "" {
		if sendEnabled && msgCfg != nil {
			if err := msgCfg.SendEmail(m.Email, emailSubj, emailBody); err != nil {
				out["email"] = "error: " + err.Error()
			} else {
				out["email"] = "sent to " + m.Email
			}
		} else {
			out["email"] = "DRY-RUN → " + m.Email
			log.Printf("[DRY-RUN EMAIL] to %s: %s | %s", m.Email, emailSubj, fillURL)
		}
	}
	return out
}

// ---------- main ----------

func main() {
	godotenv.Load()
	loadFormTemplates()
	initDB("data/platform.db")

	sendEnabled = os.Getenv("PERLA_SEND") == "1"
	if c, err := messaging.Load(""); err != nil {
		log.Printf("⚠️  messaging config not loaded (%v) — SMS/email disabled", err)
	} else {
		msgCfg = c
	}

	funcs := template.FuncMap{
		"js": func(v interface{}) template.JS {
			b, _ := json.Marshal(v)
			return template.JS(b)
		},
	}

	r := gin.Default()
	r.SetFuncMap(funcs)
	r.LoadHTMLGlob("templates/*.html")
	r.Static("/static", "./static")
	r.Static("/bg", "../resources/medical-forms-backgrounds") // real insurer form backgrounds
	r.Use(corsMiddleware())

	// Sidebar pages
	r.GET("/", homeHandler)
	r.GET("/documents", documentsPageHandler)
	r.GET("/medical-forms", medicalFormsPageHandler)
	r.GET("/contracts", contractsPageHandler)

	// Token-based public flow (link sent to the employee)
	r.GET("/m/:token", fillByTokenPage)
	r.GET("/m/:token/signed", signedByTokenPage)
	r.POST("/api/v1/m/:token", submitByTokenHandler)

	// API
	r.GET("/api/v1/health", healthHandler)
	r.GET("/api/v1/documents", getDocumentsHandler)
	r.GET("/api/v1/contracts", getContractsHandler)
	r.GET("/api/v1/medical-forms", func(c *gin.Context) { c.JSON(200, gin.H{"forms": listForms()}) })
	r.GET("/api/v1/medical-forms/template/:key", getTemplateHandler)
	r.POST("/api/v1/medical-forms/request", requestHandler)              // agent/employer -> create + send link
	r.GET("/api/v1/medical-forms/by-token/:token", pullbackHandler)      // old Perla -> pull answers+signature

	port := os.Getenv("PLATFORM_CORE_PORT")
	if port == "" {
		port = "3004"
	}
	log.Printf("🚀 Platform Core on :%s  (%d template(s), send=%v)", port, len(formTemplates), sendEnabled)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// ---------- request (called by agent/employer apps) ----------

type requestInput struct {
	Template     string `json:"template"`
	EmployeeID   int    `json:"employee_id"`
	EmployerID   int    `json:"employer_id"`
	EmployeeName string `json:"employee_name"`
	Passport     string `json:"passport"`
	PhoneNo      string `json:"phone_no"`
	Email        string `json:"email"`
	Language     string `json:"language"`
	Country      string `json:"country"`
}

func requestHandler(c *gin.Context) {
	var in requestInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if in.Template == "" {
		in.Template = "menora-he"
	}
	if _, ok := formTemplates[in.Template]; !ok {
		c.JSON(400, gin.H{"error": "unknown template: " + in.Template})
		return
	}
	if in.PhoneNo == "" && in.Email == "" {
		c.JSON(400, gin.H{"error": "phone_no or email required to deliver the link"})
		return
	}
	lang := in.Language
	if lang == "" {
		lang = langForCountry(in.Country)
	}
	m, err := createForm(MedicalForm{
		Template: in.Template, EmployeeID: in.EmployeeID, EmployerID: in.EmployerID,
		EmployeeName: in.EmployeeName, Passport: in.Passport, PhoneNo: in.PhoneNo,
		Email: in.Email, Language: lang, Country: in.Country, Status: "pending",
	})
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	fillURL := publicBase() + "/m/" + m.Token
	delivery := sendFormLinks(m, fillURL)
	c.JSON(200, gin.H{
		"token":      m.Token,
		"fill_url":   fillURL,
		"signed_url": publicBase() + "/m/" + m.Token + "/signed",
		"status":     m.Status,
		"delivery":   delivery,
	})
}

func splitName(full string) (string, string) {
	parts := strings.Fields(full)
	if len(parts) == 0 {
		return "", ""
	}
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], strings.Join(parts[1:], " ")
}

func langForCountry(country string) string {
	switch country {
	case "israel", "ישראל":
		return "he"
	case "":
		return "he"
	default:
		return "en"
	}
}

// ---------- token-based fill / sign ----------

func fillByTokenPage(c *gin.Context) {
	m, ok := formByToken(c.Param("token"))
	if !ok {
		c.String(404, "הטופס לא נמצא")
		return
	}
	if m.Status == "signed" {
		c.Redirect(http.StatusFound, "/m/"+m.Token+"/signed")
		return
	}
	tmpl, ok := formTemplates[m.Template]
	if !ok {
		tmpl = formTemplates["menora-he"]
	}
	// prefill known fields into the form (split name for forms with first/last slots)
	first, last := splitName(m.EmployeeName)
	prefill := map[string]string{
		"employee_name": m.EmployeeName,
		"first_name":    first,
		"last_name":     last,
		"passport":      m.Passport,
	}
	c.HTML(http.StatusOK, "medical-fill.html", gin.H{
		"title":    "מילוי שאלון רפואי",
		"tmplJSON": tmpl,
		"token":    m.Token,
		"postUrl":  "/api/v1/m/" + m.Token,
		"prefill":  prefill,
	})
}

func submitByTokenHandler(c *gin.Context) {
	var body struct {
		Answers   map[string]string `json:"answers"`
		Signature string            `json:"signature"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	m, ok := submitForm(c.Param("token"), body.Answers, body.Signature)
	if !ok {
		c.JSON(404, gin.H{"error": "token not found"})
		return
	}
	c.JSON(200, gin.H{"token": m.Token, "url": "/m/" + m.Token + "/signed"})
}

func signedByTokenPage(c *gin.Context) {
	m, ok := formByToken(c.Param("token"))
	if !ok {
		c.String(404, "הטופס לא נמצא")
		return
	}
	if m.Status != "signed" {
		c.Redirect(http.StatusFound, "/m/"+m.Token)
		return
	}
	c.HTML(http.StatusOK, "medical-signed.html", gin.H{
		"title":    "שאלון חתום",
		"subJSON":  m,
		"tmplJSON": formTemplates[m.Template],
	})
}

// ---------- pull-back API for the old Perla system ----------

func pullbackHandler(c *gin.Context) {
	// optional shared-secret guard
	if key := os.Getenv("PERLA_API_KEY"); key != "" && c.GetHeader("X-Api-Key") != key {
		c.JSON(401, gin.H{"error": "unauthorized"})
		return
	}
	m, ok := formByToken(c.Param("token"))
	if !ok {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}
	c.JSON(200, gin.H{
		"token":       m.Token,
		"employee_id": m.EmployeeID,
		"employer_id": m.EmployerID,
		"passport":    m.Passport,
		"language":    m.Language,
		"status":      m.Status,
		"answers":     m.Answers,
		"signature":   m.Signature,
		"created_at":  m.CreatedAt,
		"filled_at":   m.FilledAt,
	})
}

// ---------- template / sidebar handlers ----------

func getTemplateHandler(c *gin.Context) {
	t, ok := formTemplates[c.Param("key")]
	if !ok {
		c.JSON(404, gin.H{"error": "template not found"})
		return
	}
	c.Data(200, "application/json; charset=utf-8", t)
}

func homeHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "layout.html", gin.H{"title": "דשבורד", "page": "home"})
}
func documentsPageHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "layout.html", gin.H{"title": "מסמכים וקבצים", "page": "documents"})
}
func medicalFormsPageHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "layout.html", gin.H{
		"title": "שאלונים רפואיים", "page": "medical-forms",
		"forms": listForms(), "base": publicBase(),
	})
}
func contractsPageHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "layout.html", gin.H{"title": "חוזים ותבניות", "page": "contracts"})
}

func healthHandler(c *gin.Context) {
	c.JSON(200, gin.H{"status": "healthy", "service": "platform-core"})
}
func getDocumentsHandler(c *gin.Context) { c.JSON(200, gin.H{"documents": []gin.H{}}) }
func getContractsHandler(c *gin.Context) { c.JSON(200, gin.H{"contracts": []gin.H{}}) }

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Api-Key")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}
