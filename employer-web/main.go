package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// This employer is the tenant this app is scoped to.
// (In production this would come from the authenticated session.)
const employerID = 6

// ---------- Models (shaped from the real Perla export) ----------

type Employer struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	UID        string `json:"uid"`
	City       string `json:"city"`
	PhoneNo    string `json:"phone_no"`
	Contact    string `json:"contact"`
	Email      string `json:"email"`
	RenewDays  int    `json:"renew_days"`  // min renewal notice window (days); 0 => 6
	CancelDays int    `json:"cancel_days"` // min cancellation notice window (days); 0 => 6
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
	Employers []Employer `json:"employers"`
	Employees []Employee `json:"employees"`
	Policies  []Policy   `json:"policies"`
}

var (
	store    Store
	employer Employer
	myEmps   []Employee
	myPols   []Policy
)

// ---------- i18n ----------

var statusKeys = []string{"open", "active", "renewal", "pending", "cancel_request", "cancelled", "rejected"}

var statusHexMap = map[string]string{
	"open": "#018ccf", "active": "#16a34a", "renewal": "#2563eb", "pending": "#64748b",
	"cancel_request": "#d97706", "cancelled": "#dc2626", "rejected": "#475569",
}

var tr = map[string]map[string]string{
	"he": {
		"appTitle": "פורטל מעסיק · פרלה", "role": "מעסיק",
		"dashboard": "דשבורד", "policies": "פוליסות", "employees": "עובדים",
		"welcome": "סקירת הפוליסות והעובדים שלך",
		"totalPolicies": "סה״כ פוליסות", "activePolicies": "פוליסות פעילות",
		"employeesCount": "עובדים", "expiring": "לקראת סיום",
		"byStatus": "פוליסות לפי סטטוס", "showAll": "הצג הכל", "recent": "בקשות אחרונות",
		"date": "תאריך", "employee": "עובד", "company": "חברה", "status": "סטטוס",
		"empNo": "מס׳ עובד", "employeeName": "שם העובד", "insurer": "חברת ביטוח",
		"start": "התחלה", "end": "סיום", "passport": "דרכון", "healthFund": "קופ״ח",
		"signature": "חתימה", "signed": "חתום", "notSigned": "לא חתום",
		"search": "חיפוש...", "export": "ייצוא", "all": "הכל",
		"name": "שם", "gender": "מין", "birthDate": "תאריך לידה", "country": "מדינה", "phone": "טלפון",
		"male": "זכר", "female": "נקבה", "noPolicies": "לא נמצאו פוליסות", "noEmployees": "לא נמצאו עובדים",
		"copyright": "© 2026 פרלה — פורטל מעסיק", "myCompany": "החברה שלי",
		"st_open": "בפתיחה", "st_active": "פעילות", "st_renewal": "לחידוש", "st_pending": "בברור",
		"st_cancel_request": "בקשת ביטול", "st_cancelled": "מבוטלות", "st_rejected": "נדחו",
	},
	"en": {
		"appTitle": "Employer Portal · Perla", "role": "Employer",
		"dashboard": "Dashboard", "policies": "Policies", "employees": "Employees",
		"welcome": "Overview of your policies and employees",
		"totalPolicies": "Total policies", "activePolicies": "Active policies",
		"employeesCount": "Employees", "expiring": "Expiring soon",
		"byStatus": "Policies by status", "showAll": "Show all", "recent": "Recent requests",
		"date": "Date", "employee": "Employee", "company": "Company", "status": "Status",
		"empNo": "Emp. no.", "employeeName": "Employee name", "insurer": "Insurer",
		"start": "Start", "end": "End", "passport": "Passport", "healthFund": "Health fund",
		"signature": "Signature", "signed": "Signed", "notSigned": "Not signed",
		"search": "Search...", "export": "Export", "all": "All",
		"name": "Name", "gender": "Gender", "birthDate": "Birth date", "country": "Country", "phone": "Phone",
		"male": "Male", "female": "Female", "noPolicies": "No policies found", "noEmployees": "No employees found",
		"copyright": "© 2026 Perla — Employer Portal", "myCompany": "My company",
		"st_open": "Opening", "st_active": "Active", "st_renewal": "Renewal", "st_pending": "Pending",
		"st_cancel_request": "Cancel req.", "st_cancelled": "Cancelled", "st_rejected": "Rejected",
	},
}

func statusLabel(key, lang string) string {
	if m, ok := tr[lang]; ok {
		if v, ok := m["st_"+key]; ok {
			return v
		}
	}
	return key
}
func statusHex(key string) string {
	if v, ok := statusHexMap[key]; ok {
		return v
	}
	return "#64748b"
}

// ---------- main ----------

func main() {
	godotenv.Load()
	loadSeed()
	seedRecords()

	funcs := template.FuncMap{"statusLabel": statusLabel, "statusHex": statusHex,
		"json": func(v interface{}) template.JS { b, _ := json.Marshal(v); return template.JS(b) }}

	r := gin.Default()
	r.SetFuncMap(funcs)
	r.LoadHTMLGlob("templates/*.html")
	r.Use(cors())

	r.GET("/", homePage)
	r.GET("/policies", policiesPage)
	r.GET("/employees", employeesPage)
	r.GET("/employee", employeePage)
	r.POST("/api/v1/employee/action", employeeAction)
	r.POST("/api/v1/employee/edit", employeeEdit)
	r.GET("/medical-forms", recordsPage("medforms"))
	r.GET("/injury-forms", recordsPage("injuries"))
	r.GET("/documents", recordsPage("documents"))
	r.GET("/messages", messagesPage)
	r.POST("/messages/send", messagesSend)
	r.POST("/api/v1/records/:entity", apiRecCreate)
	r.POST("/api/v1/records/:entity/:id", apiRecUpdate)
	r.POST("/api/v1/records/:entity/:id/delete", apiRecDelete)
	r.GET("/policies/export", policiesExport)
	r.POST("/api/v1/policies/bulk", apiPoliciesBulk)
	r.POST("/api/v1/policies/:id/status", apiPolicyStatus)
	r.POST("/api/v1/policies/:id/delete", apiPolicyDelete)
	r.POST("/api/v1/policies/:id/note", apiPolicyNote)
	// RESTful policy change-requests (renew / cancel / update) — mirrors Perla Api::V2
	r.POST("/api/v2/policies/:id/renew", apiPolicyRenew)
	r.POST("/api/v2/policies/:id/cancel", apiPolicyCancel)
	r.POST("/api/v2/policies/:id/update", apiPolicyUpdateReq)
	r.GET("/api/v2/policies/:id/change_requests", apiPolicyChangeReqs)
	r.GET("/api/v2/change_requests", apiAllChangeReqs)

	r.GET("/api/v1/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "healthy", "service": "employer-web"}) })
	r.GET("/api/v1/stats", func(c *gin.Context) { c.JSON(200, buildStats()) })

	port := os.Getenv("PORT")
	if port == "" {
		port = "3003"
	}
	log.Printf("🚀 Employer Portal (%s) on :%s — %d employees, %d policies",
		employer.Name, port, len(myEmps), len(myPols))
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

func loadSeed() {
	b, err := os.ReadFile("seed.json")
	if err != nil {
		log.Fatalf("cannot read seed.json: %v", err)
	}
	if err := json.Unmarshal(b, &store); err != nil {
		log.Fatalf("cannot parse seed.json: %v", err)
	}
	for _, e := range store.Employers {
		if e.ID == employerID {
			employer = e
		}
	}
	for _, e := range store.Employees {
		if e.EmployerID == employerID {
			myEmps = append(myEmps, e)
		}
	}
	for _, p := range store.Policies {
		if p.EmployerID == employerID {
			myPols = append(myPols, p)
		}
	}
}

// ---------- i18n request helpers ----------

func langOf(c *gin.Context) string {
	if l := c.Query("lang"); l == "he" || l == "en" {
		c.SetCookie("lang", l, 3600*24*180, "/", "", false, false)
		return l
	}
	if l, err := c.Cookie("lang"); err == nil && (l == "he" || l == "en") {
		return l
	}
	return "he"
}

func base(c *gin.Context, page, titleKey string) gin.H {
	lang := langOf(c)
	dir := "rtl"
	if lang == "en" {
		dir = "ltr"
	}
	return gin.H{
		"page": page, "lang": lang, "dir": dir, "T": tr[lang],
		"title":     tr[lang][titleKey],
		"company":   employer.Name,
		"forceMode": forceMode(c),
	}
}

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

// ---------- derived ----------

func buildStats() gin.H {
	counts := map[string]int{}
	for _, p := range myPols {
		counts[p.Status]++
	}
	cards := []gin.H{}
	for _, k := range statusKeys {
		cards = append(cards, gin.H{"key": k, "hex": statusHex(k), "count": counts[k]})
	}
	return gin.H{
		"employees": len(myEmps), "policies": len(myPols),
		"active": counts["active"], "expiring": counts["renewal"] + counts["cancel_request"],
		"statusCards": cards,
	}
}

func statusTabs() []gin.H {
	counts := map[string]int{}
	for _, p := range myPols {
		counts[p.Status]++
	}
	tabs := []gin.H{{"key": "all", "hex": "#334155", "count": len(myPols)}}
	for _, k := range statusKeys {
		tabs = append(tabs, gin.H{"key": k, "hex": statusHex(k), "count": counts[k]})
	}
	return tabs
}

func filterPolicies(status, q string) []Policy {
	q = strings.TrimSpace(strings.ToLower(q))
	out := []Policy{}
	for _, p := range myPols {
		if status != "" && status != "all" && p.Status != status {
			continue
		}
		if q != "" {
			hay := strings.ToLower(p.EmployeeName + " " + p.Passport + " " + p.PolicyNo + " " + p.EmployeeNo)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, p)
	}
	return out
}

// ---------- handlers ----------

func homePage(c *gin.Context) {
	d := base(c, "home", "dashboard")
	d["stats"] = buildStats()
	recent := append([]Policy{}, myPols...)
	sort.Slice(recent, func(i, j int) bool { return recent[i].RequestDate > recent[j].RequestDate })
	if len(recent) > 8 {
		recent = recent[:8]
	}
	d["recent"] = recent
	c.HTML(http.StatusOK, "layout.html", d)
}

func policiesPage(c *gin.Context) {
	d := base(c, "policies", "policies")
	status := c.DefaultQuery("status", "all")
	q := c.Query("q")
	list := filterPolicies(status, q)
	d["policies"] = list
	d["tabs"] = statusTabs()
	d["activeStatus"] = status
	d["query"] = q
	d["count"] = len(list)
	d["isOpen"] = status == "open"
	d["minRenew"] = minRenewDate()
	d["minCancel"] = minCancelDate()
	d["insurers"] = insurerNames()
	c.HTML(http.StatusOK, "layout.html", d)
}

func employeesPage(c *gin.Context) {
	d := base(c, "employees", "employees")
	q := strings.ToLower(strings.TrimSpace(c.Query("q")))
	list := []Employee{}
	for _, e := range myEmps {
		if q != "" {
			hay := strings.ToLower(e.FirstName + " " + e.LastName + " " + e.Passport)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		list = append(list, e)
	}
	d["employees"] = list
	d["query"] = c.Query("q")
	d["count"] = len(list)
	c.HTML(http.StatusOK, "layout.html", d)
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
