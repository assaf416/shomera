package main

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// ---------- WEB ----------

func webHome(c *gin.Context) {
	u := currentUser()
	d := base("home", "ראשי")
	d["summary"] = getSummary(u.EmployerID)
	d["messages"] = getMessages(u.Email)
	c.HTML(http.StatusOK, "web-layout", d)
}

func webEmployees(c *gin.Context) {
	u := currentUser()
	toUpdate := strings.Contains(c.Query("v"), "update")
	d := base("employees", "עובדים")
	d["employees"] = getEmployees(u.EmployerID, toUpdate)
	d["toUpdate"] = toUpdate
	c.HTML(http.StatusOK, "web-layout", d)
}

func webEmployee(c *gin.Context) {
	u := currentUser()
	res := getEmployee(u.EmployerID, c.Query("passport"))
	d := base("employee", "פרטי עובד")
	d["employee"] = asMap(res["employee"])
	d["policies"] = asList(res["policies"])
	d["medical_forms"] = asList(res["medical_forms"])
	d["injuries"] = asList(res["injury_forms"])
	d["aggrements"] = asList(res["aggrements"])
	d["documents"] = asList(res["documents"])
	c.HTML(http.StatusOK, "web-layout", d)
}

func webNewEmployee(c *gin.Context) {
	d := base("new_employee", "עובד חדש")
	d["passport"] = c.Query("passport")
	c.HTML(http.StatusOK, "web-layout", d)
}

func webPolicies(c *gin.Context) {
	u := currentUser()
	header, list := policiesByView(getPolicies(u.EmployerID), c.Query("v"))
	d := base("policies", header)
	d["header"] = header
	d["policies"] = list
	c.HTML(http.StatusOK, "web-layout", d)
}

func webAggrements(c *gin.Context) {
	u := currentUser()
	d := base("aggrements", "חוזים")
	d["aggrements"] = getAggrements(u.EmployerID)
	c.HTML(http.StatusOK, "web-layout", d)
}

func webMedicalForms(c *gin.Context) {
	u := currentUser()
	empty, filled, uploaded := groupMedicalForms(getMedicalForms(u.EmployerID))
	d := base("medical_forms", "שאלונים רפואיים")
	d["empty"] = empty
	d["filled"] = filled
	d["uploaded"] = uploaded
	c.HTML(http.StatusOK, "web-layout", d)
}

func webInjuryReports(c *gin.Context) {
	u := currentUser()
	d := base("injury_reports", "דיווחי תאונות")
	d["injuries"] = getInjuryForms(u.EmployerID)
	c.HTML(http.StatusOK, "web-layout", d)
}

func webDocuments(c *gin.Context) {
	u := currentUser()
	d := base("documents", "מסמכים")
	d["documents"] = getDocuments(u.EmployerID)
	c.HTML(http.StatusOK, "web-layout", d)
}

func webSearch(c *gin.Context) {
	u := currentUser()
	q := c.Query("q")
	d := base("search", "חיפוש")
	d["q"] = q
	d["results"] = searchEmployees(getEmployees(u.EmployerID, false), q)
	c.HTML(http.StatusOK, "web-layout", d)
}

// ---------- MOBILE ----------

func mobileHome(c *gin.Context) {
	u := currentUser()
	d := base("home", "ראשי")
	d["summary"] = getSummary(u.EmployerID)
	d["messages"] = getMessages(u.Email)
	c.HTML(http.StatusOK, "mobile-layout", d)
}

func mobileEmployees(c *gin.Context) {
	u := currentUser()
	d := base("employees", "עובדים")
	d["employees"] = getEmployees(u.EmployerID, false)
	c.HTML(http.StatusOK, "mobile-layout", d)
}

func mobileEmployee(c *gin.Context) {
	u := currentUser()
	res := getEmployee(u.EmployerID, c.Query("passport"))
	d := base("employee", "פרטי עובד")
	d["employee"] = asMap(res["employee"])
	d["policies"] = asList(res["policies"])
	d["medical_forms"] = asList(res["medical_forms"])
	d["injuries"] = asList(res["injury_forms"])
	d["aggrements"] = asList(res["aggrements"])
	d["documents"] = asList(res["documents"])
	c.HTML(http.StatusOK, "mobile-layout", d)
}

func mobilePolicies(c *gin.Context) {
	u := currentUser()
	header, list := policiesByView(getPolicies(u.EmployerID), c.Query("v"))
	d := base("policies", header)
	d["header"] = header
	d["policies"] = list
	c.HTML(http.StatusOK, "mobile-layout", d)
}

func mobileAggrements(c *gin.Context) {
	u := currentUser()
	d := base("aggrements", "חוזים")
	d["aggrements"] = getAggrements(u.EmployerID)
	c.HTML(http.StatusOK, "mobile-layout", d)
}

func mobileMedicalForms(c *gin.Context) {
	u := currentUser()
	empty, filled, uploaded := groupMedicalForms(getMedicalForms(u.EmployerID))
	d := base("medical_forms", "שאלונים רפואיים")
	d["empty"] = empty
	d["filled"] = filled
	d["uploaded"] = uploaded
	c.HTML(http.StatusOK, "mobile-layout", d)
}

func mobileInjuryReports(c *gin.Context) {
	u := currentUser()
	d := base("injury_reports", "דיווחי תאונות")
	d["injuries"] = getInjuryForms(u.EmployerID)
	c.HTML(http.StatusOK, "mobile-layout", d)
}

func mobileDocuments(c *gin.Context) {
	u := currentUser()
	d := base("documents", "מסמכים")
	d["documents"] = getDocuments(u.EmployerID)
	c.HTML(http.StatusOK, "mobile-layout", d)
}

func mobileMessages(c *gin.Context) {
	u := currentUser()
	d := base("messages", "הודעות")
	d["messages"] = getMessages(u.Email)
	c.HTML(http.StatusOK, "mobile-layout", d)
}

func mobileSearch(c *gin.Context) {
	u := currentUser()
	q := c.Query("q")
	d := base("search", "חיפוש")
	d["q"] = q
	d["results"] = searchEmployees(getEmployees(u.EmployerID, false), q)
	c.HTML(http.StatusOK, "mobile-layout", d)
}

// ---------- helpers ----------

func groupMedicalForms(forms []map[string]interface{}) (empty, filled, uploaded []map[string]interface{}) {
	for _, f := range forms {
		switch str(f["status"]) {
		case "לא מולא":
			empty = append(empty, f)
		case "מולא":
			filled = append(filled, f)
		case "UPLOADED":
			uploaded = append(uploaded, f)
		}
	}
	return
}

func searchEmployees(emps []map[string]interface{}, q string) []map[string]interface{} {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil
	}
	out := []map[string]interface{}{}
	for _, e := range emps {
		hay := str(e["first_name"]) + " " + str(e["last_name"]) + " " + str(e["passport"]) + " " + str(e["phone_no"])
		if strings.Contains(strings.ToLower(hay), strings.ToLower(q)) {
			out = append(out, e)
		}
	}
	return out
}
