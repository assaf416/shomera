package main

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Employer-side chat: a single conversation with the agent, keyed by this
// employer's id. Messages live in doc-manager (the shared hub), so the agent's
// global chat and this page are the two ends of the same thread.

func str(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

type ChatMsg struct {
	Sender       string
	Body         string
	Passport     string
	EmployeeName string
	PolicyNo     string
	CreatedAt    string
	Mine         bool // sender == "employer"
}

// GET /messages
func messagesPage(c *gin.Context) {
	var msgs []ChatMsg
	if out, _, err := docGet("/api/v1/messages?employer_id=" + strconv.Itoa(employerID)); err == nil {
		if arr, ok := out["messages"].([]interface{}); ok {
			for _, it := range arr {
				m, _ := it.(map[string]interface{})
				s := str(m["sender"])
				msgs = append(msgs, ChatMsg{
					Sender: s, Body: str(m["body"]), Passport: str(m["passport"]),
					EmployeeName: str(m["employee_name"]), PolicyNo: str(m["policy_no"]),
					CreatedAt: str(m["created_at"]), Mine: s == "employer",
				})
			}
		}
	}
	h := base(c, "messages", "messages")
	h["messages"] = msgs
	h["chatEmployees"] = myEmps
	c.HTML(http.StatusOK, "layout.html", h)
}

// POST /messages/send (form)
func messagesSend(c *gin.Context) {
	body := strings.TrimSpace(c.PostForm("body"))
	if body == "" {
		c.Redirect(http.StatusSeeOther, "/messages")
		return
	}
	docPost("/api/v1/messages", map[string]interface{}{
		"employer_id": employerID, "employer_name": employer.Name, "sender": "employer",
		"body": body, "passport": c.PostForm("passport"),
		"employee_name": c.PostForm("employee_name"), "policy_no": c.PostForm("policy_no"),
	})
	c.Redirect(http.StatusSeeOther, "/messages")
}
