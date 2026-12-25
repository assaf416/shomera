package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Shared policy change-request store (renew/cancel/update) created by the employer
// app, read by the agent app — so employer-initiated requests are visible cross-app.
// Same hub pattern as messages, keyed by employer_id.

func migrateChangeRequests() {
	db.Exec(`CREATE TABLE IF NOT EXISTS change_requests (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		employer_id INTEGER, employer_name TEXT,
		policy_id INTEGER, passport TEXT, employee_name TEXT,
		kind TEXT, detail TEXT, status TEXT, source TEXT, created_at TEXT
	);
	CREATE INDEX IF NOT EXISTS idx_cr_emp ON change_requests(employer_id);`)
}

// POST /api/v1/change-requests
func apiCRCreate(c *gin.Context) {
	var in struct {
		EmployerID   int    `json:"employer_id"`
		EmployerName string `json:"employer_name"`
		PolicyID     int    `json:"policy_id"`
		Passport     string `json:"passport"`
		EmployeeName string `json:"employee_name"`
		Kind         string `json:"kind"`
		Detail       string `json:"detail"`
		Status       string `json:"status"`
		Source       string `json:"source"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if in.EmployerID == 0 || in.Kind == "" {
		c.JSON(400, gin.H{"error": "employer_id and kind required"})
		return
	}
	if in.Status == "" {
		in.Status = "ממתין"
	}
	if in.Source == "" {
		in.Source = "employer"
	}
	res, err := db.Exec(`INSERT INTO change_requests(employer_id,employer_name,policy_id,passport,employee_name,kind,detail,status,source,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?)`,
		in.EmployerID, in.EmployerName, in.PolicyID, in.Passport, in.EmployeeName, in.Kind, in.Detail, in.Status, in.Source, now())
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	c.JSON(http.StatusOK, gin.H{"ok": true, "id": id})
}

// GET /api/v1/change-requests?employer_id=X  (employer_id optional)
func apiCRList(c *gin.Context) {
	cols := `id,employer_id,employer_name,policy_id,passport,employee_name,kind,detail,status,source,created_at`
	var rows []map[string]interface{}
	if eid := c.Query("employer_id"); eid != "" {
		rows = query(`SELECT `+cols+` FROM change_requests WHERE employer_id=? ORDER BY id DESC`, eid)
	} else {
		rows = query(`SELECT ` + cols + ` FROM change_requests ORDER BY id DESC`)
	}
	c.JSON(http.StatusOK, gin.H{"change_requests": rows})
}
