package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// forceMode returns "mobile" when the request's User-Agent is a mobile device,
// so the layout serves the Bulma mobile UI server-side (no flash, works w/o JS).
func forceMode(c *gin.Context) string {
	ua := strings.ToLower(c.GetHeader("User-Agent"))
	for _, k := range []string{"mobi", "android", "iphone", "ipod", "ipad", "blackberry", "iemobile", "opera mini", "windows phone"} {
		if strings.Contains(ua, k) {
			return "mobile"
		}
	}
	return ""
}

// ---------- Models (shaped from the real Perla export) ----------

type InsuranceCompany struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Employer struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	UID     string `json:"uid"`
	City    string `json:"city"`
	PhoneNo string `json:"phone_no"`
	Contact string `json:"contact"`
	Email   string `json:"email"`
}

type Employee struct {
	ID           int    `json:"id"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	Passport     string `json:"passport"`
	Gender       string `json:"gender"`
	BirthDate    string `json:"birth_date"`
	Country      string `json:"country"`
	Occupation   string `json:"occupation"`
	PhoneNo      string `json:"phone_no"`
	City         string `json:"city"`
	Status       string `json:"status"`
	EmployerID   int    `json:"employer_id"`
	EmployerName string `json:"employer_name"`
	KpName       string `json:"kp_name"`
	Email        string `json:"email"`
}

type Policy struct {
	ID                   int    `json:"id"`
	EmployeeID           int    `json:"employee_id"`
	EmployeeName         string `json:"employee_name"`
	EmployerID           int    `json:"employer_id"`
	EmployerName         string `json:"employer_name"`
	InsuranceCompanyName string `json:"insurance_company_name"`
	PolicyNo             string `json:"policy_no"`
	KpNo                 string `json:"kp_no"`
	KpName               string `json:"kp_name"`
	Passport             string `json:"passport"`
	EmployeeNo           string `json:"employee_no"`
	StartDate            string `json:"start_date"`
	EndDate              string `json:"end_date"`
	BMI                  string `json:"bmi"`
	Status               string `json:"status"`
	RequestDate          string `json:"request_date"`
	Signed               bool   `json:"signed"`
	Handler              string `json:"handler"`
	Notes                string `json:"notes"`
	ClientNote           string `json:"client_note"`
}

type Store struct {
	Insurers  []InsuranceCompany `json:"insurance_companies"`
	Employers []Employer         `json:"employers"`
	Employees []Employee         `json:"employees"`
	Policies  []Policy           `json:"policies"`
}


// Policy status metadata: key -> (hebrew label, color)
type statusMeta struct {
	Key   string
	Label string
	Color string // bootstrap contextual + hex for mobile
	Hex   string
}

var policyStatuses = []statusMeta{
	{"open", "בפתיחה", "info", "#018ccf"},
	{"active", "פעילות", "success", "#16a34a"},
	{"renewal", "לחידוש", "primary", "#2563eb"},
	{"pending", "בברור", "secondary", "#64748b"},
	{"cancel_request", "בקשת ביטול", "warning", "#d97706"},
	{"cancelled", "מבוטלות", "danger", "#dc2626"},
	{"rejected", "נדחו", "dark", "#475569"},
}

func statusLabel(key string) string {
	for _, s := range policyStatuses {
		if s.Key == key {
			return s.Label
		}
	}
	return key
}
func statusColor(key string) string {
	for _, s := range policyStatuses {
		if s.Key == key {
			return s.Color
		}
	}
	return "secondary"
}
func statusHex(key string) string {
	for _, s := range policyStatuses {
		if s.Key == key {
			return s.Hex
		}
	}
	return "#64748b"
}

func main() {
	godotenv.Load()
	initDB("data/agent.db")

	funcs := template.FuncMap{
		"statusLabel": statusLabel,
		"statusColor": statusColor,
		"statusHex":   statusHex,
	}

	r := gin.Default()
	r.SetFuncMap(funcs)
	r.LoadHTMLGlob("templates/*.html")
	r.Use(cors())

	// Pages
	r.GET("/", homePage)
	r.GET("/policies", policiesPage)
	r.GET("/employees", employeesPage)
	r.GET("/employee", employeePage)
	r.GET("/employers", employersPage)
	r.GET("/employers/:id", employerDetailPage)
	r.GET("/employers/:id/:assoc", employerAssocPage)
	r.POST("/api/v1/employers", apiEmployerCreate)
	r.POST("/api/v1/employers/:id", apiEmployerUpdate)
	r.POST("/api/v1/employers/:id/delete", apiEmployerDelete)
	r.GET("/api/v1/employers/:id/:assoc", apiEmployerAssoc)
	r.GET("/chat", chatPage)
	r.POST("/chat/send", chatSend)
	r.POST("/api/v1/employee/action", employeeAction)
	r.POST("/api/v1/employee/edit", employeeEdit)
	r.GET("/policies/export", policiesExport)
	r.POST("/api/v1/policies/bulk", apiPoliciesBulk)
	r.POST("/api/v1/policies/:id/status", apiPolicyStatus)
	r.POST("/api/v1/policies/:id/delete", apiPolicyDelete)
	r.POST("/api/v1/policies/:id/note", apiPolicyNote)

	// JSON API
	r.GET("/api/v1/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "healthy", "service": "agent-web"}) })
	r.GET("/api/v1/stats", func(c *gin.Context) { c.JSON(200, buildStats()) })
	r.GET("/api/v1/policies", func(c *gin.Context) { c.JSON(200, gin.H{"policies": dbPolicies(c.Query("status"), c.Query("q"))}) })
	r.GET("/api/v1/employees", func(c *gin.Context) { c.JSON(200, gin.H{"employees": dbEmployees(c.Query("q"))}) })
	r.GET("/api/v1/employers", func(c *gin.Context) { c.JSON(200, gin.H{"employers": dbEmployers(c.Query("q"))}) })

	port := os.Getenv("PORT")
	if port == "" {
		port = "3002"
	}
	log.Printf("🚀 Agent Web (Perla) on :%s  — %d employers, %d employees, %d policies",
		port, dbCount("employers"), dbCount("employees"), dbCount("policies"))
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

// ---------- Derived data (DB-backed) ----------

func buildStats() gin.H {
	counts := dbStatusCounts()
	type sc struct {
		Key, Label, Color, Hex string
		Count                  int
	}
	cards := []sc{}
	for _, s := range policyStatuses {
		cards = append(cards, sc{s.Key, s.Label, s.Color, s.Hex, counts[s.Key]})
	}
	return gin.H{
		"employers":   dbCount("employers"),
		"employees":   dbCount("employees"),
		"policies":    dbCount("policies"),
		"active":      counts["active"],
		"open":        counts["open"],
		"statusCards": cards,
	}
}

// policy count per status for the tab bar
func statusTabs() []gin.H {
	counts := dbStatusCounts()
	tabs := []gin.H{{"key": "all", "label": "הכל", "color": "secondary", "hex": "#334155", "count": dbCount("policies")}}
	for _, s := range policyStatuses {
		tabs = append(tabs, gin.H{"key": s.Key, "label": s.Label, "color": s.Color, "hex": s.Hex, "count": counts[s.Key]})
	}
	return tabs
}

// ---------- Page handlers ----------

func homePage(c *gin.Context) {
	c.HTML(http.StatusOK, "layout.html", gin.H{
		"forceMode": forceMode(c),
		"title": "דשבורד", "page": "home",
		"stats": buildStats(), "recent": dbRecentPolicies(8),
	})
}

func policiesPage(c *gin.Context) {
	status := c.DefaultQuery("status", "all")
	q := c.Query("q")
	list := dbPolicies(status, q)
	c.HTML(http.StatusOK, "layout.html", gin.H{
		"forceMode": forceMode(c),
		"title": "פוליסות", "page": "policies",
		"policies": list, "tabs": statusTabs(),
		"activeStatus": status, "query": q, "count": len(list),
		"isOpen":   status == "open",
		"isRenew":  status == "renewal",
		"isCancel": status == "cancel_request",
	})
}

func employeesPage(c *gin.Context) {
	list := dbEmployees(c.Query("q"))
	c.HTML(http.StatusOK, "layout.html", gin.H{
		"forceMode": forceMode(c),
		"title": "עובדים", "page": "employees",
		"employees": list, "query": c.Query("q"), "count": len(list),
	})
}

func employersPage(c *gin.Context) {
	list := dbEmployers(c.Query("q"))
	c.HTML(http.StatusOK, "layout.html", gin.H{
		"forceMode": forceMode(c),
		"title": "מעסיקים", "page": "employers",
		"employers": list, "query": c.Query("q"), "count": len(list),
	})
}

// employeePage — the rich employee screen: info + employment table (all employers)
// + record cards (policies / medical_forms / injury / change-requests / documents),
// each item with a hamburger menu of contextual actions.
func employeePage(c *gin.Context) {
	passport := c.Query("passport")
	emp, ok := dbEmployeeByPassport(passport)
	if !ok {
		c.HTML(http.StatusNotFound, "layout.html", gin.H{
			"forceMode": forceMode(c), "title": "עובד לא נמצא", "page": "employee", "notFound": true,
		})
		return
	}
	medforms := dbMedicalForms(passport)
	policies := dbPoliciesByPassport(passport)
	employments := dbEmployments(passport)

	// toolbar context: is there an unsigned medical form, and the latest policy for downloads
	hasUnsigned, smsInsurer := false, ""
	for _, m := range medforms {
		if str(m["status"]) != "מולא" {
			hasUnsigned = true
			smsInsurer = str(m["insurance_company_name"])
			break
		}
	}
	latest := Policy{}
	if len(policies) > 0 {
		latest = policies[len(policies)-1]
	}
	empNo := ""
	if len(employments) > 0 {
		empNo = str(employments[0]["employee_no"])
	}

	c.HTML(http.StatusOK, "layout.html", gin.H{
		"forceMode":   forceMode(c),
		"title":       emp.FirstName + " " + emp.LastName,
		"page":        "employee",
		"emp":         emp,
		"employments": employments,
		"policies":    policies,
		"medforms":    medforms,
		"injuries":    dbInjuryForms(passport),
		"changes":     dbChangeRequests(passport),
		"documents":   dbDocuments(passport),
		"hasUnsigned": hasUnsigned,
		"smsInsurer":  smsInsurer,
		"latest":      latest,
		"empNo":       empNo,
	})
}

// employeeEdit — update passport/name/phone/email on the employee + emp_no on the
// primary employment (from the toolbar edit action).
func employeeEdit(c *gin.Context) {
	var in struct {
		Passport  string `json:"passport"`  // current passport (lookup key)
		NewPass   string `json:"new_passport"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Phone     string `json:"phone_no"`
		Email     string `json:"email"`
		EmpNo     string `json:"employee_no"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	np := in.NewPass
	if np == "" {
		np = in.Passport
	}
	db.Exec(`UPDATE employees SET first_name=?,last_name=?,phone_no=?,email=?,passport=? WHERE passport=?`,
		in.FirstName, in.LastName, in.Phone, in.Email, np, in.Passport)
	db.Exec(`UPDATE employments SET employee_no=?,phone_no=?,passport=? WHERE passport=?`, in.EmpNo, in.Phone, np, in.Passport)
	db.Exec(`UPDATE policies SET passport=? WHERE passport=?`, np, in.Passport)
	c.JSON(200, gin.H{"ok": true, "message": "הפרטים עודכנו", "passport": np})
}

// employeeAction — hamburger-menu actions. isure / kp_card / send_sms call the
// real doc-manager service and return a URL to open; others are local.
func employeeAction(c *gin.Context) {
	var in struct {
		Action       string `json:"action"`
		Passport     string `json:"passport"`
		EmployeeName string `json:"employee_name"`
		PhoneNo      string `json:"phone_no"`
		Insurer      string `json:"insurer"`  // Hebrew insurer name
		KpName       string `json:"kp_name"`  // Hebrew health-fund name
		KpNo         string `json:"kp_no"`
		PolicyNo     string `json:"policy_no"`
		StartDate    string `json:"start_date"`
		EndDate      string `json:"end_date"`
		Label        string `json:"label"`
	}
	_ = c.ShouldBindJSON(&in)

	switch in.Action {
	case "isure":
		key := insurerKey[in.Insurer]
		if key == "" {
			c.JSON(http.StatusOK, gin.H{"ok": false, "message": "אין תבנית אישור ל" + in.Insurer})
			return
		}
		res, code, err := docPost("/api/v1/isure", map[string]interface{}{
			"insurer": key, "employee_name": in.EmployeeName, "passport": in.Passport,
			"kp_no": in.KpNo, "policy_no": in.PolicyNo, "start_date": in.StartDate, "end_date": in.EndDate,
		})
		if err != nil || code != 200 {
			c.JSON(http.StatusOK, gin.H{"ok": false, "message": "שגיאה בהפקת אישור ביטוח"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true, "message": "אישור ביטוח הופק", "url": absURL(str2(res["isure_url"]))})

	case "kp_card":
		key := kpKey[in.KpName]
		if key == "" {
			c.JSON(http.StatusOK, gin.H{"ok": false, "message": "אין תבנית כרטיס ל" + in.KpName})
			return
		}
		res, code, err := docPost("/api/v1/kp-cards", map[string]interface{}{
			"card_type": key, "name": in.EmployeeName, "uid": in.KpNo, "passport": in.Passport,
		})
		if err != nil || code != 200 {
			c.JSON(http.StatusOK, gin.H{"ok": false, "message": "שגיאה בהפקת כרטיס קופ״ח"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true, "message": "כרטיס קופת חולים הופק", "url": absURL(str2(res["card_url"]))})

	case "send_sms":
		tmpl := insurerMFTemplate[in.Insurer]
		if tmpl == "" {
			tmpl = "menora-img"
		}
		phone := in.PhoneNo
		if phone == "" {
			phone = "0500000000"
		}
		res, code, err := docPost("/api/v1/medical-forms", map[string]interface{}{
			"template": tmpl, "employee_name": in.EmployeeName, "passport": in.Passport,
			"phone_no": phone, "language": "he",
		})
		if err != nil || code != 200 {
			c.JSON(http.StatusOK, gin.H{"ok": false, "message": "שגיאה בשליחת SMS"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true, "message": "SMS נשלח לעובד למילוי השאלון", "url": absURL(str2(res["fill_url"]))})

	default:
		msg := map[string]string{"show": "פותח מסמך…", "approve": "הבקשה אושרה", "reject": "הבקשה נדחתה"}[in.Action]
		if msg == "" {
			msg = "בוצע"
		}
		if in.Label != "" {
			msg += " · " + in.Label
		}
		c.JSON(http.StatusOK, gin.H{"ok": true, "message": msg})
	}
}

func str2(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}
