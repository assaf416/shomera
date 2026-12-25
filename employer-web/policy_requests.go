package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Policy change-requests (renew / cancel / update) exposed as a RESTful API,
// mirroring Perla's Api::V2::PoliciesController — including the min-date
// validation derived from the employer's renew_days / cancel_days:
//   min_renew_date  = today - renew_days   (default 6)
//   min_cancel_date = today - cancel_days  (default 6)
// Dates are ISO (yyyy-mm-dd) so lexical comparison is chronological.

type ChangeReq struct {
	ID        int    `json:"id"`
	PolicyID  int    `json:"policy_id"`
	Passport  string `json:"passport"`
	Kind      string `json:"kind"`
	Detail    string `json:"detail"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UserName  string `json:"user_name"`
}

var (
	changeReqs   []ChangeReq
	changeReqSeq int
)

func todayISO() string { return time.Now().Format("2006-01-02") }

func daysAgoISO(days int) string {
	if days <= 0 {
		days = 6
	}
	return time.Now().AddDate(0, 0, -days).Format("2006-01-02")
}
func minRenewDate() string  { return daysAgoISO(employer.RenewDays) }
func minCancelDate() string { return daysAgoISO(employer.CancelDays) }

func addChangeReq(p *Policy, kind, detail string) ChangeReq {
	changeReqSeq++
	cr := ChangeReq{
		ID: changeReqSeq, PolicyID: p.ID, Passport: p.Passport, Kind: kind,
		Detail: detail, Status: "ממתין", CreatedAt: time.Now().Format("2006-01-02 15:04"), UserName: "מעסיק",
	}
	changeReqs = append([]ChangeReq{cr}, changeReqs...) // newest first
	// mirror to doc-manager (shared hub) so the agent app sees the request
	docPost("/api/v1/change-requests", map[string]interface{}{
		"employer_id": employerID, "employer_name": employer.Name,
		"policy_id": p.ID, "passport": p.Passport, "employee_name": p.EmployeeName,
		"kind": kind, "detail": detail, "status": "ממתין", "source": "employer",
	})
	return cr
}

// insurerNames — distinct insurers seen on this employer's policies + the common ones.
func insurerNames() []string {
	seen := map[string]bool{}
	out := []string{}
	add := func(n string) {
		n = strings.TrimSpace(n)
		if n != "" && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	for _, p := range myPols {
		add(p.InsuranceCompanyName)
	}
	for _, n := range []string{"מנורה", "איילון", "הכשרה", "הראל", "כלל", "מגדל", "הפניקס"} {
		add(n)
	}
	return out
}

func reqErr(c *gin.Context, msg string) {
	c.JSON(http.StatusUnprocessableEntity, gin.H{"ok": false, "status": "ERROR", "message": msg})
}

// POST /api/v2/policies/:id/renew  {req_start_date, req_end_date, insurance_company}
func apiPolicyRenew(c *gin.Context) {
	p := polByID(atoiParam(c, "id"))
	if p == nil {
		c.JSON(http.StatusNotFound, gin.H{"ok": false, "message": "פוליסה לא נמצאה"})
		return
	}
	var in struct {
		ReqStartDate     string `json:"req_start_date"`
		ReqEndDate       string `json:"req_end_date"`
		InsuranceCompany string `json:"insurance_company"`
	}
	_ = c.ShouldBindJSON(&in)
	s, e := strings.TrimSpace(in.ReqStartDate), strings.TrimSpace(in.ReqEndDate)
	if s == "" {
		reqErr(c, "תאריך התחלה נדרש")
		return
	}
	if e == "" {
		reqErr(c, "תאריך סיום נדרש")
		return
	}
	if e <= s {
		reqErr(c, "תאריך הסיום חייב להיות אחרי תאריך ההתחלה")
		return
	}
	if mn := minRenewDate(); s < mn {
		reqErr(c, "תאריך ההתחלה חייב להיות ב-"+mn+" או אחריו")
		return
	}
	p.StartDate, p.EndDate, p.Status, p.RequestDate = s, e, "renewal", todayISO()
	if in.InsuranceCompany != "" {
		p.InsuranceCompanyName = in.InsuranceCompany
	}
	cr := addChangeReq(p, "חידוש הפוליסה", "חידוש מ-"+s+" עד "+e)
	c.JSON(http.StatusOK, gin.H{"ok": true, "status": "OK", "message": "בקשת החידוש נרשמה", "change_request": cr, "policy": p})
}

// POST /api/v2/policies/:id/cancel  {req_cancel_date}
func apiPolicyCancel(c *gin.Context) {
	p := polByID(atoiParam(c, "id"))
	if p == nil {
		c.JSON(http.StatusNotFound, gin.H{"ok": false, "message": "פוליסה לא נמצאה"})
		return
	}
	var in struct {
		ReqCancelDate string `json:"req_cancel_date"`
	}
	_ = c.ShouldBindJSON(&in)
	cd := strings.TrimSpace(in.ReqCancelDate)
	if cd == "" {
		reqErr(c, "תאריך ביטול נדרש")
		return
	}
	if mn := minCancelDate(); cd < mn {
		reqErr(c, "תאריך הביטול חייב להיות ב-"+mn+" או אחריו")
		return
	}
	p.Status, p.EndDate, p.RequestDate = "cancel_request", cd, todayISO()
	cr := addChangeReq(p, "ביטול הפוליסה", "ביטול בתאריך "+cd)
	c.JSON(http.StatusOK, gin.H{"ok": true, "status": "OK", "message": "בקשת הביטול נרשמה", "change_request": cr, "policy": p})
}

// POST /api/v2/policies/:id/update  {req_start_date, req_end_date, insurance_company}
func apiPolicyUpdateReq(c *gin.Context) {
	p := polByID(atoiParam(c, "id"))
	if p == nil {
		c.JSON(http.StatusNotFound, gin.H{"ok": false, "message": "פוליסה לא נמצאה"})
		return
	}
	var in struct {
		ReqStartDate     string `json:"req_start_date"`
		ReqEndDate       string `json:"req_end_date"`
		InsuranceCompany string `json:"insurance_company"`
	}
	_ = c.ShouldBindJSON(&in)
	s, e := strings.TrimSpace(in.ReqStartDate), strings.TrimSpace(in.ReqEndDate)
	if s == "" || e == "" {
		reqErr(c, "תאריך התחלה ותאריך סיום נדרשים")
		return
	}
	if e <= s {
		reqErr(c, "תאריך הסיום חייב להיות אחרי תאריך ההתחלה")
		return
	}
	p.StartDate, p.EndDate, p.RequestDate = s, e, todayISO()
	if in.InsuranceCompany != "" {
		p.InsuranceCompanyName = in.InsuranceCompany
	}
	cr := addChangeReq(p, "עדכון הפוליסה", "עדכון תוקף: "+s+" עד "+e)
	c.JSON(http.StatusOK, gin.H{"ok": true, "status": "OK", "message": "בקשת העדכון נרשמה", "change_request": cr, "policy": p})
}

// GET /api/v2/policies/:id/change_requests
func apiPolicyChangeReqs(c *gin.Context) {
	id := atoiParam(c, "id")
	out := []ChangeReq{}
	for _, cr := range changeReqs {
		if cr.PolicyID == id {
			out = append(out, cr)
		}
	}
	c.JSON(http.StatusOK, gin.H{"change_requests": out})
}

// GET /api/v2/change_requests
func apiAllChangeReqs(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"change_requests": changeReqs})
}

func atoiParam(c *gin.Context, name string) int {
	n, _ := strconv.Atoi(c.Param(name))
	return n
}
