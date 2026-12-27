package main

import (
	"html/template"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// mergeFields builds the [TOKEN] -> value map for an agreement from its stored
// data + the employer row + a representative/lawyer manager.
func mergeFields(agr map[string]interface{}, withSignature bool) map[string]string {
	m := map[string]string{
		"[EMPLOYEE-NAME]": str(agr["employee_name"]),
		"[PASSPORT]":      str(agr["passport"]),
		"[SIGN-DATE]":     str(agr["signed_at"]),
	}
	// employer
	if emp := query(`SELECT name,english_name,uid,city,street FROM employers WHERE id=?`, agr["employer_id"]); len(emp) == 1 {
		e := emp[0]
		m["[EMPLOYER-NAME]"] = str(e["name"])
		m["[EMPLOYER-NAME-ENG]"] = str(e["english_name"])
		m["[EMPLOYER-UID]"] = str(e["uid"])
		m["[EMPLOYER-ADDRESS]"] = strings.TrimSpace(str(e["street"]) + " " + str(e["city"]))
	}
	// representative + lawyer
	for _, mg := range query(`SELECT name,name_eng,uid,role,role_eng,is_lawyer,lawyer_license FROM managers WHERE employer_id=?`, agr["employer_id"]) {
		if toF(mg["is_lawyer"]) == 1 {
			m["[LAWYER-NAME]"] = str(mg["name"])
			m["[LAWYER-LICENSE]"] = str(mg["lawyer_license"])
		} else if m["[REP-NAME]"] == "" {
			m["[REP-NAME]"] = str(mg["name"])
			m["[REP-NAME-ENG]"] = str(mg["name_eng"])
			m["[REP-UID]"] = str(mg["uid"])
			m["[REP-ROLE]"] = str(mg["role"])
			m["[REP-ROLE-ENG]"] = str(mg["role_eng"])
		}
	}
	// signature: an <img> once signed, otherwise a blank underline
	if withSignature && str(agr["signature"]) != "" {
		m["[SIGNITURE]"] = `<img src="` + str(agr["signature"]) + `" style="height:60px;">`
	} else {
		m["[SIGNITURE]"] = `<span style="display:inline-block;min-width:160px;border-bottom:1px solid #333;">&nbsp;</span>`
	}
	m["[EMPLOYER-SIGNITURE]"] = ""
	return m
}

// renderAgreement fills the template body with merge fields for an agreement token.
func renderAgreement(token string, withSignature bool) (string, map[string]interface{}, bool) {
	rows := query(`SELECT a.*, t.body AS tbody, t.name AS tname FROM aggrements a
		LEFT JOIN aggrement_templates t ON t.id=a.template_id WHERE a.token=?`, token)
	if len(rows) == 0 {
		return "", nil, false
	}
	a := rows[0]
	body := str(a["tbody"])
	for k, v := range mergeFields(a, withSignature) {
		body = strings.ReplaceAll(body, k, v)
	}
	return body, a, true
}

// GET /a/:token — show the contract + signature pad
func agrSignPage(c *gin.Context) {
	html, a, ok := renderAgreement(c.Param("token"), false)
	if !ok {
		c.String(404, "החוזה לא נמצא")
		return
	}
	if str(a["status"]) == "signed" {
		c.Redirect(http.StatusFound, "/a/"+c.Param("token")+"/signed")
		return
	}
	c.HTML(http.StatusOK, "agr-sign.html", gin.H{
		"title":   "חתימה על חוזה",
		"token":   a["token"],
		"docHTML": template.HTML(html),
		"postUrl": "/api/v1/a/" + str(a["token"]),
	})
}

// POST /api/v1/a/:token — save signature, mark signed, fire webhook
func agrSubmit(c *gin.Context) {
	var body struct {
		Signature string `json:"signature"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Signature == "" {
		c.JSON(400, gin.H{"error": "signature required"})
		return
	}
	res, err := db.Exec(`UPDATE aggrements SET signature=?, status='signed', signed_at=? WHERE token=?`,
		body.Signature, now(), c.Param("token"))
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(404, gin.H{"error": "token not found"})
		return
	}
	// store the final rendered HTML (with signature baked in) for the PDF/signed view
	if html, a, ok := renderAgreement(c.Param("token"), true); ok {
		db.Exec(`UPDATE aggrements SET rendered_html=? WHERE token=?`, html, c.Param("token"))
		var empID, employerID int
		db.QueryRow(`SELECT employee_id, employer_id FROM aggrements WHERE token=?`, c.Param("token")).Scan(&empID, &employerID)
		_ = a
		fireWebhook("aggrement.signed", c.Param("token"), map[string]interface{}{"employee_id": empID, "employer_id": employerID})
	}
	markInvitationCompleted(c.Param("token"))
	c.JSON(200, gin.H{"token": c.Param("token"), "url": "/a/" + c.Param("token") + "/signed"})
}

// GET /a/:token/signed — read-only signed contract (print/PDF)
func agrSignedPage(c *gin.Context) {
	rows := query(`SELECT token,status,rendered_html FROM aggrements WHERE token=?`, c.Param("token"))
	if len(rows) == 0 {
		c.String(404, "לא נמצא")
		return
	}
	a := rows[0]
	if str(a["status"]) != "signed" {
		c.Redirect(http.StatusFound, "/a/"+c.Param("token"))
		return
	}
	html := str(a["rendered_html"])
	if html == "" {
		html, _, _ = renderAgreement(c.Param("token"), true)
	}
	c.HTML(http.StatusOK, "agr-signed.html", gin.H{
		"title": "חוזה חתום", "docHTML": template.HTML(html), "token": a["token"],
	})
}
