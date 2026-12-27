package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"perla/shared/messaging"
)

var (
	cfg           *Config
	formTemplates map[string]json.RawMessage
	kpTemplates   map[string]json.RawMessage
	msg           *messaging.Config
)

func newToken() string { b := make([]byte, 16); rand.Read(b); return hex.EncodeToString(b) }
func now() string      { return time.Now().Format("2006-01-02 15:04:05") }

func main() {
	var err error
	cfg, err = loadConfig("config.yml")
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	initDB(cfg.Database.Path)
	loadFormTemplates()
	loadKpTemplates()
	loadIsureTemplates()
	loadInjuryTemplates()
	migrateMessages()
	migrateChangeRequests()
	migrateInvitations()

	// messaging client built from config.yml (self-contained)
	msg = &messaging.Config{}
	msg.SMTP.Host = cfg.SMTP.Host
	msg.SMTP.Port = cfg.SMTP.Port
	msg.SMTP.Username = cfg.SMTP.Username
	msg.SMTP.Password = cfg.SMTP.Password
	msg.SMTP.FromEmail = cfg.SMTP.FromEmail
	msg.SMTP.FromName = cfg.SMTP.FromName
	msg.SMS.Provider = cfg.SMS.Provider
	msg.SMS.Endpoint = cfg.SMS.Endpoint
	msg.SMS.Username = cfg.SMS.Username
	msg.SMS.Token = cfg.SMS.Token
	msg.SMS.Sender = cfg.SMS.Sender
	msg.SMS.MessageParam = cfg.SMS.MessageParam

	r := gin.Default()
	r.SetFuncMap(template.FuncMap{
		"js": func(v interface{}) template.JS { b, _ := json.Marshal(v); return template.JS(b) },
	})
	r.LoadHTMLGlob("templates/*.html")
	r.Static("/static", "./static")
	r.Static("/bg", "../resources/medical-forms-backgrounds")
	r.Static("/kpbg", "../resources/kp-card-backgrounds")
	r.Static("/isurebg", "../resources/isure-assets")
	r.Static("/injurybg", "../resources/injury-backgrounds")
	r.Use(cors(), trackCalls())

	// Pages
	r.GET("/", dashboardPage)
	r.GET("/agreement-templates", agreementTemplatesPage)
	r.GET("/agreement-templates/:id/edit", agreementTemplateEditPage)
	r.GET("/agreement-templates/:id/preview", agreementTemplatePreviewPage)
	r.GET("/agreement-templates/:id/raw", agreementTemplateRaw)
	r.GET("/questions", questionsPage)
	r.GET("/employers", employersPage)
	r.GET("/employers/:id", employerDetailPage)
	r.GET("/employers/:id/asset/:kind", employerAssetFile)
	r.GET("/medical-forms", medicalFormsPage)
	r.GET("/medical-forms/templates", medTemplatesPage)
	r.GET("/medical-forms/editor", medEditorPage)
	r.GET("/medical-forms/preview/:key", medPreviewPage)
	r.GET("/medical-forms/fill-demo/:key", medFillDemoPage)
	r.GET("/signed-agreements", signedAgreementsPage)
	r.GET("/kp-cards", kpCardsPage)
	r.GET("/kp-cards/templates", kpTemplatesPage)
	r.GET("/kp-cards/editor", kpEditorPage)
	r.GET("/kp-cards/preview/:key", kpPreviewPage)
	r.GET("/kp/:token", kpViewPage)
	r.GET("/employer-forms", employerFormsPage)
	r.GET("/employer-forms/edit/:id", formBuilderPage)
	r.GET("/f/:token", formFillPage)
	r.GET("/f/:token/filled", formFilledPage)
	r.GET("/isure-certs", isurePage)
	r.GET("/isure-certs/created", isureCreatedPage)
	r.GET("/isure-certs/preview/:key", isurePreviewPage)
	r.GET("/isure/:token", isureViewPage)
	r.GET("/injury-forms", injuryPage)
	r.GET("/injury-forms/editor", injuryEditorPage)
	r.GET("/injury-forms/preview/:key", injuryPreviewPage)
	r.GET("/injury/:token", injuryViewPage)
	r.GET("/ocr", ocrTestPage)
	r.GET("/api-log", apiLogPage)

	// Token public flows
	r.GET("/m/:token", medFillPage)
	r.GET("/m/:token/signed", medSignedPage)
	r.POST("/api/v1/m/:token", medSubmit)
	r.GET("/a/:token", agrSignPage)
	r.GET("/a/:token/signed", agrSignedPage)
	r.POST("/api/v1/a/:token", agrSubmit)

	// API (called from Perla)
	r.GET("/api/v1/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok", "service": "doc-manager"}) })
	r.POST("/api/v1/medical-forms", apiCreateMedicalForm)                 // create + invite employee
	r.GET("/api/v1/medical-forms/by-token/:token", apiMedicalFormByToken) // pull-back answers+signature
	r.POST("/api/v1/aggrements", apiCreateAggrement)                      // create + invite
	r.GET("/api/v1/aggrements/:token/pdf", apiAggrementPDF)               // download (HTML render)
	r.POST("/api/v1/agreement-templates", apiSaveTemplate)                // editor save
	r.POST("/api/v1/kp-cards", apiCreateKpCard)                           // generate a KP card
	r.GET("/api/v1/kp-cards/:token", apiKpCardByToken)                    // fetch a KP card
	r.POST("/api/v1/kp-card-templates/:key", apiSaveKpTemplate)           // editor: save coords
	r.POST("/api/v1/employer-forms", apiSaveEmployerForm)                 // builder save
	r.POST("/api/v1/employer-forms/:id/send", apiSendEmployerForm)        // invite employee
	r.POST("/api/v1/f/:token", apiSubmitForm)                             // employee submit
	r.POST("/api/v1/medical-forms/templates/upload", apiUploadMedTemplate) // PDF -> stitched PNG -> template
	r.POST("/api/v1/medical-forms/template/:key", apiSaveMedTemplate)      // editor: save field coords
	r.GET("/api/v1/medical-forms/:key/preview.pdf", apiMedPreviewPDF)      // download PDF
	r.GET("/api/v1/medical-forms/:key/erb", apiMedTemplateERB)            // generate Perla .erb partial
	r.POST("/api/v1/isure", apiCreateIsure)                              // generate insurance certificate
	r.GET("/api/v1/isure/:token", apiIsureByToken)                       // fetch certificate
	r.POST("/api/v1/injury-forms", apiCreateInjury)                      // generate injury form (+ push to Perla)
	r.GET("/api/v1/injury-forms/:token", apiInjuryByToken)               // fetch injury form
	r.POST("/api/v1/injury-form-templates/upload", apiUploadInjuryTemplate) // PDF -> new injury template
	r.POST("/api/v1/injury-form-templates/:key", apiSaveInjuryTemplate)  // editor: save coords
	r.POST("/api/v1/kp-card-templates/upload", apiUploadKpTemplate)      // PDF -> new KP card template
	r.POST("/api/v1/ocr/passport", apiOCRPassport)                       // OCR a passport image -> JSON fields
	// Questions admin
	r.POST("/api/v1/questions", apiCreateQuestion)
	r.POST("/api/v1/questions/:id", apiUpdateQuestion)
	r.POST("/api/v1/questions/:id/delete", apiDeleteQuestion)
	// Employer / manager admin
	r.POST("/api/v1/employers", apiCreateEmployer)
	r.POST("/api/v1/employers/:id", apiUpdateEmployer)
	r.POST("/api/v1/employers/:id/managers", apiAddManager)
	r.POST("/api/v1/managers/:mid", apiUpdateManager)
	r.POST("/api/v1/managers/:mid/delete", apiDeleteManager)
	r.POST("/api/v1/employers-import", apiImportEmployers) // one-shot bulk import
	// Agent <-> employer messaging (shared store)
	r.POST("/api/v1/messages", apiMsgSend)
	r.GET("/api/v1/messages", apiMsgThread)
	r.GET("/api/v1/messages/threads", apiMsgThreads)
	// Shared policy change-requests (employer -> agent visibility)
	r.POST("/api/v1/change-requests", apiCRCreate)
	r.GET("/api/v1/change-requests", apiCRList)
	// v2 data-driven documents: spec + preview (HTML) + pdf (download/inline)
	r.GET("/doc-studio", docStudioPage)   // document management UI
	r.GET("/invitations", invitationsPage) // invitation tracking UI
	r.GET("/i/:token", invitationClick)    // public click -> redirect to target
	r.POST("/api/v1/invitations", apiCreateInvitation)
	r.GET("/api/v1/invitations", apiListInvitations)
	r.GET("/api/v2/documents", apiDocsList)
	r.GET("/api/v2/documents/:type", apiDocSpec)
	r.POST("/api/v2/documents/:type/preview", apiDocPreview)
	r.POST("/api/v2/documents/:type/pdf", apiDocPDF)

	addr := ":" + cfg.Server.Port
	log.Printf("🚀 doc-manager on %s  (send=%v) — %d templates, %d questions, %d employers",
		addr, cfg.SendEnabled, dbCount("aggrement_templates"), dbCount("questions"), dbCount("employers"))
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}

func loadFormTemplates() {
	b, err := os.ReadFile("data/form-templates.json")
	if err != nil {
		log.Fatalf("form-templates: %v", err)
	}
	if err := json.Unmarshal(b, &formTemplates); err != nil {
		log.Fatalf("form-templates parse: %v", err)
	}
}

func loadKpTemplates() {
	b, err := os.ReadFile("data/kp-card-templates.json")
	if err != nil {
		log.Fatalf("kp-card-templates: %v", err)
	}
	if err := json.Unmarshal(b, &kpTemplates); err != nil {
		log.Fatalf("kp-card-templates parse: %v", err)
	}
}

// ---------- middleware ----------

func cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Api-Key")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

// trackCalls logs every /api/ request to the api_calls table for debugging.
func trackCalls() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.Next()
			return
		}
		start := time.Now()
		var body []byte
		if c.Request.Body != nil {
			body, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
		}
		if len(body) > 4000 {
			body = body[:4000]
		}
		c.Next()
		dur := time.Since(start).Milliseconds()
		caller := c.ClientIP()
		if ref := c.GetHeader("X-Caller"); ref != "" {
			caller = ref
		}
		db.Exec(`INSERT INTO api_calls(ts,method,path,status,duration_ms,caller,request_body,response_summary)
			VALUES(?,?,?,?,?,?,?,?)`,
			now(), c.Request.Method, c.Request.URL.Path, c.Writer.Status(), dur, caller, string(body),
			fmt.Sprintf("%d bytes", c.Writer.Size()))
	}
}

// fireWebhook notifies the configured consumer (Perla) that something was signed.
// Runs in the background so it never blocks the employee's submit response.
func fireWebhook(event, token string, extra map[string]interface{}) {
	if cfg.Webhook.URL == "" {
		return
	}
	go func() {
		payload := map[string]interface{}{"event": event, "token": token}
		for k, v := range extra {
			payload[k] = v
		}
		b, _ := json.Marshal(payload)
		req, err := http.NewRequest("POST", cfg.Webhook.URL, bytes.NewReader(b))
		if err != nil {
			log.Printf("[webhook] build: %v", err)
			return
		}
		req.Header.Set("Content-Type", "application/json")
		if cfg.Webhook.Secret != "" {
			req.Header.Set("X-Webhook-Secret", cfg.Webhook.Secret)
		}
		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			log.Printf("[webhook] %s %s -> error: %v", event, token, err)
			return
		}
		defer resp.Body.Close()
		log.Printf("[webhook] %s %s -> %d", event, token, resp.StatusCode)
	}()
}

// ---------- messaging helper ----------

func sendInvite(lang, name, phone, email, url, kind string) map[string]string {
	out := map[string]string{}
	var txt, subj, bodyHTML string
	if kind == "medical" {
		txt = fmt.Sprintf("שלום %s, למילוי וחתימה על הצהרת בריאות: %s", name, url)
		subj = "הצהרת בריאות למילוי"
	} else {
		txt = fmt.Sprintf("שלום %s, לחתימה על חוזה העסקה: %s", name, url)
		subj = "חוזה העסקה לחתימה"
	}
	bodyHTML = fmt.Sprintf(`<p dir="rtl">שלום %s,</p><p dir="rtl"><a href="%s">%s</a></p>`, name, url, url)
	if phone != "" {
		if cfg.SendEnabled {
			if _, err := msg.SendSMS(phone, txt); err != nil {
				out["sms"] = "error: " + err.Error()
			} else {
				out["sms"] = "sent"
			}
		} else {
			out["sms"] = "DRY-RUN"
			log.Printf("[DRY-RUN SMS] %s: %s", phone, txt)
		}
	}
	if email != "" {
		if cfg.SendEnabled {
			if err := msg.SendEmail(email, subj, bodyHTML); err != nil {
				out["email"] = "error: " + err.Error()
			} else {
				out["email"] = "sent"
			}
		} else {
			out["email"] = "DRY-RUN"
			log.Printf("[DRY-RUN EMAIL] %s: %s", email, subj)
		}
	}
	return out
}
