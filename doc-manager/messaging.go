package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Shared agent<->employer messaging store. doc-manager is the hub both web apps
// already call, so it holds the conversation threads (keyed by employer_id, the
// id both apps share from seed.json). A message may reference an employee/policy.

func migrateMessages() {
	db.Exec(`CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		employer_id INTEGER, employer_name TEXT,
		sender TEXT,                       -- 'agent' | 'employer'
		body TEXT,
		passport TEXT, employee_name TEXT, policy_no TEXT,
		created_at TEXT
	);
	CREATE INDEX IF NOT EXISTS idx_msg_emp ON messages(employer_id);`)
}

// POST /api/v1/messages — send a message
func apiMsgSend(c *gin.Context) {
	var in struct {
		EmployerID   int    `json:"employer_id"`
		EmployerName string `json:"employer_name"`
		Sender       string `json:"sender"`
		Body         string `json:"body"`
		Passport     string `json:"passport"`
		EmployeeName string `json:"employee_name"`
		PolicyNo     string `json:"policy_no"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if in.EmployerID == 0 || in.Body == "" {
		c.JSON(400, gin.H{"error": "employer_id and body required"})
		return
	}
	if in.Sender != "employer" {
		in.Sender = "agent"
	}
	res, err := db.Exec(`INSERT INTO messages(employer_id,employer_name,sender,body,passport,employee_name,policy_no,created_at)
		VALUES(?,?,?,?,?,?,?,?)`,
		in.EmployerID, in.EmployerName, in.Sender, in.Body, in.Passport, in.EmployeeName, in.PolicyNo, now())
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	c.JSON(http.StatusOK, gin.H{"ok": true, "id": id})
}

// GET /api/v1/messages?employer_id=X — a conversation thread
func apiMsgThread(c *gin.Context) {
	eid := c.Query("employer_id")
	msgs := query(`SELECT id,employer_id,employer_name,sender,body,passport,employee_name,policy_no,created_at
		FROM messages WHERE employer_id=? ORDER BY id`, eid)
	c.JSON(http.StatusOK, gin.H{"messages": msgs})
}

// GET /api/v1/messages/threads — one row per employer thread (last message), for the agent's chat list
func apiMsgThreads(c *gin.Context) {
	rows := query(`SELECT m.employer_id, m.employer_name, m.body AS last_body, m.sender AS last_sender, m.created_at,
		(SELECT COUNT(*) FROM messages m2 WHERE m2.employer_id=m.employer_id) AS cnt
		FROM messages m
		WHERE m.id IN (SELECT MAX(id) FROM messages GROUP BY employer_id)
		ORDER BY m.id DESC`)
	c.JSON(http.StatusOK, gin.H{"threads": rows})
}
