package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"os"
	"strings"

	_ "modernc.org/sqlite"
)

var db *sql.DB

// medicalFormCols = EXACT columns from the Perla medical_forms table (copied verbatim
// so the pull-back API is byte-compatible with the old system). yes/no answers are
// stored as their own columns, as in Perla.
var medicalFormCols = []string{
	"alcohol", "allergies", "autoimmune", "blood", "bones", "breast", "caeserian", "chronic",
	"defects", "dermatology", "diagnostic", "diagnostic_tests", "disabled", "drugs", "emp_no",
	"employee_name", "eyes", "featuses", "gastro", "gyn_disorders", "heart", "height", "hernia",
	"hiv", "hospitalize", "hospitalized_reason", "illness", "incapacity", "infectious",
	"infectious_diseases", "kidneys", "malignant", "malignant_diseases_treatment", "medication",
	"medicines", "mental", "metabolic", "nervous", "no_of_smokes", "otolaryngology", "passport",
	"phone_no", "positive_findings", "pregnant", "quit_smoking_on", "respiratory", "smoke",
	"surgery", "waiting", "weight", "weight_change", "women",
}

func initDB(path string) {
	var err error
	db, err = sql.Open("sqlite", path)
	if err != nil {
		log.Fatalf("open sqlite: %v", err)
	}
	if err = db.Ping(); err != nil {
		log.Fatalf("ping sqlite: %v", err)
	}
	migrate()
	seedIfEmpty()
	seedDemoForm()
}

// seedDemoForm inserts one example employer form the first time so the builder has content.
func seedDemoForm() {
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM employer_forms`).Scan(&n)
	if n > 0 {
		return
	}
	var employerID int
	db.QueryRow(`SELECT id FROM employers ORDER BY id LIMIT 1`).Scan(&employerID)
	fields := `[
		{"key":"full_name","label":"שם מלא","type":"text","required":true},
		{"key":"id_number","label":"מספר זהות / דרכון","type":"text","required":true},
		{"key":"phone","label":"טלפון","type":"phone","required":false},
		{"key":"address","label":"כתובת","type":"textarea","required":false},
		{"key":"start_date","label":"תאריך תחילת עבודה","type":"date","required":false},
		{"key":"agree","label":"אני מאשר/ת את תנאי ההעסקה","type":"checkbox","required":true},
		{"key":"signature","label":"חתימה","type":"signature","required":true}
	]`
	db.Exec(`INSERT INTO employer_forms(employer_id,title,primary_color,intro,notify_email,fields,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?)`,
		employerID, "טופס קליטת עובד", "#143a7b", "נא למלא את הפרטים ולחתום", "", fields, now(), now())
	log.Printf("Seeded demo employer form")
}

func migrate() {
	// build medical_forms column DDL (all Perla answer columns as TEXT)
	var mfCols strings.Builder
	for _, c := range medicalFormCols {
		mfCols.WriteString(c + " TEXT DEFAULT '',\n")
	}

	stmts := `
	CREATE TABLE IF NOT EXISTS insurance_companies (
		id INTEGER PRIMARY KEY, name TEXT, logo_url TEXT
	);

	CREATE TABLE IF NOT EXISTS aggrement_templates (
		id INTEGER PRIMARY KEY AUTOINCREMENT, perla_id INTEGER,
		name TEXT, code TEXT, language TEXT, year INTEGER,
		body TEXT, updated_at TEXT
	);

	-- questions normalised: one row per question per insurer, explicit type + order + translations
	CREATE TABLE IF NOT EXISTS questions (
		id INTEGER PRIMARY KEY AUTOINCREMENT, insurance_company_id INTEGER,
		key TEXT, qtype TEXT DEFAULT 'yesno', ordinal INTEGER DEFAULT 0,
		hebrew TEXT, english TEXT, russian TEXT, chinese TEXT, romanian TEXT,
		thai TEXT, hindu TEXT, tigray TEXT, sinhala TEXT
	);

	CREATE TABLE IF NOT EXISTS employers (
		id INTEGER PRIMARY KEY AUTOINCREMENT, perla_id INTEGER,
		name TEXT, uid TEXT, english_name TEXT, city TEXT, street TEXT,
		phone TEXT, email TEXT, contact TEXT, must_fill_medical_form INTEGER DEFAULT 0
	);

	-- NORMALISED: managers/signatories (old app crammed one rep + one lawyer onto the employer row)
	CREATE TABLE IF NOT EXISTS managers (
		id INTEGER PRIMARY KEY AUTOINCREMENT, employer_id INTEGER,
		name TEXT, name_eng TEXT, uid TEXT, role TEXT, role_eng TEXT,
		email TEXT, phone TEXT, is_lawyer INTEGER DEFAULT 0, lawyer_license TEXT
	);

	-- NORMALISED: one agreement per employer per insurer, each with its own number/dates/signature
	-- (old app had flat menora_aggrement_no / menora_days / harel_days / ayalon_days / one signed_at)
	CREATE TABLE IF NOT EXISTS employer_agreements (
		id INTEGER PRIMARY KEY AUTOINCREMENT, employer_id INTEGER, insurance_company_id INTEGER,
		agreement_no TEXT, signed_by_manager_id INTEGER, status TEXT DEFAULT 'draft',
		renew_days INTEGER, cancel_days INTEGER, policy_end_date TEXT,
		sent_at TEXT, signed_at TEXT, signature TEXT
	);

	CREATE TABLE IF NOT EXISTS employees (
		id INTEGER PRIMARY KEY AUTOINCREMENT, perla_id INTEGER,
		first_name TEXT, last_name TEXT, passport TEXT, phone TEXT, email TEXT,
		gender TEXT, birth_date TEXT, country TEXT, language TEXT DEFAULT 'he'
	);

	CREATE TABLE IF NOT EXISTS employments (
		id INTEGER PRIMARY KEY AUTOINCREMENT, employee_id INTEGER, employer_id INTEGER,
		emp_no TEXT, department TEXT, kp_no TEXT, send_sms INTEGER DEFAULT 1
	);

	-- agreement (contract) instances — token-based lifecycle
	CREATE TABLE IF NOT EXISTS aggrements (
		id INTEGER PRIMARY KEY AUTOINCREMENT, token TEXT UNIQUE,
		template_id INTEGER, employer_id INTEGER, employee_id INTEGER, passport TEXT,
		employee_name TEXT, phone_no TEXT, email TEXT, language TEXT DEFAULT 'he',
		status TEXT DEFAULT 'pending', rendered_html TEXT, signature TEXT,
		created_at TEXT, sent_at TEXT, signed_at TEXT
	);

	-- medical_forms: EXACT Perla columns + token/lifecycle (for perla-compatible pull-back)
	CREATE TABLE IF NOT EXISTS medical_forms (
		id INTEGER PRIMARY KEY AUTOINCREMENT, token TEXT UNIQUE,
		employee_id INTEGER, employer_id INTEGER, employment_id INTEGER, insurance_company_id INTEGER,
		template_key TEXT, language TEXT DEFAULT 'he', status TEXT DEFAULT 'pending',
		` + mfCols.String() + `
		signiture TEXT DEFAULT '', removed INTEGER DEFAULT 0,
		created_at TEXT, updated_at TEXT, signed_at TEXT
	);

	CREATE TABLE IF NOT EXISTS documents (
		id INTEGER PRIMARY KEY AUTOINCREMENT, token TEXT,
		employer_id INTEGER, employee_id INTEGER, kind TEXT, filename TEXT, path TEXT,
		created_at TEXT
	);

	-- employer custom forms: each employer designs a branded form (logo + styling + fields)
	CREATE TABLE IF NOT EXISTS employer_forms (
		id INTEGER PRIMARY KEY AUTOINCREMENT, employer_id INTEGER,
		title TEXT, logo_url TEXT, primary_color TEXT DEFAULT '#143a7b',
		intro TEXT, notify_email TEXT, fields TEXT DEFAULT '[]',
		created_at TEXT, updated_at TEXT
	);
	-- a request to an employee to fill a specific employer form (token-based)
	CREATE TABLE IF NOT EXISTS employer_form_submissions (
		id INTEGER PRIMARY KEY AUTOINCREMENT, token TEXT UNIQUE,
		form_id INTEGER, employer_id INTEGER, employee_id INTEGER,
		employee_name TEXT, phone_no TEXT, email TEXT, status TEXT DEFAULT 'pending',
		answers TEXT DEFAULT '{}', signature TEXT DEFAULT '',
		created_at TEXT, filled_at TEXT
	);

	-- isure = insurance confirmation certificate (אישור ביטוח), per insurer, with policy fields
	CREATE TABLE IF NOT EXISTS isure_certificates (
		id INTEGER PRIMARY KEY AUTOINCREMENT, token TEXT UNIQUE,
		insurer TEXT, employee_id INTEGER, employer_id INTEGER,
		employee_name TEXT, passport TEXT, kp_no TEXT, policy_no TEXT,
		start_date TEXT, end_date TEXT, created_at TEXT
	);

	-- KP (health-fund) cards: generated per employee, text over a card background
	CREATE TABLE IF NOT EXISTS kp_cards (
		id INTEGER PRIMARY KEY AUTOINCREMENT, token TEXT UNIQUE,
		card_type TEXT, employee_id INTEGER, employer_id INTEGER,
		name TEXT, uid TEXT, passport TEXT, created_at TEXT
	);

	-- injury claim forms (T-250): fields positioned over the scanned form image, like medical forms
	CREATE TABLE IF NOT EXISTS injury_forms (
		id INTEGER PRIMARY KEY AUTOINCREMENT, token TEXT UNIQUE, template_key TEXT,
		employee_id INTEGER, employer_id INTEGER,
		employer_name TEXT, employer_phone TEXT, employer_fax TEXT, employer_tax_no TEXT,
		employer_street TEXT, employer_house_no TEXT, employer_city TEXT, employer_postal_code TEXT,
		employee_first_name TEXT, employee_last_name TEXT, employee_passport TEXT, employee_kp TEXT,
		employee_occupation TEXT, gender TEXT,
		injury_date TEXT, injury_time TEXT, injury_location TEXT, injury_address TEXT,
		injury_description TEXT, injured_limb TEXT, disclaimer TEXT,
		signed_by TEXT, role TEXT, signed_at TEXT, signature TEXT, employer_stamp TEXT,
		status TEXT DEFAULT 'draft', perla_id INTEGER, pushed_at TEXT, created_at TEXT
	);

	-- call tracking for debugging every API hit
	CREATE TABLE IF NOT EXISTS api_calls (
		id INTEGER PRIMARY KEY AUTOINCREMENT, ts TEXT, method TEXT, path TEXT,
		status INTEGER, duration_ms INTEGER, caller TEXT, request_body TEXT, response_summary TEXT
	);
	-- employer branding/legal assets (logo, stamp, lawyer signature) — kept out of the
	-- employers row and normalised per kind so a row stays light and assets are optional.
	CREATE TABLE IF NOT EXISTS employer_assets (
		id INTEGER PRIMARY KEY AUTOINCREMENT, employer_id INTEGER NOT NULL,
		kind TEXT NOT NULL, filename TEXT, content_type TEXT, data_base64 TEXT,
		UNIQUE(employer_id, kind)
	);
	CREATE UNIQUE INDEX IF NOT EXISTS idx_employers_perla ON employers(perla_id);
	CREATE INDEX IF NOT EXISTS idx_managers_emp ON managers(employer_id);
	CREATE INDEX IF NOT EXISTS idx_assets_emp ON employer_assets(employer_id);
	CREATE INDEX IF NOT EXISTS idx_mf_token ON medical_forms(token);
	CREATE INDEX IF NOT EXISTS idx_ag_token ON aggrements(token);
	CREATE INDEX IF NOT EXISTS idx_q_company ON questions(insurance_company_id);
	CREATE INDEX IF NOT EXISTS idx_calls_ts ON api_calls(ts);
	`
	if _, err := db.Exec(stmts); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	// additive column migrations for existing DBs (ignore "duplicate column name")
	for _, col := range []string{
		`ALTER TABLE employers ADD COLUMN industry TEXT`,
		`ALTER TABLE employers ADD COLUMN address TEXT`,
		`ALTER TABLE isure_certificates ADD COLUMN brand_logo TEXT`,
	} {
		if _, err := db.Exec(col); err != nil && !strings.Contains(err.Error(), "duplicate column") {
			log.Fatalf("migrate column: %v", err)
		}
	}
}

type seedData struct {
	InsuranceCompanies []struct {
		ID      int    `json:"id"`
		Name    string `json:"name"`
		LogoURL string `json:"logo_url"`
	} `json:"insurance_companies"`
	AggrementTemplates []struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		Code     string `json:"code"`
		Language string `json:"language"`
		Year     int    `json:"year"`
		Body     string `json:"body"`
	} `json:"aggrement_templates"`
	Questions []struct {
		ID         int    `json:"id"`
		CompanyID  int    `json:"insurance_company_id"`
		Key        string `json:"key"`
		Hebrew     string `json:"hebrew"`
		English    string `json:"english"`
		Russian    string `json:"russian"`
		Chinese    string `json:"chinese"`
		Romanian   string `json:"romanian"`
		Thai       string `json:"thai"`
		Hindu      string `json:"hindu"`
		Tigray     string `json:"tigray"`
		Sinhala    string `json:"sinhala"`
	} `json:"questions"`
	Employers []map[string]interface{} `json:"employers"`
}

func seedIfEmpty() {
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM aggrement_templates`).Scan(&n)
	if n > 0 {
		log.Printf("DB already seeded (%d agreement templates)", n)
		return
	}
	b, err := os.ReadFile("data/seed-data.json")
	if err != nil {
		log.Printf("seed-data.json not found (%v) - starting with an empty database", err)
		return
	}
	var s seedData
	if err := json.Unmarshal(b, &s); err != nil {
		log.Fatalf("parse seed-data.json: %v", err)
	}
	tx, _ := db.Begin()

	companyByName := map[string]int{}
	for _, c := range s.InsuranceCompanies {
		tx.Exec(`INSERT INTO insurance_companies(id,name,logo_url) VALUES(?,?,?)`, c.ID, c.Name, c.LogoURL)
		companyByName[c.Name] = c.ID
	}
	for _, t := range s.AggrementTemplates {
		tx.Exec(`INSERT INTO aggrement_templates(perla_id,name,code,language,year,body) VALUES(?,?,?,?,?,?)`,
			t.ID, t.Name, t.Code, t.Language, t.Year, t.Body)
	}
	for i, q := range s.Questions {
		qtype := "yesno"
		if q.Key == "height" || q.Key == "weight" || q.Key == "no_of_smokes" {
			qtype = "text"
		}
		tx.Exec(`INSERT INTO questions(insurance_company_id,key,qtype,ordinal,hebrew,english,russian,chinese,romanian,thai,hindu,tigray,sinhala)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			q.CompanyID, q.Key, qtype, i, q.Hebrew, q.English, q.Russian, q.Chinese, q.Romanian, q.Thai, q.Hindu, q.Tigray, q.Sinhala)
	}
	// employers + derive the normalised managers & employer_agreements from the flat "mess"
	gs := func(m map[string]interface{}, k string) string {
		if v, ok := m[k]; ok && v != nil {
			if s, ok := v.(string); ok {
				return s
			}
		}
		return ""
	}
	for _, e := range s.Employers {
		res, _ := tx.Exec(`INSERT INTO employers(perla_id,name,uid,english_name,city,street,phone,email,contact,must_fill_medical_form)
			VALUES(?,?,?,?,?,?,?,?,?,?)`,
			int(toF(e["id"])), gs(e, "name"), gs(e, "uid"), gs(e, "english_name"), gs(e, "city"), gs(e, "street"),
			gs(e, "phone"), gs(e, "email"), gs(e, "contact"), b2i(e["must_fill_medical_form"]))
		empID, _ := res.LastInsertId()

		// managers: representative + lawyer (normalised out of the employer row)
		var repMgrID int64
		if gs(e, "representative_name") != "" {
			r, _ := tx.Exec(`INSERT INTO managers(employer_id,name,name_eng,uid,role,role_eng,is_lawyer) VALUES(?,?,?,?,?,?,0)`,
				empID, gs(e, "representative_name"), gs(e, "representative_name_eng"), gs(e, "representative_uid"),
				gs(e, "representative_role"), gs(e, "representative_role_eng"))
			repMgrID, _ = r.LastInsertId()
		}
		if gs(e, "lawyer_name") != "" {
			tx.Exec(`INSERT INTO managers(employer_id,name,uid,role,is_lawyer,lawyer_license) VALUES(?,?,?,?,1,?)`,
				empID, gs(e, "lawyer_name"), "", "עו\"ד", gs(e, "lawyer_license"))
		}
		// employer_agreements: one per insurer where data exists
		mkAgr := func(company string, daysKey, aggNo string) {
			cid, ok := companyByName[company]
			if !ok {
				return
			}
			days := int(toF(e[daysKey]))
			num := gs(e, aggNo)
			if days == 0 && num == "" {
				return
			}
			status := "draft"
			if gs(e, "signed_at") != "" {
				status = "signed"
			}
			tx.Exec(`INSERT INTO employer_agreements(employer_id,insurance_company_id,agreement_no,signed_by_manager_id,status,renew_days,policy_end_date,sent_at,signed_at)
				VALUES(?,?,?,?,?,?,?,?,?)`,
				empID, cid, num, repMgrID, status, days, gs(e, "policy_end_date"), gs(e, "sent_at"), gs(e, "signed_at"))
		}
		mkAgr("מנורה", "menora_days", "menora_aggrement_no")
		mkAgr("הראל", "harel_days", "")
		mkAgr("איילון", "ayalon_days", "")
	}
	if err := tx.Commit(); err != nil {
		log.Fatalf("seed commit: %v", err)
	}
	log.Printf("Seeded: %d companies, %d templates, %d questions, %d employers",
		len(s.InsuranceCompanies), len(s.AggrementTemplates), len(s.Questions), len(s.Employers))
}

func toF(v interface{}) float64 {
	if f, ok := v.(float64); ok {
		return f
	}
	return 0
}
func b2i(v interface{}) int {
	if b, ok := v.(bool); ok && b {
		return 1
	}
	return 0
}

func dbCount(table string) int {
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n)
	return n
}
