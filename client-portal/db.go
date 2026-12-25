package main

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var db *sql.DB

// mirrors the perla-client Rails schema (users / insurance_companies / translations).
// The real business data lives in Perla and is fetched over the API; this DB only
// holds the local user/session + translation dictionary.
func initDB(path string) {
	_ = os.MkdirAll(filepath.Dir(path), 0755)
	var err error
	db, err = sql.Open("sqlite", path)
	if err != nil {
		log.Fatalf("open sqlite: %v", err)
	}
	stmts := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT, role TEXT, token TEXT, language TEXT DEFAULT 'Hebrew', schema TEXT DEFAULT 'light',
		employer_id INTEGER, employer_name TEXT, email TEXT, mfa_approved INTEGER DEFAULT 1
	);
	CREATE TABLE IF NOT EXISTS insurance_companies (id INTEGER PRIMARY KEY, name TEXT);
	CREATE TABLE IF NOT EXISTS translations (id INTEGER PRIMARY KEY AUTOINCREMENT, hebrew TEXT, english TEXT);
	`
	if _, err := db.Exec(stmts); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	seed()
}

func seed() {
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	if n == 0 {
		db.Exec(`INSERT INTO users(name,role,language,schema,employer_id,employer_name,email,mfa_approved)
			VALUES(?,?,?,?,?,?,?,1)`,
			"מנהל דמו", "client", "Hebrew", "light", 1, "טאקו סיני בע\"מ", "demo@tako-sinai.co.il")
	}
	db.QueryRow(`SELECT COUNT(*) FROM insurance_companies`).Scan(&n)
	if n == 0 {
		for id, name := range map[int]string{1: "מנורה", 2: "איילון", 3: "הראל", 4: "הכשרה"} {
			db.Exec(`INSERT INTO insurance_companies(id,name) VALUES(?,?)`, id, name)
		}
	}
	db.QueryRow(`SELECT COUNT(*) FROM translations`).Scan(&n)
	if n == 0 {
		for he, en := range dict {
			db.Exec(`INSERT INTO translations(hebrew,english) VALUES(?,?)`, he, en)
		}
	}
}

type User struct {
	ID           int
	Name         string
	Language     string
	Schema       string
	EmployerID   int
	EmployerName string
	Email        string
}

// currentUser = the (single, demo) logged-in client user. The Rails app uses
// Devise; here we always resolve the seeded user so every page renders.
func currentUser() User {
	var u User
	db.QueryRow(`SELECT id,name,language,schema,employer_id,employer_name,email FROM users ORDER BY id LIMIT 1`).
		Scan(&u.ID, &u.Name, &u.Language, &u.Schema, &u.EmployerID, &u.EmployerName, &u.Email)
	if u.Schema == "" {
		u.Schema = "light"
	}
	if u.Language == "" {
		u.Language = "Hebrew"
	}
	return u
}

func setUserField(field, value string) {
	switch field {
	case "schema", "language":
		db.Exec(`UPDATE users SET `+field+`=? WHERE id=(SELECT id FROM users ORDER BY id LIMIT 1)`, value)
	}
}
