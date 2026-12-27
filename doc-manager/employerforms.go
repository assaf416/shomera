package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// ---------- pages ----------

func employerFormsPage(c *gin.Context) {
	d := base("empforms", "טפסי מעסיק")
	forms := query(`SELECT f.id,f.title,f.employer_id,f.notify_email,e.name AS employer_name,
		(SELECT COUNT(*) FROM employer_form_submissions s WHERE s.form_id=f.id) AS subs,
		(SELECT COUNT(*) FROM employer_form_submissions s WHERE s.form_id=f.id AND s.status='filled') AS filled
		FROM employer_forms f LEFT JOIN employers e ON e.id=f.employer_id ORDER BY f.id DESC`)
	d["forms"] = forms
	c.HTML(http.StatusOK, "layout.html", d)
}

func formBuilderPage(c *gin.Context) {
	id := c.Param("id")
	var row map[string]interface{}
	if id == "new" {
		row = map[string]interface{}{"id": 0, "title": "", "logo_url": "", "primary_color": "#143a7b",
			"intro": "", "notify_email": "", "fields": "[]"}
	} else {
		rows := query(`SELECT id,title,logo_url,primary_color,intro,notify_email,fields,employer_id FROM employer_forms WHERE id=?`, id)
		if len(rows) == 0 {
			c.String(404, "טופס לא נמצא")
			return
		}
		row = rows[0]
	}
	employers := query(`SELECT id,name FROM employers ORDER BY name LIMIT 60`)
	c.HTML(http.StatusOK, "form-builder.html", gin.H{
		"title": "עורך טופס מעסיק", "form": row, "formJSON": gin.H{
			"id": row["id"], "title": row["title"], "logo_url": row["logo_url"],
			"primary_color": row["primary_color"], "intro": row["intro"],
			"notify_email": row["notify_email"], "employer_id": row["employer_id"],
			"fields": json.RawMessage(str(row["fields"])),
		},
		"employers": employers,
	})
}

// GET /f/:token — employee fills the branded form
func formFillPage(c *gin.Context) {
	rows := query(`SELECT s.token,s.status,s.employee_name,f.title,f.logo_url,f.primary_color,f.intro,f.fields
		FROM employer_form_submissions s JOIN employer_forms f ON f.id=s.form_id WHERE s.token=?`, c.Param("token"))
	if len(rows) == 0 {
		c.String(404, "הטופס לא נמצא")
		return
	}
	s := rows[0]
	if s["status"] == "filled" {
		c.Redirect(http.StatusFound, "/f/"+c.Param("token")+"/filled")
		return
	}
	c.HTML(http.StatusOK, "form-fill.html", gin.H{
		"title": str(s["title"]), "token": s["token"],
		"logo": s["logo_url"], "color": s["primary_color"], "intro": s["intro"],
		"employeeName": s["employee_name"],
		"fieldsJSON":   json.RawMessage(str(s["fields"])),
		"postUrl":      "/api/v1/f/" + str(s["token"]),
	})
}

func formFilledPage(c *gin.Context) {
	rows := query(`SELECT s.status,f.primary_color,f.title FROM employer_form_submissions s JOIN employer_forms f ON f.id=s.form_id WHERE s.token=?`, c.Param("token"))
	if len(rows) == 0 {
		c.String(404, "לא נמצא")
		return
	}
	c.HTML(http.StatusOK, "form-filled.html", gin.H{"title": str(rows[0]["title"]), "color": rows[0]["primary_color"]})
}

// ---------- APIs ----------

func apiSaveEmployerForm(c *gin.Context) {
	var in struct {
		ID           int             `json:"id"`
		EmployerID   int             `json:"employer_id"`
		Title        string          `json:"title"`
		LogoURL      string          `json:"logo_url"`
		PrimaryColor string          `json:"primary_color"`
		Intro        string          `json:"intro"`
		NotifyEmail  string          `json:"notify_email"`
		Fields       json.RawMessage `json:"fields"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	fields := string(in.Fields)
	if fields == "" {
		fields = "[]"
	}
	if in.ID > 0 {
		db.Exec(`UPDATE employer_forms SET employer_id=?,title=?,logo_url=?,primary_color=?,intro=?,notify_email=?,fields=?,updated_at=? WHERE id=?`,
			in.EmployerID, in.Title, in.LogoURL, in.PrimaryColor, in.Intro, in.NotifyEmail, fields, now(), in.ID)
		c.JSON(200, gin.H{"id": in.ID, "saved": true})
		return
	}
	res, _ := db.Exec(`INSERT INTO employer_forms(employer_id,title,logo_url,primary_color,intro,notify_email,fields,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?)`, in.EmployerID, in.Title, in.LogoURL, in.PrimaryColor, in.Intro, in.NotifyEmail, fields, now(), now())
	id, _ := res.LastInsertId()
	c.JSON(200, gin.H{"id": id, "saved": true})
}

// POST /api/v1/employer-forms/:id/send — invite an employee to fill the form
func apiSendEmployerForm(c *gin.Context) {
	var in struct {
		EmployeeID   int    `json:"employee_id"`
		EmployeeName string `json:"employee_name"`
		PhoneNo      string `json:"phone_no"`
		Email        string `json:"email"`
		Language     string `json:"language"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	frows := query(`SELECT id,employer_id,title FROM employer_forms WHERE id=?`, c.Param("id"))
	if len(frows) == 0 {
		c.JSON(404, gin.H{"error": "form not found"})
		return
	}
	if in.PhoneNo == "" && in.Email == "" {
		c.JSON(400, gin.H{"error": "phone_no or email required"})
		return
	}
	f := frows[0]
	token := newToken()
	db.Exec(`INSERT INTO employer_form_submissions(token,form_id,employer_id,employee_id,employee_name,phone_no,email,status,created_at)
		VALUES(?,?,?,?,?,?,?, 'pending', ?)`,
		token, f["id"], f["employer_id"], in.EmployeeID, in.EmployeeName, in.PhoneNo, in.Email, now())
	fillURL := cfg.Server.PublicBaseURL + "/f/" + token
	// reuse the invite sender with a generic form message
	delivery := map[string]string{}
	txt := fmt.Sprintf("שלום %s, נא למלא את הטופס \"%s\": %s", in.EmployeeName, str(f["title"]), fillURL)
	if in.PhoneNo != "" {
		if cfg.SendEnabled {
			if _, err := msg.SendSMS(in.PhoneNo, txt); err != nil {
				delivery["sms"] = "error: " + err.Error()
			} else {
				delivery["sms"] = "sent"
			}
		} else {
			delivery["sms"] = "DRY-RUN"
		}
	}
	if in.Email != "" {
		body := fmt.Sprintf(`<p dir="rtl">שלום %s,</p><p dir="rtl">נא למלא את הטופס: <a href="%s">%s</a></p>`, in.EmployeeName, fillURL, fillURL)
		if cfg.SendEnabled {
			if err := msg.SendEmail(in.Email, str(f["title"]), body); err != nil {
				delivery["email"] = "error: " + err.Error()
			} else {
				delivery["email"] = "sent"
			}
		} else {
			delivery["email"] = "DRY-RUN"
		}
	}
	c.JSON(200, gin.H{"token": token, "fill_url": fillURL, "delivery": delivery})
}

// POST /api/v1/f/:token — employee submits the filled form
func apiSubmitForm(c *gin.Context) {
	var body struct {
		Answers   map[string]interface{} `json:"answers"`
		Signature string                 `json:"signature"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	ansJSON, _ := json.Marshal(body.Answers)
	res, err := db.Exec(`UPDATE employer_form_submissions SET answers=?, signature=?, status='filled', filled_at=? WHERE token=?`,
		string(ansJSON), body.Signature, now(), c.Param("token"))
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(404, gin.H{"error": "token not found"})
		return
	}
	// optionally email the employer with the filled data
	notifyEmployer(c.Param("token"), body.Answers)
	markInvitationCompleted(c.Param("token"))
	c.JSON(200, gin.H{"token": c.Param("token"), "url": "/f/" + c.Param("token") + "/filled"})
}

func notifyEmployer(token string, answers map[string]interface{}) {
	rows := query(`SELECT f.notify_email,f.title,f.fields,s.employee_name FROM employer_form_submissions s
		JOIN employer_forms f ON f.id=s.form_id WHERE s.token=?`, token)
	if len(rows) == 0 {
		return
	}
	email := str(rows[0]["notify_email"])
	if email == "" {
		return
	}
	// build an HTML summary using the field labels
	var defs []struct {
		Key, Label string
	}
	_ = json.Unmarshal([]byte(str(rows[0]["fields"])), &defs)
	var b strings.Builder
	fmt.Fprintf(&b, `<h3>%s — %s</h3><table border="1" cellpadding="6" style="border-collapse:collapse">`,
		str(rows[0]["title"]), str(rows[0]["employee_name"]))
	for _, d := range defs {
		if d.Key == "signature" {
			continue
		}
		fmt.Fprintf(&b, `<tr><td><b>%s</b></td><td>%v</td></tr>`, d.Label, answers[d.Key])
	}
	b.WriteString("</table>")
	subj := "טופס מולא: " + str(rows[0]["title"])
	if cfg.SendEnabled {
		msg.SendEmail(email, subj, b.String())
	} else {
		fmt.Printf("[DRY-RUN EMAIL to employer %s] %s\n", email, subj)
	}
}
