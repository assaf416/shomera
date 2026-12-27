package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

// Invitation system — doc-manager owns outbound SMS invites. Perla (or any caller)
// POSTs one invitation per message type; doc-manager renders the per-kind template,
// sends the SMS via the configured provider (upsend), and tracks the funnel:
//   pending -> sent -> clicked -> completed
// The SMS link points at /i/:token; clicking it records clicked_at and redirects to
// the public doc-manager route where the employee fills/signs/views the document.

// kind -> doc-manager public route prefix the invite redirects to on click
var invKindRoute = map[string]string{
	"medical_form":      "/m/",
	"exclusion_form":    "/m/",
	"employer_form":     "/f/",
	"isure":             "/isure/",
	"kp_card":           "/kp/",
	"injury_form":       "/injury/",
	"aggrement":         "/a/",
	"employee_document": "/a/",
	"expiration_notice": "/isure/",
}

// kind -> Hebrew label (for the admin UI + validation set)
var invKindLabel = map[string]string{
	"medical_form":      "הצהרה רפואית",
	"exclusion_form":    "טופס החרגה",
	"employer_form":     "טופס מעסיק",
	"isure":             "אישור ביטוח",
	"kp_card":           "כרטיס קופ״ח",
	"injury_form":       "דיווח פגיעה",
	"aggrement":         "הסכם העסקה",
	"employee_document": "חתימת מסמך",
	"expiration_notice": "התראת תפוגה",
}

// kind -> SMS body template (he default). {name} and {link} are substituted.
var invTemplates = map[string]string{
	"medical_form":      "שלום {name}, למילוי וחתימה על ההצהרה הרפואית לחץ/י כאן: {link}",
	"exclusion_form":    "שלום {name}, למילוי טופס ההחרגה לחץ/י כאן: {link}",
	"employer_form":     "שלום {name}, למילוי הטופס לחץ/י כאן: {link}",
	"isure":             "שלום {name}, אישור הביטוח הרפואי שלך זמין לצפייה והורדה: {link}",
	"kp_card":           "שלום {name}, כרטיס קופת החולים שלך זמין כאן: {link}",
	"injury_form":       "שלום {name}, טופס דיווח הפגיעה זמין כאן: {link}",
	"aggrement":         "שלום {name}, לחתימה על הסכם ההעסקה לחץ/י כאן: {link}",
	"employee_document": "שלום {name}, לחתימה על המסמך לחץ/י כאן: {link}",
	"expiration_notice": "שלום {name}, הביטוח הרפואי שלך עומד לפוג. לפרטים: {link}",
}

func migrateInvitations() {
	db.Exec(`CREATE TABLE IF NOT EXISTS invitations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		token TEXT UNIQUE,
		kind TEXT, employee_name TEXT, phone TEXT, language TEXT,
		target_token TEXT, target_url TEXT, message TEXT,
		status TEXT,                 -- pending | sent | failed | clicked | completed
		caller TEXT, sms_response TEXT,
		click_count INTEGER DEFAULT 0,
		created_at TEXT, sent_at TEXT, clicked_at TEXT, completed_at TEXT
	);
	CREATE INDEX IF NOT EXISTS idx_inv_target ON invitations(target_token);
	CREATE INDEX IF NOT EXISTS idx_inv_status ON invitations(status);`)
}

func renderInvTemplate(kind, name, link string) string {
	tmpl := invTemplates[kind]
	if tmpl == "" {
		tmpl = "שלום {name}, {link}"
	}
	return strings.NewReplacer("{name}", name, "{link}", link).Replace(tmpl)
}

func normPhone(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= '0' && r <= '9') || r == ',' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// sendSMS sends via the configured provider (upsend). Dry-run (log only) unless
// cfg.SendEnabled and an endpoint are set.
func sendSMS(phone, message string) (string, error) {
	phone = normPhone(phone)
	body := message + "\n\nTAKO INSURANCE AGENCY"
	if !cfg.SendEnabled || cfg.SMS.Endpoint == "" {
		log.Printf("[SMS dry-run] to=%s | %q", phone, body)
		return "DRY_RUN", nil
	}
	u, err := url.Parse(cfg.SMS.Endpoint)
	if err != nil {
		return "", err
	}
	mp := cfg.SMS.MessageParam
	if mp == "" {
		mp = "MessageString"
	}
	q := u.Query()
	q.Set("UserName", cfg.SMS.Username)
	q.Set("sender", cfg.SMS.Sender)
	q.Set("ApiToken", cfg.SMS.Token)
	q.Set("CellNumber", phone)
	q.Set(mp, body)
	u.RawQuery = q.Encode()
	resp, err := http.Get(u.String())
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	rb, _ := io.ReadAll(resp.Body)
	return fmt.Sprintf("%d %s", resp.StatusCode, strings.TrimSpace(string(rb))), nil
}

// POST /api/v1/invitations — create an invitation, render its template, send the SMS
func apiCreateInvitation(c *gin.Context) {
	var in struct {
		Kind         string `json:"kind"`
		EmployeeName string `json:"employee_name"`
		Phone        string `json:"phone"`
		Language     string `json:"language"`
		TargetToken  string `json:"target_token"`
		TargetURL    string `json:"target_url"`
		Message      string `json:"message"` // optional override ({name}/{link} substituted)
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if _, ok := invKindLabel[in.Kind]; !ok {
		c.JSON(400, gin.H{"error": "unknown invitation kind: " + in.Kind})
		return
	}
	if strings.TrimSpace(in.Phone) == "" {
		c.JSON(400, gin.H{"error": "phone is required"})
		return
	}

	// resolve the redirect target
	target := in.TargetURL
	if target == "" {
		route := invKindRoute[in.Kind]
		if route == "" || in.TargetToken == "" {
			c.JSON(400, gin.H{"error": "target_url, or a known kind + target_token, is required"})
			return
		}
		target = cfg.Server.PublicBaseURL + route + in.TargetToken
	}
	if in.TargetToken == "" {
		in.TargetToken = lastPathSegment(target)
	}

	token := newToken()
	link := cfg.Server.PublicBaseURL + "/i/" + token
	msg := in.Message
	if msg == "" {
		msg = renderInvTemplate(in.Kind, in.EmployeeName, link)
	} else {
		msg = strings.NewReplacer("{name}", in.EmployeeName, "{link}", link).Replace(msg)
	}
	caller := c.GetHeader("X-Caller")

	res, err := db.Exec(`INSERT INTO invitations(token,kind,employee_name,phone,language,target_token,target_url,message,status,caller,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		token, in.Kind, in.EmployeeName, in.Phone, in.Language, in.TargetToken, target, msg, "pending", caller, now())
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	id, _ := res.LastInsertId()

	smsResp, serr := sendSMS(in.Phone, msg)
	status := "sent"
	if serr != nil {
		status, smsResp = "failed", serr.Error()
	}
	db.Exec(`UPDATE invitations SET status=?, sms_response=?, sent_at=? WHERE id=?`, status, smsResp, now(), id)

	c.JSON(http.StatusOK, gin.H{
		"id": id, "token": token, "link": link, "target_url": target,
		"status": status, "message": msg,
	})
}

// GET /api/v1/invitations — list (filterable: kind, status, caller, q)
func apiListInvitations(c *gin.Context) {
	rows, total := invitationQuery(c.Query("kind"), c.Query("status"), c.Query("q"), 1, 500)
	c.JSON(http.StatusOK, gin.H{"invitations": rows, "total": total})
}

// GET /i/:token — public click handler: record the click, then redirect to the target
func invitationClick(c *gin.Context) {
	token := c.Param("token")
	rows := query(`SELECT target_url FROM invitations WHERE token=?`, token)
	if len(rows) == 0 {
		c.String(http.StatusNotFound, "ההזמנה לא נמצאה")
		return
	}
	// first click stamps clicked_at; status advances to 'clicked' unless already completed
	db.Exec(`UPDATE invitations
		SET clicked_at = COALESCE(clicked_at, ?),
		    click_count = click_count + 1,
		    status = CASE WHEN status='completed' THEN 'completed' ELSE 'clicked' END
		WHERE token=?`, now(), token)
	target := docCell(rows[0]["target_url"])
	if target == "" {
		c.String(http.StatusBadRequest, "אין יעד להזמנה")
		return
	}
	c.Redirect(http.StatusFound, target)
}

// markInvitationCompleted advances any invitation for this target token to 'completed'
// (called from the fill/sign submit handlers to close the funnel).
func markInvitationCompleted(targetToken string) {
	if strings.TrimSpace(targetToken) == "" {
		return
	}
	db.Exec(`UPDATE invitations SET status='completed', completed_at=?
		WHERE target_token=? AND status IN ('pending','sent','clicked')`, now(), targetToken)
}

func lastPathSegment(u string) string {
	u = strings.TrimRight(u, "/")
	if i := strings.LastIndex(u, "/"); i >= 0 {
		return u[i+1:]
	}
	return u
}

func invitationQuery(kind, status, q string, page, pageSize int) ([]map[string]interface{}, int) {
	where := "1=1"
	args := []interface{}{}
	if kind != "" {
		where += " AND kind=?"
		args = append(args, kind)
	}
	if status != "" {
		where += " AND status=?"
		args = append(args, status)
	}
	if q = strings.TrimSpace(q); q != "" {
		like := "%" + q + "%"
		where += " AND (employee_name LIKE ? OR phone LIKE ? OR caller LIKE ?)"
		args = append(args, like, like, like)
	}
	var total int
	db.QueryRow("SELECT COUNT(*) FROM invitations WHERE "+where, args...).Scan(&total)
	if page < 1 {
		page = 1
	}
	off := (page - 1) * pageSize
	rows := query("SELECT * FROM invitations WHERE "+where+" ORDER BY id DESC LIMIT ? OFFSET ?",
		append(append([]interface{}{}, args...), pageSize, off)...)
	return rows, total
}
