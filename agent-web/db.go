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
	migrateExtras()
	seedExtras()
	migrateEmployerAssocs()
	seedEmployerAssocs()
}

func migrate() {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS employers (
			id INTEGER PRIMARY KEY, name TEXT, uid TEXT, city TEXT,
			phone_no TEXT, contact TEXT, email TEXT
		);
		CREATE TABLE IF NOT EXISTS employees (
			id INTEGER PRIMARY KEY, first_name TEXT, last_name TEXT, passport TEXT,
			gender TEXT, birth_date TEXT, country TEXT, occupation TEXT, phone_no TEXT,
			city TEXT, status TEXT, employer_id INTEGER, employer_name TEXT, kp_name TEXT
		);
		CREATE TABLE IF NOT EXISTS policies (
			id INTEGER PRIMARY KEY, employee_id INTEGER, employee_name TEXT,
			employer_id INTEGER, employer_name TEXT, insurance_company_name TEXT,
			policy_no TEXT, kp_no TEXT, kp_name TEXT, passport TEXT, employee_no TEXT,
			start_date TEXT, end_date TEXT, bmi TEXT, status TEXT, request_date TEXT, signed INTEGER
		);
		CREATE INDEX IF NOT EXISTS idx_pol_status ON policies(status);
		CREATE INDEX IF NOT EXISTS idx_emp_employer ON employees(employer_id);
	`)
	// extra columns shown on the open-policies view (handler, notes, editable client note)
	for _, col := range []string{
		`ALTER TABLE policies ADD COLUMN handler TEXT DEFAULT ''`,
		`ALTER TABLE policies ADD COLUMN notes TEXT DEFAULT ''`,
		`ALTER TABLE policies ADD COLUMN client_note TEXT DEFAULT ''`,
	} {
		db.Exec(col) // ignore "duplicate column" on existing DBs
	}
	if err != nil {
		log.Fatalf("migrate: %v", err)
	}
}

// seedIfEmpty loads seed.json into the DB the first time (when tables are empty).
func seedIfEmpty() {
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM policies`).Scan(&n)
	if n > 0 {
		log.Printf("DB already seeded (%d policies)", n)
		return
	}
	b, err := os.ReadFile("seed.json")
	if err != nil {
		log.Fatalf("cannot read seed.json: %v", err)
	}
	var s Store
	if err := json.Unmarshal(b, &s); err != nil {
		log.Fatalf("cannot parse seed.json: %v", err)
	}
	tx, _ := db.Begin()
	for _, e := range s.Employers {
		tx.Exec(`INSERT INTO employers VALUES(?,?,?,?,?,?,?)`,
			e.ID, e.Name, e.UID, e.City, e.PhoneNo, e.Contact, e.Email)
	}
	for _, e := range s.Employees {
		tx.Exec(`INSERT INTO employees VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			e.ID, e.FirstName, e.LastName, e.Passport, e.Gender, e.BirthDate, e.Country,
			e.Occupation, e.PhoneNo, e.City, e.Status, e.EmployerID, e.EmployerName, e.KpName)
	}
	for _, p := range s.Policies {
		signed := 0
		if p.Signed {
			signed = 1
		}
		tx.Exec(`INSERT INTO policies(id,employee_id,employee_name,employer_id,employer_name,insurance_company_name,policy_no,kp_no,kp_name,passport,employee_no,start_date,end_date,bmi,status,request_date,signed)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			p.ID, p.EmployeeID, p.EmployeeName, p.EmployerID, p.EmployerName, p.InsuranceCompanyName,
			p.PolicyNo, p.KpNo, p.KpName, p.Passport, p.EmployeeNo, p.StartDate, p.EndDate,
			p.BMI, p.Status, p.RequestDate, signed)
	}
	if err := tx.Commit(); err != nil {
		log.Fatalf("seed commit: %v", err)
	}
	log.Printf("Seeded DB from seed.json: %d employers, %d employees, %d policies",
		len(s.Employers), len(s.Employees), len(s.Policies))
}

// ---------- queries ----------

func dbStatusCounts() map[string]int {
	counts := map[string]int{}
	rows, err := db.Query(`SELECT status, COUNT(*) FROM policies GROUP BY status`)
	if err != nil {
		return counts
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var n int
		rows.Scan(&k, &n)
		counts[k] = n
	}
	return counts
}

func dbCount(table string) int {
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n)
	return n
}

func scanPolicies(rows *sql.Rows) []Policy {
	out := []Policy{}
	defer rows.Close()
	for rows.Next() {
		var p Policy
		var signed int
		var handler, notes, clientNote sql.NullString
		if err := rows.Scan(&p.ID, &p.EmployeeID, &p.EmployeeName, &p.EmployerID, &p.EmployerName,
			&p.InsuranceCompanyName, &p.PolicyNo, &p.KpNo, &p.KpName, &p.Passport, &p.EmployeeNo,
			&p.StartDate, &p.EndDate, &p.BMI, &p.Status, &p.RequestDate, &signed,
			&handler, &notes, &clientNote); err != nil {
			continue
		}
		p.Signed = signed == 1
		p.Handler, p.Notes, p.ClientNote = handler.String, notes.String, clientNote.String
		out = append(out, p)
	}
	return out
}

const policyCols = `id,employee_id,employee_name,employer_id,employer_name,insurance_company_name,policy_no,kp_no,kp_name,passport,employee_no,start_date,end_date,bmi,status,request_date,signed,COALESCE(handler,''),COALESCE(notes,''),COALESCE(client_note,'')`

func dbPolicies(status, q string) []Policy {
	sqlStr := `SELECT ` + policyCols + ` FROM policies WHERE 1=1`
	args := []interface{}{}
	if status != "" && status != "all" {
		sqlStr += ` AND status = ?`
		args = append(args, status)
	}
	if q = strings.TrimSpace(q); q != "" {
		like := "%" + strings.ToLower(q) + "%"
		sqlStr += ` AND (lower(employee_name) LIKE ? OR lower(employer_name) LIKE ? OR lower(passport) LIKE ? OR lower(policy_no) LIKE ? OR lower(employee_no) LIKE ?)`
		args = append(args, like, like, like, like, like)
	}
	sqlStr += ` ORDER BY id`
	rows, err := db.Query(sqlStr, args...)
	if err != nil {
		return []Policy{}
	}
	return scanPolicies(rows)
}

func dbRecentPolicies(limit int) []Policy {
	rows, err := db.Query(`SELECT `+policyCols+` FROM policies ORDER BY request_date DESC LIMIT ?`, limit)
	if err != nil {
		return []Policy{}
	}
	return scanPolicies(rows)
}

func dbEmployees(q string) []Employee {
	sqlStr := `SELECT id,first_name,last_name,passport,gender,birth_date,country,occupation,phone_no,city,status,employer_id,employer_name,kp_name FROM employees WHERE 1=1`
	args := []interface{}{}
	if q = strings.TrimSpace(q); q != "" {
		like := "%" + strings.ToLower(q) + "%"
		sqlStr += ` AND (lower(first_name) LIKE ? OR lower(last_name) LIKE ? OR lower(passport) LIKE ? OR lower(employer_name) LIKE ?)`
		args = append(args, like, like, like, like)
	}
	sqlStr += ` ORDER BY id`
	rows, err := db.Query(sqlStr, args...)
	if err != nil {
		return []Employee{}
	}
	defer rows.Close()
	out := []Employee{}
	for rows.Next() {
		var e Employee
		if err := rows.Scan(&e.ID, &e.FirstName, &e.LastName, &e.Passport, &e.Gender, &e.BirthDate,
			&e.Country, &e.Occupation, &e.PhoneNo, &e.City, &e.Status, &e.EmployerID, &e.EmployerName, &e.KpName); err != nil {
			continue
		}
		out = append(out, e)
	}
	return out
}

type EmployerRow struct {
	Employer
	EmployeeCount int
}

func dbEmployers(q string) []EmployerRow {
	sqlStr := `SELECT e.id,e.name,e.uid,e.city,e.phone_no,e.contact,e.email,
		(SELECT COUNT(*) FROM employees em WHERE em.employer_id=e.id) AS cnt
		FROM employers e WHERE 1=1`
	args := []interface{}{}
	if q = strings.TrimSpace(q); q != "" {
		like := "%" + strings.ToLower(q) + "%"
		sqlStr += ` AND (lower(e.name) LIKE ? OR lower(e.uid) LIKE ? OR lower(e.city) LIKE ? OR lower(e.contact) LIKE ?)`
		args = append(args, like, like, like, like)
	}
	sqlStr += ` ORDER BY e.id`
	rows, err := db.Query(sqlStr, args...)
	if err != nil {
		return []EmployerRow{}
	}
	defer rows.Close()
	out := []EmployerRow{}
	for rows.Next() {
		var r EmployerRow
		if err := rows.Scan(&r.ID, &r.Name, &r.UID, &r.City, &r.PhoneNo, &r.Contact, &r.Email, &r.EmployeeCount); err != nil {
			continue
		}
		out = append(out, r)
	}
	return out
}
