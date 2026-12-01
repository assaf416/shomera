package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"log"
	"time"

	_ "modernc.org/sqlite"
)

var db *sql.DB

// MedicalForm is the full lifecycle record: requested -> filled/signed.
type MedicalForm struct {
	ID           int               `json:"id"`
	Token        string            `json:"token"`
	Template     string            `json:"template"`
	EmployeeID   int               `json:"employee_id"`
	EmployerID   int               `json:"employer_id"`
	EmployeeName string            `json:"employee_name"`
	Passport     string            `json:"passport"`
	PhoneNo      string            `json:"phone_no"`
	Email        string            `json:"email"`
	Language     string            `json:"language"`
	Country      string            `json:"country"`
	Status       string            `json:"status"` // pending | signed
	Answers      map[string]string `json:"answers"`
	Signature    string            `json:"signature"`
	CreatedAt    string            `json:"created_at"`
	FilledAt     string            `json:"filled_at"`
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
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS medical_forms (
			id            INTEGER PRIMARY KEY AUTOINCREMENT,
			token         TEXT UNIQUE NOT NULL,
			template      TEXT NOT NULL,
			employee_id   INTEGER,
			employer_id   INTEGER,
			employee_name TEXT DEFAULT '',
			passport      TEXT DEFAULT '',
			phone_no      TEXT DEFAULT '',
			email         TEXT DEFAULT '',
			language      TEXT DEFAULT 'he',
			country       TEXT DEFAULT '',
			status        TEXT NOT NULL DEFAULT 'pending',
			answers       TEXT NOT NULL DEFAULT '{}',
			signature     TEXT NOT NULL DEFAULT '',
			created_at    TEXT NOT NULL,
			filled_at     TEXT DEFAULT ''
		);
		CREATE INDEX IF NOT EXISTS idx_mf_token ON medical_forms(token);
		CREATE INDEX IF NOT EXISTS idx_mf_employer ON medical_forms(employer_id);
	`)
	if err != nil {
		log.Fatalf("migrate: %v", err)
	}
}

func newToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b) // 32 hex chars
}

// createForm inserts a pending form request and returns it with token + id.
func createForm(m MedicalForm) (MedicalForm, error) {
	m.Token = newToken()
	if m.Status == "" {
		m.Status = "pending"
	}
	if m.Language == "" {
		m.Language = "he"
	}
	m.CreatedAt = time.Now().Format("2006-01-02 15:04")
	ans, _ := json.Marshal(m.Answers)
	res, err := db.Exec(`INSERT INTO medical_forms
		(token,template,employee_id,employer_id,employee_name,passport,phone_no,email,language,country,status,answers,signature,created_at,filled_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		m.Token, m.Template, m.EmployeeID, m.EmployerID, m.EmployeeName, m.Passport, m.PhoneNo, m.Email,
		m.Language, m.Country, m.Status, string(ans), m.Signature, m.CreatedAt, m.FilledAt)
	if err != nil {
		return m, err
	}
	id, _ := res.LastInsertId()
	m.ID = int(id)
	return m, nil
}

func formByToken(token string) (MedicalForm, bool) {
	row := db.QueryRow(`SELECT id,token,template,employee_id,employer_id,employee_name,passport,phone_no,email,language,country,status,answers,signature,created_at,filled_at
		FROM medical_forms WHERE token = ?`, token)
	return scanForm(row)
}

type scanner interface{ Scan(dest ...any) error }

func scanForm(row scanner) (MedicalForm, bool) {
	var m MedicalForm
	var ans string
	err := row.Scan(&m.ID, &m.Token, &m.Template, &m.EmployeeID, &m.EmployerID, &m.EmployeeName,
		&m.Passport, &m.PhoneNo, &m.Email, &m.Language, &m.Country, &m.Status, &ans, &m.Signature,
		&m.CreatedAt, &m.FilledAt)
	if err != nil {
		return m, false
	}
	_ = json.Unmarshal([]byte(ans), &m.Answers)
	if m.Answers == nil {
		m.Answers = map[string]string{}
	}
	return m, true
}

// submitForm stores answers + signature against a token and marks it signed.
func submitForm(token string, answers map[string]string, signature string) (MedicalForm, bool) {
	ans, _ := json.Marshal(answers)
	filledAt := time.Now().Format("2006-01-02 15:04")
	res, err := db.Exec(`UPDATE medical_forms SET answers=?, signature=?, status='signed', filled_at=? WHERE token=?`,
		string(ans), signature, filledAt, token)
	if err != nil {
		return MedicalForm{}, false
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return MedicalForm{}, false
	}
	return formByToken(token)
}

func listForms() []MedicalForm {
	out := []MedicalForm{}
	rows, err := db.Query(`SELECT id,token,template,employee_id,employer_id,employee_name,passport,phone_no,email,language,country,status,answers,signature,created_at,filled_at
		FROM medical_forms ORDER BY id DESC`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		if m, ok := scanForm(rows); ok {
			out = append(out, m)
		}
	}
	return out
}
