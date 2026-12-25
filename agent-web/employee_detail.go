package main

import (
	"database/sql"
	"log"
)

// Extra tables for the rich employee page: employments (employee↔employer, with
// emp_no + phone per employment, so one person can work for several employers at
// once) + the record cards (medical_forms, injury_forms, change_requests,
// documents). Everything is keyed by passport so the agent sees ALL employers.

func migrateExtras() {
	// employees gets an email column (edited from the toolbar)
	db.Exec(`ALTER TABLE employees ADD COLUMN email TEXT`)
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS employments (
			id INTEGER PRIMARY KEY AUTOINCREMENT, passport TEXT, employee_id INTEGER,
			employer_id INTEGER, employer_name TEXT, employee_no TEXT, department TEXT,
			phone_no TEXT, start_date TEXT, end_date TEXT, status TEXT
		);
		CREATE TABLE IF NOT EXISTS medical_forms (
			id INTEGER PRIMARY KEY AUTOINCREMENT, passport TEXT, employee_id INTEGER,
			employer_id INTEGER, employer_name TEXT, insurance_company_name TEXT,
			status TEXT, sent_at TEXT, signed_at TEXT
		);
		CREATE TABLE IF NOT EXISTS injury_forms (
			id INTEGER PRIMARY KEY AUTOINCREMENT, passport TEXT, employee_id INTEGER,
			employer_id INTEGER, employer_name TEXT, injury_date TEXT, injured_limb TEXT,
			injury_location TEXT, status TEXT
		);
		CREATE TABLE IF NOT EXISTS change_requests (
			id INTEGER PRIMARY KEY AUTOINCREMENT, passport TEXT, employee_id INTEGER,
			employer_id INTEGER, employer_name TEXT, kind TEXT, detail TEXT, status TEXT, created_at TEXT
		);
		CREATE TABLE IF NOT EXISTS documents (
			id INTEGER PRIMARY KEY AUTOINCREMENT, passport TEXT, employee_id INTEGER,
			employer_id INTEGER, employer_name TEXT, kind TEXT, filename TEXT, created_at TEXT
		);
	`)
	if err != nil {
		log.Fatalf("migrateExtras: %v", err)
	}
}

// seedExtras derives employments from policies, then enriches the busiest
// employee with a 2nd employer + full card data so the page showcases everything.
func seedExtras() {
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM employments`).Scan(&n)
	if n > 0 {
		return
	}
	tx, _ := db.Begin()
	// one employment per distinct (passport, employer) found in policies
	tx.Exec(`INSERT INTO employments(passport,employee_id,employer_id,employer_name,employee_no,department,phone_no,start_date,end_date,status)
		SELECT p.passport, p.employee_id, p.employer_id, p.employer_name,
		       MAX(p.employee_no), COALESCE(e.occupation,''), COALESCE(e.phone_no,''),
		       MIN(p.start_date), MAX(p.end_date), 'פעיל'
		FROM policies p LEFT JOIN employees e ON e.id=p.employee_id
		WHERE p.passport<>'' GROUP BY p.passport, p.employer_id`)
	tx.Commit()

	// pick the star demo employee: the passport with the most policies
	var passport string
	var empID int
	db.QueryRow(`SELECT passport, employee_id FROM policies WHERE passport<>'' GROUP BY passport ORDER BY COUNT(*) DESC LIMIT 1`).Scan(&passport, &empID)
	if passport == "" {
		return
	}
	// its primary employer (from an existing policy)
	var emp1ID int
	var emp1Name string
	db.QueryRow(`SELECT employer_id, employer_name FROM policies WHERE passport=? LIMIT 1`, passport).Scan(&emp1ID, &emp1Name)
	// a DIFFERENT employer to simulate a second concurrent employment
	var emp2ID int
	var emp2Name string
	db.QueryRow(`SELECT id, name FROM employers WHERE id<>? ORDER BY id LIMIT 1`, emp1ID).Scan(&emp2ID, &emp2Name)
	var phone string
	db.QueryRow(`SELECT phone_no FROM employees WHERE passport=? LIMIT 1`, passport).Scan(&phone)
	if phone == "" {
		phone = "0509910241"
	}
	db.Exec(`UPDATE employees SET phone_no=? WHERE passport=?`, phone, passport)

	tx2, _ := db.Begin()
	// second employment (another employer, different emp_no)
	tx2.Exec(`INSERT INTO employments(passport,employee_id,employer_id,employer_name,employee_no,department,phone_no,start_date,end_date,status)
		VALUES(?,?,?,?,?,?,?,?,?,?)`,
		passport, empID, emp2ID, emp2Name, "E-7788", "ניקיון", phone, "01/03/2026", "28/02/2027", "פעיל")

	// medical forms — a mix of unsigned (for the "send SMS" action) and signed, across both employers
	mf := func(employer int, name, status, sent, signed string) {
		tx2.Exec(`INSERT INTO medical_forms(passport,employee_id,employer_id,employer_name,insurance_company_name,status,sent_at,signed_at)
			VALUES(?,?,?,?,?,?,?,?)`, passport, empID, employer, name, "מנורה", status, sent, signed)
	}
	mf(emp1ID, emp1Name, "לא מולא", "10/12/2026", "")
	mf(emp1ID, emp1Name, "מולא", "02/11/2026", "05/11/2026")
	mf(emp2ID, emp2Name, "לא מולא", "12/12/2026", "")

	// injury forms
	tx2.Exec(`INSERT INTO injury_forms(passport,employee_id,employer_id,employer_name,injury_date,injured_limb,injury_location,status)
		VALUES(?,?,?,?,?,?,?,?)`, passport, empID, emp1ID, emp1Name, "03/11/2026", "יד ימין", "אתר בנייה", "דווח")

	// change requests
	cr := func(employer int, name, kind, detail, status string) {
		tx2.Exec(`INSERT INTO change_requests(passport,employee_id,employer_id,employer_name,kind,detail,status,created_at)
			VALUES(?,?,?,?,?,?,?,?)`, passport, empID, employer, name, kind, detail, status, "08/12/2026")
	}
	cr(emp1ID, emp1Name, "עדכון טלפון", "מספר חדש: "+phone, "ממתין")
	cr(emp2ID, emp2Name, "שינוי מספר עובד", "E-7788 → E-7790", "ממתין")

	// documents
	doc := func(employer int, name, kind, file string) {
		tx2.Exec(`INSERT INTO documents(passport,employee_id,employer_id,employer_name,kind,filename,created_at)
			VALUES(?,?,?,?,?,?,?)`, passport, empID, employer, name, kind, file, "01/01/2026")
	}
	doc(emp1ID, emp1Name, "דרכון", "passport.pdf")
	doc(emp1ID, emp1Name, "ויזה", "visa.pdf")
	doc(emp2ID, emp2Name, "אישור רפואי", "medical.pdf")
	tx2.Commit()
	log.Printf("Seeded employee extras for demo passport %s (2 employers)", passport)
}

// ---------- queries (all keyed by passport) ----------

func str(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func qrows(sqlStr string, args ...interface{}) []map[string]interface{} {
	rows, err := db.Query(sqlStr, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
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
			if b, ok := vals[i].([]byte); ok {
				m[c] = string(b)
			} else {
				m[c] = vals[i]
			}
		}
		out = append(out, m)
	}
	return out
}

func dbEmployeeByPassport(passport string) (Employee, bool) {
	var e Employee
	var email sql.NullString
	err := db.QueryRow(`SELECT id,first_name,last_name,passport,gender,birth_date,country,occupation,phone_no,city,status,employer_id,employer_name,kp_name,COALESCE(email,'')
		FROM employees WHERE passport=? LIMIT 1`, passport).Scan(
		&e.ID, &e.FirstName, &e.LastName, &e.Passport, &e.Gender, &e.BirthDate, &e.Country,
		&e.Occupation, &e.PhoneNo, &e.City, &e.Status, &e.EmployerID, &e.EmployerName, &e.KpName, &email)
	e.Email = email.String
	if err == sql.ErrNoRows {
		return e, false
	}
	return e, err == nil
}

func dbEmployments(passport string) []map[string]interface{} {
	return qrows(`SELECT id,employer_id,employer_name,employee_no,department,phone_no,start_date,end_date,status FROM employments WHERE passport=? ORDER BY id`, passport)
}
func dbPoliciesByPassport(passport string) []Policy {
	rows, err := db.Query(`SELECT `+policyCols+` FROM policies WHERE passport=? ORDER BY id`, passport)
	if err != nil {
		return []Policy{}
	}
	return scanPolicies(rows)
}
func dbMedicalForms(passport string) []map[string]interface{} {
	return qrows(`SELECT id,employer_name,insurance_company_name,status,sent_at,signed_at FROM medical_forms WHERE passport=? ORDER BY id`, passport)
}
func dbInjuryForms(passport string) []map[string]interface{} {
	return qrows(`SELECT id,employer_name,injury_date,injured_limb,injury_location,status FROM injury_forms WHERE passport=? ORDER BY id`, passport)
}
func dbChangeRequests(passport string) []map[string]interface{} {
	return qrows(`SELECT id,employer_name,kind,detail,status,created_at FROM change_requests WHERE passport=? ORDER BY id`, passport)
}
func dbDocuments(passport string) []map[string]interface{} {
	return qrows(`SELECT id,employer_name,kind,filename,created_at FROM documents WHERE passport=? ORDER BY id`, passport)
}
