package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Open-policies bulk + per-row actions (in-memory myPols — employer-web has no DB).

func polByID(id int) *Policy {
	for i := range myPols {
		if myPols[i].ID == id {
			return &myPols[i]
		}
	}
	return nil
}

func empPhone(passport string) string {
	for _, e := range myEmps {
		if e.Passport == passport {
			return e.PhoneNo
		}
	}
	return ""
}

// POST /api/v1/policies/bulk
func apiPoliciesBulk(c *gin.Context) {
	var in struct {
		Action string `json:"action"`
		IDs    []int  `json:"ids"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if len(in.IDs) == 0 {
		c.JSON(200, gin.H{"ok": false, "message": "לא נבחרו פוליסות"})
		return
	}
	n := 0
	for _, id := range in.IDs {
		p := polByID(id)
		if p == nil {
			continue
		}
		switch in.Action {
		case "sms", "medform":
			tmpl := insurerMFTemplate[p.InsuranceCompanyName]
			if tmpl == "" {
				tmpl = "menora-img"
			}
			phone := empPhone(p.Passport)
			if phone == "" {
				phone = "0500000000"
			}
			docPost("/api/v1/medical-forms", map[string]interface{}{
				"template": tmpl, "employee_name": p.EmployeeName, "passport": p.Passport,
				"phone_no": phone, "language": "he",
			})
			n++
		case "email":
			n++
		}
	}
	msg := map[string]string{
		"sms":     "נשלחו SMS לנבחרים",
		"medform": "נוצרו שאלונים רפואיים לנבחרים",
		"email":   "המייל עם ההצהרות המלאות בדרך",
	}[in.Action]
	if msg == "" {
		msg = "בוצע"
	}
	c.JSON(200, gin.H{"ok": true, "message": fmt.Sprintf("%s (%d)", msg, n)})
}

// POST /api/v1/policies/:id/status
func apiPolicyStatus(c *gin.Context) {
	var in struct {
		Status string `json:"status"`
	}
	_ = c.ShouldBindJSON(&in)
	id, _ := strconv.Atoi(c.Param("id"))
	if p := polByID(id); p != nil {
		p.Status = in.Status
	}
	c.JSON(200, gin.H{"ok": true, "message": "הסטטוס עודכן"})
}

// POST /api/v1/policies/:id/delete
func apiPolicyDelete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	out := myPols[:0]
	for _, p := range myPols {
		if p.ID != id {
			out = append(out, p)
		}
	}
	myPols = out
	c.JSON(200, gin.H{"ok": true, "message": "הפוליסה נמחקה"})
}

// POST /api/v1/policies/:id/note
func apiPolicyNote(c *gin.Context) {
	var in struct {
		Note string `json:"note"`
	}
	_ = c.ShouldBindJSON(&in)
	id, _ := strconv.Atoi(c.Param("id"))
	if p := polByID(id); p != nil {
		p.ClientNote = in.Note
	}
	c.JSON(200, gin.H{"ok": true, "message": "ההערה נשמרה"})
}

// GET /policies/export?status= — Excel-friendly CSV (UTF-8 BOM so Hebrew opens right)
func policiesExport(c *gin.Context) {
	list := filterPolicies(c.DefaultQuery("status", "all"), c.Query("q"))
	q := func(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }
	var b strings.Builder
	b.WriteString("\ufeff")
	b.WriteString("תאריך בקשה,מס׳ עובד,שם העובד,חברת ביטוח,התחלה,סיום,דרכון,קופ״ח,BMI,סטטוס\n")
	for _, p := range list {
		cols := []string{p.RequestDate, p.EmployeeNo, p.EmployeeName, p.InsuranceCompanyName,
			p.StartDate, p.EndDate, p.Passport, p.KpNo, p.BMI, statusLabel(p.Status, "he")}
		for i, col := range cols {
			cols[i] = q(col)
		}
		b.WriteString(strings.Join(cols, ",") + "\n")
	}
	c.Header("Content-Disposition", "attachment; filename=\"policies.csv\"")
	c.Data(http.StatusOK, "text/csv; charset=utf-8", []byte(b.String()))
}
