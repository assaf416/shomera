package main

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Agent global chat: a filterable list of employers on the left, the selected
// employer's conversation on the right. Messages live in doc-manager (the shared
// hub), so the employer-web app sees the same thread. A message may carry an
// employee/policy reference for context.

func toF(v interface{}) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	}
	return 0
}

type ChatMsg struct {
	Sender       string
	Body         string
	Passport     string
	EmployeeName string
	PolicyNo     string
	CreatedAt    string
	Mine         bool // sender == "agent"
}

type ChatPreview struct {
	LastBody   string
	LastSender string
	CreatedAt  string
	Count      int
	HasThread  bool
}

type ChatRow struct {
	EmployerRow
	Preview ChatPreview
}

// dbEmployerByID returns one employer row (name etc.) by id.
func dbEmployerByID(id int) (EmployerRow, bool) {
	for _, e := range dbEmployers("") {
		if e.ID == id {
			return e, true
		}
	}
	return EmployerRow{}, false
}

// dbEmployeesByEmployer — employees of one employer (for the attach-context picker).
func dbEmployeesByEmployer(id int) []Employee {
	out := []Employee{}
	for _, e := range dbEmployees("") {
		if e.EmployerID == id {
			out = append(out, e)
		}
	}
	return out
}

// GET /chat  (optional ?q= filter, ?employer_id= selected conversation)
func chatPage(c *gin.Context) {
	q := c.Query("q")
	employers := dbEmployers(q)

	// last-message preview per employer (from doc-manager)
	previews := map[int]ChatPreview{}
	if out, _, err := docGet("/api/v1/messages/threads"); err == nil {
		if arr, ok := out["threads"].([]interface{}); ok {
			for _, it := range arr {
				m, _ := it.(map[string]interface{})
				eid := int(toF(m["employer_id"]))
				previews[eid] = ChatPreview{
					LastBody: str(m["last_body"]), LastSender: str(m["last_sender"]),
					CreatedAt: str(m["created_at"]), Count: int(toF(m["cnt"])), HasThread: true,
				}
			}
		}
	}

	rows := make([]ChatRow, 0, len(employers))
	for _, e := range employers {
		rows = append(rows, ChatRow{e, previews[e.ID]})
	}

	// selected conversation
	sel := 0
	if s := c.Query("employer_id"); s != "" {
		sel, _ = strconv.Atoi(s)
	}
	var selEmp *EmployerRow
	var msgs []ChatMsg
	var chatEmployees []Employee
	if sel != 0 {
		if e, ok := dbEmployerByID(sel); ok {
			selEmp = &e
		}
		if out, _, err := docGet("/api/v1/messages?employer_id=" + strconv.Itoa(sel)); err == nil {
			if arr, ok := out["messages"].([]interface{}); ok {
				for _, it := range arr {
					m, _ := it.(map[string]interface{})
					s := str(m["sender"])
					msgs = append(msgs, ChatMsg{
						Sender: s, Body: str(m["body"]), Passport: str(m["passport"]),
						EmployeeName: str(m["employee_name"]), PolicyNo: str(m["policy_no"]),
						CreatedAt: str(m["created_at"]), Mine: s == "agent",
					})
				}
			}
		}
		chatEmployees = dbEmployeesByEmployer(sel)
	}

	c.HTML(http.StatusOK, "layout.html", gin.H{
		"forceMode": forceMode(c),
		"title":     "צ׳אט מעסיקים", "page": "chat",
		"rows": rows, "query": q, "count": len(rows),
		"selID": sel, "selEmp": selEmp, "messages": msgs, "chatEmployees": chatEmployees,
	})
}

// POST /chat/send  (form) — agent sends a message, then redirect back to the thread
func chatSend(c *gin.Context) {
	eid, _ := strconv.Atoi(c.PostForm("employer_id"))
	body := strings.TrimSpace(c.PostForm("body"))
	if eid == 0 || body == "" {
		c.Redirect(http.StatusSeeOther, "/chat?employer_id="+strconv.Itoa(eid))
		return
	}
	name := ""
	if e, ok := dbEmployerByID(eid); ok {
		name = e.Name
	}
	docPost("/api/v1/messages", map[string]interface{}{
		"employer_id": eid, "employer_name": name, "sender": "agent", "body": body,
		"passport": c.PostForm("passport"), "employee_name": c.PostForm("employee_name"),
		"policy_no": c.PostForm("policy_no"),
	})
	c.Redirect(http.StatusSeeOther, "/chat?employer_id="+strconv.Itoa(eid))
}
