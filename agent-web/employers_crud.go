package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Employer CRUD + the full employer detail screen, which shows every has_many
// association of a Perla Employer. New association tables mirror the Perla schema
// (subset of the most meaningful columns); messages come live from doc-manager.

func migrateEmployerAssocs() {
	// extend the employers table with the Perla fields the CRUD form edits
	for _, col := range []string{
		`ALTER TABLE employers ADD COLUMN tax_no TEXT DEFAULT ''`,
		`ALTER TABLE employers ADD COLUMN street TEXT DEFAULT ''`,
		`ALTER TABLE employers ADD COLUMN country TEXT DEFAULT ''`,
		`ALTER TABLE employers ADD COLUMN mobile TEXT DEFAULT ''`,
		`ALTER TABLE employers ADD COLUMN industry TEXT DEFAULT ''`,
		`ALTER TABLE employers ADD COLUMN kind TEXT DEFAULT ''`,
		`ALTER TABLE employers ADD COLUMN menora_phone TEXT DEFAULT ''`,
		`ALTER TABLE employers ADD COLUMN manager_name TEXT DEFAULT ''`,
		`ALTER TABLE employers ADD COLUMN note TEXT DEFAULT ''`,
	} {
		db.Exec(col) // ignore "duplicate column" on existing DBs
	}
	db.Exec(`
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT, employer_id INTEGER, employer_name TEXT,
		name TEXT, email TEXT, phone_no TEXT, role TEXT, created_at TEXT);
	CREATE TABLE IF NOT EXISTS notes (
		id INTEGER PRIMARY KEY AUTOINCREMENT, employer_id INTEGER, employer_name TEXT,
		message TEXT, user_name TEXT, created_at TEXT);
	CREATE TABLE IF NOT EXISTS imported_medical_forms (
		id INTEGER PRIMARY KEY AUTOINCREMENT, employer_id INTEGER, employer_name TEXT,
		name TEXT, passport TEXT, created_at TEXT);
	CREATE TABLE IF NOT EXISTS aggrements (
		id INTEGER PRIMARY KEY AUTOINCREMENT, employer_id INTEGER, employer_name TEXT,
		passport TEXT, template TEXT, sent_at TEXT, signed_at TEXT, created_at TEXT);
	CREATE TABLE IF NOT EXISTS executives (
		id INTEGER PRIMARY KEY AUTOINCREMENT, employer_id INTEGER, employer_name TEXT,
		name TEXT, role TEXT, license_no TEXT, from_date TEXT, to_date TEXT, representative TEXT, created_at TEXT);
	CREATE TABLE IF NOT EXISTS imports (
		id INTEGER PRIMARY KEY AUTOINCREMENT, employer_id INTEGER, employer_name TEXT,
		name TEXT, ins_company_name TEXT, status TEXT, created_at TEXT);
	CREATE TABLE IF NOT EXISTS exclusion_forms (
		id INTEGER PRIMARY KEY AUTOINCREMENT, employer_id INTEGER, employer_name TEXT,
		passport TEXT, bmi TEXT, signed_at TEXT, created_at TEXT);
	CREATE TABLE IF NOT EXISTS employer_document_templates (
		id INTEGER PRIMARY KEY AUTOINCREMENT, employer_id INTEGER, employer_name TEXT,
		name TEXT, created_at TEXT);
	CREATE TABLE IF NOT EXISTS employee_documents (
		id INTEGER PRIMARY KEY AUTOINCREMENT, employer_id INTEGER, employer_name TEXT,
		name TEXT, status TEXT, phone_no TEXT, sent_at TEXT, signed_at TEXT, created_at TEXT);
	CREATE TABLE IF NOT EXISTS department_managers (
		id INTEGER PRIMARY KEY AUTOINCREMENT, employer_id INTEGER, employer_name TEXT,
		name TEXT, department TEXT, email TEXT, created_at TEXT);
	`)
}

// seedEmployerAssocs enriches the busiest employer with demo rows in each new
// association table, so the detail screen showcases every has_many.
func seedEmployerAssocs() {
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	if n > 0 {
		return
	}
	var eid int
	var ename string
	db.QueryRow(`SELECT employer_id, employer_name FROM policies WHERE employer_id<>0 GROUP BY employer_id ORDER BY COUNT(*) DESC LIMIT 1`).Scan(&eid, &ename)
	if eid == 0 {
		db.QueryRow(`SELECT id, name FROM employers ORDER BY id LIMIT 1`).Scan(&eid, &ename)
	}
	if eid == 0 {
		return
	}
	var pass string
	db.QueryRow(`SELECT passport FROM policies WHERE employer_id=? AND passport<>'' LIMIT 1`, eid).Scan(&pass)

	tx, _ := db.Begin()
	ex := func(q string, args ...interface{}) { tx.Exec(q, args...) }
	ex(`INSERT INTO users(employer_id,employer_name,name,email,phone_no,role,created_at) VALUES(?,?,?,?,?,?,?)`, eid, ename, "רועי מנהל", "roi@"+"co.co.il", "050-1112233", "מנהל מערכת", "01/01/2026")
	ex(`INSERT INTO users(employer_id,employer_name,name,email,phone_no,role,created_at) VALUES(?,?,?,?,?,?,?)`, eid, ename, "דנה כ״א", "dana@co.co.il", "050-4445566", "משאבי אנוש", "02/01/2026")
	ex(`INSERT INTO notes(employer_id,employer_name,message,user_name,created_at) VALUES(?,?,?,?,?)`, eid, ename, "המעסיק ביקש לחדש את כל הפוליסות עד סוף החודש", "אסף סוכן", "10/12/2026")
	ex(`INSERT INTO notes(employer_id,employer_name,message,user_name,created_at) VALUES(?,?,?,?,?)`, eid, ename, "נשלח הסכם מסגרת מעודכן לחתימה", "אסף סוכן", "12/12/2026")
	ex(`INSERT INTO imported_medical_forms(employer_id,employer_name,name,passport,created_at) VALUES(?,?,?,?,?)`, eid, ename, "שאלון שיובא מאקסל", pass, "05/11/2026")
	ex(`INSERT INTO aggrements(employer_id,employer_name,passport,template,sent_at,signed_at,created_at) VALUES(?,?,?,?,?,?,?)`, eid, ename, pass, "הסכם העסקה 2026", "01/11/2026", "03/11/2026", "01/11/2026")
	ex(`INSERT INTO aggrements(employer_id,employer_name,passport,template,sent_at,signed_at,created_at) VALUES(?,?,?,?,?,?,?)`, eid, ename, pass, "הסכם ביטוח מנורה", "20/11/2026", "", "20/11/2026")
	ex(`INSERT INTO executives(employer_id,employer_name,name,role,license_no,from_date,to_date,representative,created_at) VALUES(?,?,?,?,?,?,?,?,?)`, eid, ename, "עו״ד יעל לוי", "מורשה חתימה", "L-55213", "01/01/2024", "", "כן", "01/01/2024")
	ex(`INSERT INTO executives(employer_id,employer_name,name,role,license_no,from_date,to_date,representative,created_at) VALUES(?,?,?,?,?,?,?,?,?)`, eid, ename, "משה דירקטור", "דירקטור", "", "01/06/2023", "", "לא", "01/06/2023")
	ex(`INSERT INTO imports(employer_id,employer_name,name,ins_company_name,status,created_at) VALUES(?,?,?,?,?,?)`, eid, ename, "ייבוא עובדים נובמבר", "מנורה", "הושלם", "01/11/2026")
	ex(`INSERT INTO imports(employer_id,employer_name,name,ins_company_name,status,created_at) VALUES(?,?,?,?,?,?)`, eid, ename, "ייבוא פוליסות דצמבר", "איילון", "בעיבוד", "01/12/2026")
	ex(`INSERT INTO exclusion_forms(employer_id,employer_name,passport,bmi,signed_at,created_at) VALUES(?,?,?,?,?,?)`, eid, ename, pass, "27.4", "04/11/2026", "04/11/2026")
	ex(`INSERT INTO employer_document_templates(employer_id,employer_name,name,created_at) VALUES(?,?,?,?)`, eid, ename, "תבנית אישור העסקה", "01/01/2026")
	ex(`INSERT INTO employer_document_templates(employer_id,employer_name,name,created_at) VALUES(?,?,?,?)`, eid, ename, "תבנית טופס ויתור סודיות", "01/01/2026")
	ex(`INSERT INTO employee_documents(employer_id,employer_name,name,status,phone_no,sent_at,signed_at,created_at) VALUES(?,?,?,?,?,?,?,?)`, eid, ename, "אישור העסקה - עובד", "נחתם", "050-9910241", "02/11/2026", "02/11/2026", "02/11/2026")
	ex(`INSERT INTO employee_documents(employer_id,employer_name,name,status,phone_no,sent_at,signed_at,created_at) VALUES(?,?,?,?,?,?,?,?)`, eid, ename, "ויתור סודיות - עובד", "נשלח", "050-9910241", "10/12/2026", "", "10/12/2026")
	ex(`INSERT INTO department_managers(employer_id,employer_name,name,department,email,created_at) VALUES(?,?,?,?,?,?)`, eid, ename, "אבי מנהל", "תפעול", "avi@co.co.il", "01/01/2026")
	ex(`INSERT INTO department_managers(employer_id,employer_name,name,department,email,created_at) VALUES(?,?,?,?,?,?)`, eid, ename, "שרה מנהלת", "ניקיון", "sara@co.co.il", "01/01/2026")
	tx.Commit()
}

func cellStr(v interface{}) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		if x {
			return "כן"
		}
		return "לא"
	case []byte:
		return string(x)
	default:
		return fmt.Sprintf("%v", x)
	}
}

type assocCol struct{ Label, Field string }
type assocSec struct {
	Key, Title, Icon string
	Cols             []assocCol
	Rows             []map[string]string
}

// assocRows reads every row of one association table for an employer.
// `table` comes from a fixed whitelist below — never user input.
func assocRows(table string, id int) []map[string]string {
	raw := qrows("SELECT * FROM "+table+" WHERE employer_id=? ORDER BY id DESC", id)
	out := make([]map[string]string, 0, len(raw))
	for _, m := range raw {
		r := map[string]string{}
		for k, v := range m {
			r[k] = cellStr(v)
		}
		out = append(out, r)
	}
	return out
}

// employerMessages pulls this employer's chat thread from doc-manager.
func employerMessages(id int) []map[string]string {
	out := []map[string]string{}
	res, _, err := docGet("/api/v1/messages?employer_id=" + strconv.Itoa(id))
	if err != nil {
		return out
	}
	arr, _ := res["messages"].([]interface{})
	for _, it := range arr {
		m, _ := it.(map[string]interface{})
		sender := "סוכן"
		if str(m["sender"]) == "employer" {
			sender = "מעסיק"
		}
		out = append(out, map[string]string{
			"sender": sender, "body": str(m["body"]), "employee_name": str(m["employee_name"]),
			"policy_no": str(m["policy_no"]), "created_at": str(m["created_at"]),
		})
	}
	return out
}

func col(label, field string) assocCol { return assocCol{label, field} }

// GET /employers/:id — the full employer detail screen
func employerDetailPage(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	rows := qrows(`SELECT * FROM employers WHERE id=?`, id)
	if len(rows) == 0 {
		c.HTML(http.StatusNotFound, "layout.html", gin.H{
			"forceMode": forceMode(c), "title": "מעסיק לא נמצא", "page": "employerDetail", "notFound": true,
		})
		return
	}
	emp := rows[0]
	name := cellStr(emp["name"])

	// ordered info fields for the header card
	f := func(label, key string) gin.H { return gin.H{"label": label, "value": cellStr(emp[key])} }
	info := []gin.H{
		f("ח.פ. / ע.מ.", "uid"), f("מס׳ עוסק", "tax_no"), f("איש קשר", "contact"),
		f("טלפון", "phone_no"), f("נייד", "mobile"), f("אימייל", "email"),
		f("עיר", "city"), f("רחוב", "street"), f("מדינה", "country"),
		f("ענף", "industry"), f("סוג", "kind"), f("טלפון מנורה", "menora_phone"),
		f("מנהל מטפל", "manager_name"), f("הערה", "note"),
	}

	defs := employerAssocDefs()
	cards := make([]gin.H, 0, len(defs))
	for _, d := range defs {
		cards = append(cards, gin.H{"key": d.Key, "title": d.Title, "icon": d.Icon, "count": assocCount(d, id)})
	}

	fields := gin.H{}
	for _, k := range []string{"name", "uid", "tax_no", "contact", "phone_no", "mobile", "email", "city", "street", "country", "industry", "kind", "menora_phone", "manager_name", "note"} {
		fields[k] = cellStr(emp[k])
	}

	c.HTML(http.StatusOK, "layout.html", gin.H{
		"forceMode": forceMode(c),
		"title":     name, "page": "employerDetail",
		"empID": id, "empName": name, "emp": emp, "empInfo": info, "cards": cards, "empFields": fields,
	})
}

// assocDef describes one has_many association: its page key, label, icon, the
// backing table (empty for special cases like messages), the columns to show,
// and the real DB columns to search when filtering.
type assocDef struct {
	Key, Title, Icon, Table string
	Cols                    []assocCol
	Search                  []string
}

func employerAssocDefs() []assocDef {
	return []assocDef{
		{"employees", "עובדים", "bi-people", "employees", []assocCol{col("שם", "name"), col("דרכון", "passport"), col("טלפון", "phone_no"), col("עיסוק", "occupation"), col("עיר", "city"), col("סטטוס", "status")}, []string{"first_name", "last_name", "passport", "phone_no", "occupation", "city", "country", "status"}},
		{"employments", "העסקות", "bi-briefcase", "employments", []assocCol{col("דרכון", "passport"), col("מס׳ עובד", "employee_no"), col("מחלקה", "department"), col("טלפון", "phone_no"), col("התחלה", "start_date"), col("סיום", "end_date"), col("סטטוס", "status")}, nil},
		{"policies", "פוליסות", "bi-file-earmark-medical", "policies", []assocCol{col("שם עובד", "employee_name"), col("מס׳ פוליסה", "policy_no"), col("חברת ביטוח", "insurance_company_name"), col("דרכון", "passport"), col("סטטוס", "status"), col("התחלה", "start_date"), col("סיום", "end_date")}, nil},
		{"medical_forms", "שאלונים רפואיים", "bi-clipboard2-pulse", "medical_forms", []assocCol{col("דרכון", "passport"), col("חברת ביטוח", "insurance_company_name"), col("סטטוס", "status"), col("נשלח", "sent_at"), col("נחתם", "signed_at")}, nil},
		{"injury_forms", "דיווחי פגיעה", "bi-bandaid", "injury_forms", []assocCol{col("דרכון", "passport"), col("תאריך פגיעה", "injury_date"), col("איבר", "injured_limb"), col("מקום", "injury_location"), col("סטטוס", "status")}, nil},
		{"messages", "הודעות", "bi-chat-dots", "", []assocCol{col("מאת", "sender"), col("הודעה", "body"), col("עובד", "employee_name"), col("פוליסה", "policy_no"), col("תאריך", "created_at")}, nil},
		{"documents", "מסמכים", "bi-folder2-open", "documents", []assocCol{col("סוג", "kind"), col("קובץ", "filename"), col("תאריך", "created_at")}, nil},
		{"change_requests", "בקשות שינוי", "bi-arrow-left-right", "change_requests", []assocCol{col("סוג", "kind"), col("פירוט", "detail"), col("סטטוס", "status"), col("מקור", "source"), col("תאריך", "created_at")}, nil},
		{"notes", "הערות", "bi-sticky", "notes", []assocCol{col("הערה", "message"), col("נכתב ע״י", "user_name"), col("תאריך", "created_at")}, nil},
		{"aggrements", "הסכמים", "bi-file-earmark-text", "aggrements", []assocCol{col("דרכון", "passport"), col("תבנית", "template"), col("נשלח", "sent_at"), col("נחתם", "signed_at")}, nil},
		{"exclusion_forms", "טופסי החרגה", "bi-file-earmark-minus", "exclusion_forms", []assocCol{col("דרכון", "passport"), col("BMI", "bmi"), col("נחתם", "signed_at")}, nil},
		{"imported_medical_forms", "שאלונים שיובאו", "bi-clipboard-check", "imported_medical_forms", []assocCol{col("שם", "name"), col("דרכון", "passport"), col("תאריך", "created_at")}, nil},
		{"users", "משתמשים", "bi-person-gear", "users", []assocCol{col("שם", "name"), col("אימייל", "email"), col("טלפון", "phone_no"), col("תפקיד", "role")}, nil},
		{"executives", "נושאי משרה", "bi-person-badge", "executives", []assocCol{col("שם", "name"), col("תפקיד", "role"), col("מס׳ רישיון", "license_no"), col("מתאריך", "from_date"), col("עד", "to_date"), col("מורשה", "representative")}, nil},
		{"department_managers", "מנהלי מחלקות", "bi-diagram-3", "department_managers", []assocCol{col("שם", "name"), col("מחלקה", "department"), col("אימייל", "email")}, nil},
		{"imports", "ייבוא", "bi-upload", "imports", []assocCol{col("שם", "name"), col("חברת ביטוח", "ins_company_name"), col("סטטוס", "status"), col("תאריך", "created_at")}, nil},
		{"employer_document_templates", "תבניות מסמכים", "bi-files", "employer_document_templates", []assocCol{col("שם", "name"), col("תאריך", "created_at")}, nil},
		{"employee_documents", "מסמכי עובדים", "bi-file-person", "employee_documents", []assocCol{col("שם", "name"), col("סטטוס", "status"), col("טלפון", "phone_no"), col("נשלח", "sent_at"), col("נחתם", "signed_at")}, nil},
	}
}

const assocPageSize = 15

func assocCount(d assocDef, id int) int {
	if d.Key == "messages" {
		return len(employerMessages(id))
	}
	var n int
	db.QueryRow("SELECT COUNT(*) FROM "+d.Table+" WHERE employer_id=?", id).Scan(&n)
	if d.Key == "change_requests" {
		n += len(employerChangeRequests(id)) // employer-initiated, from the shared hub
	}
	return n
}

// pageInMemory filters (q across all fields) + paginates a pre-assembled list.
func pageInMemory(all []map[string]string, q string, page int) ([]map[string]string, int) {
	if page < 1 {
		page = 1
	}
	if q = strings.TrimSpace(q); q != "" {
		f := all[:0:0]
		for _, r := range all {
			if rowMatches(r, q) {
				f = append(f, r)
			}
		}
		all = f
	}
	total := len(all)
	start := (page - 1) * assocPageSize
	if start > total {
		start = total
	}
	end := start + assocPageSize
	if end > total {
		end = total
	}
	return all[start:end], total
}

// localAssocAll reads every row of a local table as string maps (no pagination).
func localAssocAll(table string, id int) []map[string]string {
	raw := qrows("SELECT * FROM "+table+" WHERE employer_id=? ORDER BY id DESC", id)
	out := make([]map[string]string, 0, len(raw))
	for _, m := range raw {
		r := map[string]string{}
		for k, v := range m {
			r[k] = cellStr(v)
		}
		out = append(out, r)
	}
	return out
}

// employerChangeRequests pulls this employer's change requests from doc-manager
// (the shared hub) — these are the renew/cancel/update requests the employer app created.
func employerChangeRequests(id int) []map[string]string {
	out := []map[string]string{}
	res, _, err := docGet("/api/v1/change-requests?employer_id=" + strconv.Itoa(id))
	if err != nil {
		return out
	}
	arr, _ := res["change_requests"].([]interface{})
	for _, it := range arr {
		m, _ := it.(map[string]interface{})
		out = append(out, map[string]string{
			"kind": str(m["kind"]), "detail": str(m["detail"]), "status": str(m["status"]),
			"created_at": str(m["created_at"]), "source": "מעסיק", "passport": str(m["passport"]),
		})
	}
	return out
}

func searchCols(d assocDef) []string {
	if len(d.Search) > 0 {
		return d.Search
	}
	out := make([]string, 0, len(d.Cols))
	for _, c := range d.Cols {
		out = append(out, c.Field)
	}
	return out
}

func rowMatches(r map[string]string, q string) bool {
	q = strings.ToLower(q)
	for _, v := range r {
		if strings.Contains(strings.ToLower(v), q) {
			return true
		}
	}
	return false
}

// loadAssocPage returns one filtered, paginated page of an association + the
// total matching count (server-side pagination + filter).
func loadAssocPage(d assocDef, id int, q string, page int) ([]map[string]string, int) {
	if page < 1 {
		page = 1
	}
	q = strings.TrimSpace(q)

	// messages + change_requests are assembled in memory (doc-manager + local seed)
	if d.Key == "messages" {
		return pageInMemory(employerMessages(id), q, page)
	}
	if d.Key == "change_requests" {
		all := employerChangeRequests(id) // employer-initiated, from the shared hub (newest first)
		for _, r := range localAssocAll("change_requests", id) {
			if r["source"] == "" {
				r["source"] = "מערכת"
			}
			all = append(all, r)
		}
		return pageInMemory(all, q, page)
	}

	where := "employer_id=?"
	args := []interface{}{id}
	if q != "" {
		like := "%" + q + "%"
		ors := []string{}
		for _, cc := range searchCols(d) {
			ors = append(ors, cc+" LIKE ?")
			args = append(args, like)
		}
		if len(ors) > 0 {
			where += " AND (" + strings.Join(ors, " OR ") + ")"
		}
	}
	var total int
	db.QueryRow("SELECT COUNT(*) FROM "+d.Table+" WHERE "+where, args...).Scan(&total)

	pargs := append(append([]interface{}{}, args...), assocPageSize, (page-1)*assocPageSize)
	raw := qrows("SELECT * FROM "+d.Table+" WHERE "+where+" ORDER BY id DESC LIMIT ? OFFSET ?", pargs...)
	rows := make([]map[string]string, 0, len(raw))
	for _, m := range raw {
		r := map[string]string{}
		for k, v := range m {
			r[k] = cellStr(v)
		}
		if d.Key == "employees" {
			if nm := strings.TrimSpace(r["first_name"] + " " + r["last_name"]); nm != "" {
				r["name"] = nm
			}
		}
		rows = append(rows, r)
	}
	return rows, total
}

// GET /employers/:id/:assoc — a single association on its own paginated page
func employerAssocPage(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	key := c.Param("assoc")
	erows := qrows("SELECT * FROM employers WHERE id=?", id)
	if len(erows) == 0 {
		c.HTML(http.StatusNotFound, "layout.html", gin.H{"forceMode": forceMode(c), "title": "מעסיק לא נמצא", "page": "employerAssoc", "notFound": true})
		return
	}
	name := cellStr(erows[0]["name"])
	defs := employerAssocDefs()
	nav := make([]gin.H, 0, len(defs))
	var cur *assocDef
	for i := range defs {
		d := defs[i]
		nav = append(nav, gin.H{"key": d.Key, "title": d.Title, "icon": d.Icon, "count": assocCount(d, id), "active": d.Key == key})
		if d.Key == key {
			cur = &defs[i]
		}
	}
	if cur == nil {
		c.Redirect(http.StatusSeeOther, "/employers/"+strconv.Itoa(id))
		return
	}
	q := c.Query("q")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	data, total := loadAssocPage(*cur, id, q, page)
	pages := (total + assocPageSize - 1) / assocPageSize
	if pages < 1 {
		pages = 1
	}
	if page > pages {
		page = pages
	}
	from, to := (page-1)*assocPageSize+1, page*assocPageSize
	if to > total {
		to = total
	}
	if total == 0 {
		from = 0
	}
	sec := assocSec{cur.Key, cur.Title, cur.Icon, cur.Cols, data}
	c.HTML(http.StatusOK, "layout.html", gin.H{
		"forceMode": forceMode(c),
		"title":     name + " · " + cur.Title, "page": "employerAssoc",
		"empID": id, "empName": name, "nav": nav, "sec": sec,
		"q": q, "pageNum": page, "pages": pages, "total": total,
		"hasPrev": page > 1, "hasNext": page < pages, "prev": page - 1, "next": page + 1,
		"from": from, "to": to,
	})
}

// ---- CRUD ----

func bindEmployerForm(c *gin.Context) []interface{} {
	g := func(k string) string { return c.PostForm(k) }
	return []interface{}{
		g("name"), g("uid"), g("tax_no"), g("contact"), g("phone_no"), g("mobile"),
		g("email"), g("city"), g("street"), g("country"), g("industry"), g("kind"),
		g("menora_phone"), g("manager_name"), g("note"),
	}
}

const employerCols = `name,uid,tax_no,contact,phone_no,mobile,email,city,street,country,industry,kind,menora_phone,manager_name,note`

// POST /api/v1/employers
func apiEmployerCreate(c *gin.Context) {
	vals := bindEmployerForm(c)
	if cellStr(vals[0]) == "" {
		c.JSON(400, gin.H{"ok": false, "message": "שם מעסיק חובה"})
		return
	}
	res, err := db.Exec(`INSERT INTO employers(`+employerCols+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, vals...)
	if err != nil {
		c.JSON(500, gin.H{"ok": false, "message": err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	c.JSON(200, gin.H{"ok": true, "id": id, "message": "המעסיק נוצר"})
}

// POST /api/v1/employers/:id
func apiEmployerUpdate(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	vals := append(bindEmployerForm(c), id)
	_, err := db.Exec(`UPDATE employers SET name=?,uid=?,tax_no=?,contact=?,phone_no=?,mobile=?,email=?,city=?,street=?,country=?,industry=?,kind=?,menora_phone=?,manager_name=?,note=? WHERE id=?`, vals...)
	if err != nil {
		c.JSON(500, gin.H{"ok": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"ok": true, "message": "המעסיק עודכן"})
}

// POST /api/v1/employers/:id/delete
func apiEmployerDelete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	db.Exec(`DELETE FROM employers WHERE id=?`, id)
	c.JSON(200, gin.H{"ok": true, "message": "המעסיק נמחק"})
}

// GET /api/v1/employers/:id/:assoc — JSON of one association (for integrations)
var assocTables = map[string]bool{
	"employees": true,
	"employments": true, "policies": true, "medical_forms": true, "users": true,
	"notes": true, "change_requests": true, "documents": true, "imported_medical_forms": true,
	"aggrements": true, "injury_forms": true, "executives": true, "imports": true,
	"exclusion_forms": true, "employer_document_templates": true, "employee_documents": true,
	"department_managers": true,
}

func apiEmployerAssoc(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	assoc := c.Param("assoc")
	if assoc == "messages" {
		c.JSON(200, gin.H{assoc: employerMessages(id)})
		return
	}
	if !assocTables[assoc] {
		c.JSON(404, gin.H{"error": "unknown association"})
		return
	}
	c.JSON(200, gin.H{assoc: qrows("SELECT * FROM "+assoc+" WHERE employer_id=? ORDER BY id DESC", id)})
}
