package main

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

// Data-driven document service (v2). Each document type declares the model fields
// it needs (pulled from the Perla Rails schema), and the service renders them to
// HTML (preview) or PDF (download, via headless Chrome). Perla's Api::V2 controllers
// load a record, serialize its fields, and POST them here — no data lives here.

type docField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}
type docSection struct {
	Title  string     `json:"title"`
	Fields []docField `json:"fields"`
}
type docType struct {
	Key      string       `json:"key"`
	Name     string       `json:"name"`
	Icon     string       `json:"icon"`
	Body     string       `json:"body"` // "medical" | "isure" | "kp" | "injury" | "generic"
	Sections []docSection `json:"sections"`
}

func f(k, l string) docField { return docField{k, l} }

// reusable sections (employer fields are namespaced employer_* to avoid collisions)
var secEmployee = docSection{"פרטי העובד", []docField{
	f("employee_name", "שם העובד"), f("passport", "דרכון"), f("employee_no", "מס׳ עובד"),
	f("phone_no", "טלפון"), f("kp_no", "מס׳ קופ״ח"), f("kp_name", "קופת חולים"),
	f("birth_date", "תאריך לידה"), f("gender", "מין"), f("country", "מדינה"), f("occupation", "עיסוק"),
}}
var secEmployer = docSection{"פרטי המעסיק", []docField{
	f("employer_name", "שם המעסיק"), f("employer_uid", "ח.פ. / ע.מ."), f("employer_contact", "איש קשר"),
	f("employer_phone", "טלפון"), f("employer_city", "עיר"), f("employer_street", "רחוב"),
}}
var secPolicy = docSection{"פרטי הפוליסה", []docField{
	f("policy_no", "מס׳ פוליסה"), f("insurance_company_name", "חברת ביטוח"),
	f("start_date", "תאריך התחלה"), f("end_date", "תאריך סיום"), f("status", "סטטוס"),
	f("bmi", "BMI"), f("department", "מחלקה"),
}}

// medical questionnaire fields (the full MedicalForm model, with Hebrew labels)
var medFields = []docField{
	f("height", "גובה"), f("weight", "משקל"), f("smoke", "מעשן/ת"), f("no_of_smokes", "כמות סיגריות"),
	f("quit_smoking_on", "הפסקת עישון"), f("alcohol", "אלכוהול"), f("drugs", "סמים"),
	f("heart", "לב"), f("blood", "מחלות דם"), f("respiratory", "מערכת הנשימה"), f("gastro", "מערכת העיכול"),
	f("kidneys", "כליות/דרכי שתן"), f("nervous", "מערכת העצבים"), f("mental", "נפשי"), f("metabolic", "מטבולי"),
	f("bones", "עצמות ומפרקים"), f("eyes", "עיניים"), f("otolaryngology", "אף-אוזן-גרון"), f("dermatology", "עור"),
	f("autoimmune", "אוטואימוני"), f("malignant", "ממאירות"), f("hiv", "HIV"), f("infectious", "מחלות מדבקות"),
	f("infectious_diseases", "מחלות זיהומיות"), f("chronic", "מחלה כרונית"), f("allergies", "אלרגיות"),
	f("hernia", "בקע"), f("hospitalize", "אשפוזים"), f("surgery", "ניתוחים"), f("diagnostic", "בדיקות אבחון"),
	f("diagnostic_tests", "בדיקות אבחנתיות"), f("medication", "תרופות קבועות"), f("disabled", "נכות"),
	f("incapacity", "אי-כושר"), f("defects", "מומים"), f("illness", "מחלות"), f("waiting", "בהמתנה"),
	f("pregnant", "הריון"), f("women", "בריאות האישה"), f("gyn_disorders", "הפרעות גניקולוגיות"),
	f("breast", "שד"), f("caeserian", "ניתוח קיסרי"), f("featuses", "הריונות"), f("weight_change", "שינוי במשקל"),
	f("bones", "עצמות"),
}
var medFree = docSection{"פירוט רפואי", []docField{
	f("hospitalized_reason", "סיבת אשפוז"), f("malignant_diseases_treatment", "טיפול במחלה ממאירה"),
	f("medicines", "תרופות (פירוט)"), f("positive_findings", "ממצאים חיוביים"),
}}

var docTypes = []docType{
	{"medical_form", "שאלון רפואי", "bi-clipboard2-pulse", "medical", []docSection{
		{"פרטי העובד", []docField{f("employee_name", "שם"), f("passport", "דרכון"), f("emp_no", "מס׳ עובד"), f("phone_no", "טלפון"), f("insurance_company_name", "חברת ביטוח"), f("employer_name", "מעסיק"), f("status", "סטטוס"), f("signed_at", "נחתם")}},
		medFree,
	}},
	{"isure", "אישור ביטוח רפואי", "bi-file-earmark-medical", "isure", []docSection{secEmployee, secEmployer, secPolicy}},
	{"kp_card", "כרטיס קופת חולים", "bi-credit-card", "kp", []docSection{
		{"פרטי הכרטיס", []docField{f("employee_name", "שם העובד"), f("passport", "דרכון"), f("kp_no", "מס׳ קופ״ח"), f("kp_name", "קופת חולים"), f("policy_no", "מס׳ פוליסה"), f("employer_name", "מעסיק"), f("start_date", "התחלה"), f("end_date", "סיום")}},
	}},
	{"injury_form", "דיווח פגיעה (בל/250)", "bi-bandaid", "injury", []docSection{
		secEmployee, secEmployer,
		{"פרטי הפגיעה", []docField{f("injury_date", "תאריך פגיעה"), f("injury_time", "שעה"), f("injury_location", "מקום"), f("injury_address", "כתובת"), f("injured_limb", "איבר שנפגע"), f("injury_description", "תיאור"), f("kp", "קופ״ח"), f("role", "תפקיד"), f("signed_by", "נחתם ע״י"), f("signed_at", "תאריך חתימה")}},
		{"הצהרה", []docField{f("disclaimer", "הצהרה")}},
	}},
	{"aggrement", "הסכם העסקה", "bi-file-earmark-text", "generic", []docSection{
		{"פרטי ההסכם", []docField{f("template_name", "תבנית"), f("passport", "דרכון"), f("sent_at", "נשלח"), f("signed_at", "נחתם")}},
		secEmployee, secEmployer,
	}},
	{"document", "מסמך", "bi-folder2-open", "generic", []docSection{
		{"פרטי המסמך", []docField{f("name", "שם"), f("kind", "סוג"), f("category", "קטגוריה"), f("created_at", "נוצר")}},
		secEmployee,
	}},
	{"employee_document", "מסמך עובד", "bi-file-person", "generic", []docSection{
		{"פרטי המסמך", []docField{f("name", "שם"), f("status", "סטטוס"), f("phone_no", "טלפון"), f("sent_at", "נשלח"), f("signed_at", "נחתם")}},
		{"תוכן", []docField{f("body", "תוכן")}},
		secEmployee,
	}},
	{"md_call", "זימון בדיקה רפואית", "bi-telephone", "generic", []docSection{
		{"פרטי הזימון", []docField{f("desc", "תיאור"), f("address", "כתובת"), f("phone_1", "טלפון 1"), f("phone_2", "טלפון 2"), f("sent_at", "נשלח")}},
		secEmployee,
	}},
}

func docTypeByKey(k string) *docType {
	for i := range docTypes {
		if docTypes[i].Key == k {
			return &docTypes[i]
		}
	}
	return nil
}

// ---- rendering ----

var docFuncs = template.FuncMap{
	"v": func(d map[string]string, k string) string { return d[k] },
	"ynText": func(s string) string {
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "yes", "true", "1", "כן":
			return "כן"
		case "no", "false", "0", "לא":
			return "לא"
		}
		return s
	},
	"ynClass": func(s string) string {
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "yes", "true", "1", "כן":
			return "v-yes"
		case "no", "false", "0", "לא":
			return "v-no"
		}
		return ""
	},
}

const docTmplSrc = `<!DOCTYPE html>
<html dir="rtl" lang="he"><head><meta charset="utf-8">
<style>
@page{size:A4;margin:14mm;}
*{box-sizing:border-box;} body{font-family:'Assistant','Segoe UI',Arial,sans-serif;color:#1e293b;margin:0;}
.doc{max-width:760px;margin:0 auto;}
.hd{display:flex;align-items:center;justify-content:space-between;border-bottom:3px solid #018ccf;padding-bottom:10px;margin-bottom:14px;}
.hd h1{margin:0;font-size:1.6rem;color:#0e2a63;}
.hd .logo{max-height:60px;max-width:150px;}
.hd .meta{color:#64748b;font-size:.85rem;text-align:left;}
h2{font-size:1.02rem;color:#0e2a63;margin:16px 0 6px;border-inline-start:4px solid #018ccf;padding-inline-start:8px;}
table{width:100%;border-collapse:collapse;font-size:.88rem;}
td{padding:5px 9px;border-bottom:1px solid #eef2f7;vertical-align:top;}
td.k{color:#64748b;width:38%;font-weight:600;}
.yn{display:grid;grid-template-columns:1fr 1fr;gap:3px 18px;font-size:.85rem;}
.yn .row{display:flex;justify-content:space-between;border-bottom:1px solid #f1f5f9;padding:3px 2px;}
.yn .row .v{font-weight:700;}
.v-yes{color:#16a34a;} .v-no{color:#dc2626;}
.sign{margin-top:22px;display:flex;align-items:flex-end;gap:14px;}
.sign .box{border:1px dashed #cbd5e1;border-radius:8px;padding:6px;min-width:180px;min-height:70px;}
.sign img{max-height:70px;max-width:220px;}
.foot{margin-top:26px;color:#94a3b8;font-size:.72rem;text-align:center;border-top:1px solid #eef2f7;padding-top:8px;}
.cert{background:#f8fbfe;border:1px solid #d9ecf8;border-radius:10px;padding:14px 16px;margin:10px 0;font-size:.95rem;line-height:1.7;}
</style></head><body>
<div class="doc">
  <div class="hd">
    <h1>{{ .Type.Name }}</h1>
    <div style="display:flex;align-items:center;gap:12px;">
      <div class="meta">{{ v .D "employer_name" }}{{ with v .D "created_at" }}<br>{{ . }}{{ end }}</div>
      {{ with v .D "brand_logo" }}<img class="logo" src="{{ . }}">{{ end }}
      {{ with v .D "employer_logo" }}<img class="logo" src="{{ . }}">{{ end }}
    </div>
  </div>

  {{ if eq .Type.Body "isure" }}
  <div class="cert">הרינו לאשר בזאת כי העובד/ת <b>{{ v .D "employee_name" }}</b> (דרכון {{ v .D "passport" }}) מבוטח/ת בביטוח רפואי לעובדים זרים דרך <b>{{ v .D "employer_name" }}</b>, פוליסה מס׳ <b>{{ v .D "policy_no" }}</b> בחברת <b>{{ v .D "insurance_company_name" }}</b>, בתוקף מתאריך {{ v .D "start_date" }} ועד {{ v .D "end_date" }}.</div>
  {{ end }}

  {{ if eq .Type.Body "medical" }}
  <h2>תשובות השאלון הרפואי</h2>
  <div class="yn">
    {{ range .Med }}{{ $val := v $.D .Key }}<div class="row"><span>{{ .Label }}</span><span class="v {{ ynClass $val }}">{{ ynText $val }}</span></div>{{ end }}
  </div>
  {{ end }}

  {{ range .Type.Sections }}
  <h2>{{ .Title }}</h2>
  <table>
    {{ range .Fields }}{{ $val := v $.D .Key }}{{ if $val }}<tr><td class="k">{{ .Label }}</td><td>{{ $val }}</td></tr>{{ end }}{{ end }}
  </table>
  {{ end }}

  {{ with v .D "signiture" }}<div class="sign"><div><div style="color:#64748b;font-size:.8rem;">חתימה</div><div class="box"><img src="{{ . }}"></div></div></div>{{ end }}
  <div class="foot">הופק ע״י doc-manager · {{ v .D "_generated" }}</div>
</div></body></html>`

var docTmpl = template.Must(template.New("doc").Funcs(docFuncs).Parse(docTmplSrc))

func docCell(v interface{}) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case bool:
		if x {
			return "כן"
		}
		return "לא"
	case float64:
		if x == float64(int64(x)) {
			return fmt.Sprintf("%d", int64(x))
		}
		return fmt.Sprintf("%g", x)
	default:
		return fmt.Sprintf("%v", x)
	}
}

func stringifyData(in map[string]interface{}) map[string]string {
	d := map[string]string{"_generated": now()}
	for k, val := range in {
		d[k] = docCell(val)
	}
	return d
}

func renderDocHTML(dt *docType, data map[string]interface{}) (string, error) {
	d := stringifyData(data)
	var buf bytes.Buffer
	err := docTmpl.Execute(&buf, map[string]interface{}{"Type": dt, "D": d, "Med": medFields})
	return buf.String(), err
}

// docTypeView serializes a type's spec, adding the yes/no field list for the
// medical questionnaire so clients/UI know every param the document needs.
func docTypeView(dt *docType) map[string]interface{} {
	m := map[string]interface{}{"key": dt.Key, "name": dt.Name, "icon": dt.Icon, "body": dt.Body, "sections": dt.Sections}
	if dt.Key == "medical_form" {
		m["yesno"] = medFields
	}
	return m
}

// GET /api/v2/documents — list all document types + their field spec
func apiDocsList(c *gin.Context) {
	out := make([]map[string]interface{}, 0, len(docTypes))
	for i := range docTypes {
		out = append(out, docTypeView(&docTypes[i]))
	}
	c.JSON(http.StatusOK, gin.H{"documents": out})
}

// GET /api/v2/documents/:type — one type's spec
func apiDocSpec(c *gin.Context) {
	dt := docTypeByKey(c.Param("type"))
	if dt == nil {
		c.JSON(404, gin.H{"error": "unknown document type"})
		return
	}
	c.JSON(http.StatusOK, docTypeView(dt))
}

// POST /api/v2/documents/:type/preview — body=field map -> rendered HTML
func apiDocPreview(c *gin.Context) {
	dt := docTypeByKey(c.Param("type"))
	if dt == nil {
		c.String(404, "unknown document type")
		return
	}
	var data map[string]interface{}
	_ = c.ShouldBindJSON(&data)
	html, err := renderDocHTML(dt, data)
	if err != nil {
		c.String(500, err.Error())
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

// POST /api/v2/documents/:type/pdf[?inline=1] — body=field map -> PDF (download/inline)
func apiDocPDF(c *gin.Context) {
	dt := docTypeByKey(c.Param("type"))
	if dt == nil {
		c.JSON(404, gin.H{"error": "unknown document type"})
		return
	}
	var data map[string]interface{}
	_ = c.ShouldBindJSON(&data)
	html, err := renderDocHTML(dt, data)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	htmlFile, err := os.CreateTemp("", "doc-*.html")
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer os.Remove(htmlFile.Name())
	htmlFile.WriteString(html)
	htmlFile.Close()
	pdfPath := htmlFile.Name() + ".pdf"
	defer os.Remove(pdfPath)
	if err := htmlURLToPDF("file://"+htmlFile.Name(), pdfPath); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	pdf, err := os.ReadFile(pdfPath)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	disp := "attachment"
	if c.Query("inline") == "1" {
		disp = "inline"
	}
	c.Header("Content-Disposition", fmt.Sprintf(`%s; filename="%s.pdf"`, disp, dt.Key))
	c.Data(http.StatusOK, "application/pdf", pdf)
}
