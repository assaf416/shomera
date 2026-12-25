package main

import (
	"html/template"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

var cfg *Config

func isMobileUA(ua string) bool {
	ua = strings.ToLower(ua)
	for _, k := range []string{"mobi", "android", "iphone", "ipod", "windows phone"} {
		if strings.Contains(ua, k) {
			return true
		}
	}
	return false
}

// base assembles the shared template data (user, dir/theme, translate context).
func base(page, title string) gin.H {
	u := currentUser()
	dir := "rtl"
	if u.Language == "English" {
		dir = "ltr"
	}
	return gin.H{"user": u, "lang": u.Language, "dir": dir, "schema": u.Schema, "page": page, "title": title}
}

func main() {
	cfg = loadConfig("config.yml")
	initDB(cfg.Database.Path)

	r := gin.Default()
	r.SetFuncMap(template.FuncMap{
		"t": func(lang, he string) string { return translate(he, lang) },
		"dict": func(kv ...interface{}) map[string]interface{} {
			o := map[string]interface{}{}
			for i := 0; i+1 < len(kv); i += 2 {
				o[kv[i].(string)] = kv[i+1]
			}
			return o
		},
		"list": func(items ...interface{}) []interface{} { return items },
	})
	r.LoadHTMLGlob("templates/*.html")
	r.Static("/static", "./static")

	// root -> device-appropriate home (mirrors Rails redirect_to "/mobile/home")
	r.GET("/", func(c *gin.Context) {
		if isMobileUA(c.GetHeader("User-Agent")) {
			c.Redirect(http.StatusFound, "/mobile/home")
		} else {
			c.Redirect(http.StatusFound, "/web/home")
		}
	})

	// settings
	r.GET("/web/set_theme", func(c *gin.Context) { setUserField("schema", c.Query("theme")); back(c) })
	r.GET("/web/set_language", func(c *gin.Context) { setUserField("language", c.Query("language")); back(c) })

	// ---- WEB (desktop) ----
	r.GET("/web/home", webHome)
	r.GET("/web/employees", webEmployees)
	r.GET("/web/employee", webEmployee)
	r.GET("/web/new_employee", webNewEmployee)
	r.GET("/web/policies", webPolicies)
	r.GET("/web/aggrements", webAggrements)
	r.GET("/web/medical_forms", webMedicalForms)
	r.GET("/web/injury_reports", webInjuryReports)
	r.GET("/web/documents", webDocuments)
	r.GET("/web/search", webSearch)

	// ---- MOBILE ----
	r.GET("/mobile/home", mobileHome)
	r.GET("/mobile/employees", mobileEmployees)
	r.GET("/mobile/employee", mobileEmployee)
	r.GET("/mobile/policies", mobilePolicies)
	r.GET("/mobile/aggrements", mobileAggrements)
	r.GET("/mobile/medical_forms", mobileMedicalForms)
	r.GET("/mobile/injury_reports", mobileInjuryReports)
	r.GET("/mobile/documents", mobileDocuments)
	r.GET("/mobile/messages", mobileMessages)
	r.GET("/mobile/search", mobileSearch)

	addr := ":" + cfg.Server.Port
	log.Printf("🚀 client-portal on %s  (perla=%s demo=%v)", addr, cfg.Perla.BaseURL, cfg.DemoMode)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}

func back(c *gin.Context) {
	ref := c.GetHeader("Referer")
	if ref == "" {
		ref = "/web/home"
	}
	c.Redirect(http.StatusFound, ref)
}

// filterPolicies groups by the Hebrew status used across the Perla API.
func policiesByView(pols []map[string]interface{}, view string) (string, []map[string]interface{}) {
	status := map[string]string{
		"open": "פתיחה", "to_renew": "בקשת חידוש", "to_cancel": "בקשת ביטול",
		"active": "פעילה", "cancelled": "מבוטלת", "pending": "בברור", "rejected": "נדחה",
	}
	header := map[string]string{
		"open": "פוליסות לפתיחה", "to_renew": "פוליסות לחידוש", "to_cancel": "פוליסות לביטול",
		"active": "פוליסות פעילות", "cancelled": "פוליסות מבוטלות", "pending": "פוליסות בברור", "rejected": "פוליסות שנדחו",
	}
	if view == "" {
		view = "open"
	}
	want := status[view]
	out := []map[string]interface{}{}
	for _, p := range pols {
		s := str(p["status"])
		if s == want || (view == "to_renew" && s == "בקשת חידוש ברצף") {
			out = append(out, p)
		}
	}
	return header[view], out
}

func str(v interface{}) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
