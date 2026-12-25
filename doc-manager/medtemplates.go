package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

// ---------- conversions ----------

// pdfToStitchedPNG renders a PDF to per-page PNGs and stitches them vertically into one PNG.
func pdfToStitchedPNG(pdfPath, outPNG string) error {
	tmp, err := os.MkdirTemp("", "pdf2png")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	prefix := filepath.Join(tmp, "p")
	if out, err := exec.Command("pdftoppm", "-png", "-r", "150", pdfPath, prefix).CombinedOutput(); err != nil {
		return fmt.Errorf("pdftoppm: %v: %s", err, out)
	}
	pages, _ := filepath.Glob(prefix + "*.png")
	if len(pages) == 0 {
		return fmt.Errorf("no pages produced")
	}
	// ImageMagick -append = stack vertically into one image
	args := append(pages, "-append", outPNG)
	if out, err := exec.Command("convert", args...).CombinedOutput(); err != nil {
		return fmt.Errorf("convert -append: %v: %s", err, out)
	}
	return nil
}

// htmlURLToPDF uses headless Chrome to print a URL to PDF.
func htmlURLToPDF(url, outPDF string) error {
	chrome := "google-chrome"
	if _, err := exec.LookPath(chrome); err != nil {
		chrome = "google-chrome-stable"
	}
	cmd := exec.Command(chrome, "--headless=new", "--no-sandbox", "--disable-gpu",
		"--no-pdf-header-footer", "--print-to-pdf="+outPDF, url)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("chrome pdf: %v: %s", err, out)
	}
	return nil
}

// pngDims reads width/height from a PNG header.
func pngDims(path string) (int, int) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	h := make([]byte, 24)
	if _, err := f.Read(h); err != nil {
		return 0, 0
	}
	w := int(h[16])<<24 | int(h[17])<<16 | int(h[18])<<8 | int(h[19])
	ht := int(h[20])<<24 | int(h[21])<<16 | int(h[22])<<8 | int(h[23])
	return w, ht
}

// ---------- template persistence ----------

func saveFormTemplates() error {
	b, _ := json.MarshalIndent(formTemplates, "", " ")
	return os.WriteFile("data/form-templates.json", b, 0644)
}

// ---------- pages ----------

func medTemplatesPage(c *gin.Context) {
	d := base("medtemplates", "תבניות שאלון רפואי")
	list := []gin.H{}
	for k, raw := range formTemplates {
		var t struct {
			Title, Insurer, Lang, Bg string
		}
		_ = json.Unmarshal(raw, &t)
		list = append(list, gin.H{"key": k, "title": t.Title, "insurer": t.Insurer, "lang": t.Lang})
	}
	d["templates"] = list
	d["companies"] = query(`SELECT id,name FROM insurance_companies ORDER BY id`)
	c.HTML(http.StatusOK, "layout.html", d)
}

// POST /api/v1/medical-forms/templates/upload (multipart: pdf, company_id, lang, title)
func apiUploadMedTemplate(c *gin.Context) {
	file, err := c.FormFile("pdf")
	if err != nil {
		c.JSON(400, gin.H{"error": "pdf file required"})
		return
	}
	companyID := strings.TrimSpace(c.PostForm("company_id"))
	lang := c.DefaultPostForm("lang", "he")
	title := c.PostForm("title")
	if companyID == "" {
		c.JSON(400, gin.H{"error": "לא נבחרה חברת ביטוח"})
		return
	}
	// look up by id, with a defensive fallback to matching by name
	comp := query(`SELECT id,name FROM insurance_companies WHERE id=? OR name=?`, companyID, companyID)
	if len(comp) == 0 {
		c.JSON(400, gin.H{"error": "unknown company: '" + companyID + "'"})
		return
	}
	companyID = fmt.Sprintf("%v", comp[0]["id"]) // normalise to the real id for the questions query
	// save upload to temp
	tmpPDF := filepath.Join(os.TempDir(), newToken()+".pdf")
	if err := c.SaveUploadedFile(file, tmpPDF); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer os.Remove(tmpPDF)

	key := "custom-" + newToken()[:8]
	os.MkdirAll("../resources/medical-forms-backgrounds/custom", 0755)
	pngRel := "custom/" + key + ".png"
	pngPath := "../resources/medical-forms-backgrounds/" + pngRel
	if err := pdfToStitchedPNG(tmpPDF, pngPath); err != nil {
		c.JSON(500, gin.H{"error": "conversion failed: " + err.Error()})
		return
	}
	w, h := pngDims(pngPath)
	if title == "" {
		title = str(comp[0]["name"]) + " — " + lang
	}
	// prefill fields from the company's questions (in the chosen language) + standard text + signature
	fields := prefillFields(companyID, lang, h)
	tmpl := map[string]interface{}{
		"id": key, "insurer": comp[0]["name"], "lang": lang, "title": title,
		"bg": "/bg/" + pngRel, "w": w, "h": h, "coordW": w, "fields": fields,
	}
	raw, _ := json.Marshal(tmpl)
	formTemplates[key] = raw
	if err := saveFormTemplates(); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"key": key, "editor_url": "/medical-forms/editor?template=" + key, "pages_px": h})
}

// langColumn maps a language code to its question-text column.
func langColumn(lang string) string {
	m := map[string]string{"he": "hebrew", "en": "english", "ru": "russian", "ro": "romanian",
		"th": "thai", "hi": "hindu", "ti": "tigray", "si": "sinhala", "zh": "chinese"}
	if c, ok := m[lang]; ok {
		return c
	}
	return "hebrew"
}

// prefillFields builds default draggable fields: text header + yes/no per question + signature.
// Question labels use the chosen language's text (falling back to Hebrew).
func prefillFields(companyID, lang string, imgH int) []map[string]interface{} {
	col := langColumn(lang)
	f := []map[string]interface{}{}
	// standard header text fields
	hdr := []struct{ key, label string }{
		{"employee_name", "שם העובד"}, {"passport", "דרכון"}, {"height", "גובה"}, {"weight", "משקל"},
	}
	y := 5.0
	for _, hh := range hdr {
		f = append(f, map[string]interface{}{"key": hh.key, "label": hh.label, "type": "text",
			"x": 60.0, "y": y, "align": "left", "fontPx": 16})
		y += 3
	}
	// yes/no per question (+ text questions as text fields)
	y = 20
	for _, q := range query(`SELECT key,qtype,`+col+` AS qtext, hebrew FROM questions WHERE insurance_company_id=? ORDER BY ordinal`, companyID) {
		key := str(q["key"])
		if key == "" {
			continue
		}
		label := str(q["qtext"])
		if label == "" {
			label = str(q["hebrew"])
		}
		if str(q["qtype"]) == "text" {
			f = append(f, map[string]interface{}{"key": key, "label": label, "type": "text",
				"x": 55.0, "y": y, "align": "left", "fontPx": 14})
		} else {
			f = append(f, map[string]interface{}{"key": key, "label": label, "type": "yesno",
				"y": y, "xYes": 82.0, "xNo": 88.0, "yesMark": "✓", "noMark": "✗", "fontPx": 16, "align": "center"})
		}
		y += 2.2
		if y > 95 {
			y = 95
		}
	}
	// signature
	f = append(f, map[string]interface{}{"key": "signature", "type": "signature", "x": 15.0, "y": 92.0, "hpx": 60})
	return f
}

func apiSaveMedTemplate(c *gin.Context) {
	key := c.Param("key")
	if _, ok := formTemplates[key]; !ok {
		c.JSON(404, gin.H{"error": "unknown template"})
		return
	}
	raw, err := c.GetRawData()
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	var check map[string]interface{}
	if err := json.Unmarshal(raw, &check); err != nil {
		c.JSON(400, gin.H{"error": "invalid json"})
		return
	}
	formTemplates[key] = json.RawMessage(raw)
	if err := saveFormTemplates(); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"saved": true, "template": key})
}

// GET /medical-forms/editor?template=KEY
func medEditorPage(c *gin.Context) {
	key := c.Query("template")
	tmpl, ok := formTemplates[key]
	if !ok {
		c.String(404, "תבנית לא נמצאה")
		return
	}
	c.HTML(http.StatusOK, "med-editor.html", gin.H{
		"title": "עורך תבנית — " + key, "tmplKey": key, "tmplJSON": tmpl,
		"base": cfg.Server.PublicBaseURL,
	})
}

// demoAnswers builds sample answers (+ a demo signature) for preview.
func demoAnswers(key string) (gin.H, string) {
	var t struct {
		Fields []struct {
			Key, Type string
		} `json:"fields"`
	}
	_ = json.Unmarshal(formTemplates[key], &t)
	ans := gin.H{"employee_name": "IVAN DEMO", "passport": "AB1234567", "height": "178", "weight": "74",
		"sign_date": "04/12/2026", "first_name": "IVAN", "last_name": "DEMO"}
	i := 0
	for _, f := range t.Fields {
		if f.Type == "yesno" {
			if i%3 == 0 {
				ans[f.Key] = "yes"
			} else {
				ans[f.Key] = "no"
			}
			i++
		} else if f.Type == "textarea" {
			ans[f.Key] = "טקסט לדוגמה — ממצאים"
		}
	}
	sig := "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAHgAAAAoCAYAAAAyW9N8AAAAWklEQVR4nO3PMQ0AIAwEwJcKJ2jBCiZwgQ0GSFhYSJqF5G7+bqkqgLsBwMzMzMzMzMz8h7sBwMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzMzM7PgPcDwBAbQEdXwAAAAAElFTkSuQmCC"
	return ans, sig
}

// GET /medical-forms/preview/:key — preview with demo data + signature (reuses overlay)
func medPreviewPage(c *gin.Context) {
	key := c.Param("key")
	if _, ok := formTemplates[key]; !ok {
		c.String(404, "לא נמצא")
		return
	}
	ans, sig := demoAnswers(key)
	c.HTML(http.StatusOK, "med-signed.html", gin.H{
		"title": "תצוגה מקדימה", "tmplJSON": formTemplates[key],
		"answers": ans, "signature": sig, "token": "DEMO",
	})
}

// GET /api/v1/medical-forms/:key/preview.pdf — chrome print of the preview page
func apiMedPreviewPDF(c *gin.Context) {
	key := c.Param("key")
	if _, ok := formTemplates[key]; !ok {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}
	url := "http://localhost:" + cfg.Server.Port + "/medical-forms/preview/" + key
	out := filepath.Join(os.TempDir(), key+".pdf")
	if err := htmlURLToPDF(url, out); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer os.Remove(out)
	c.Header("Content-Disposition", "attachment; filename=\""+key+".pdf\"")
	c.File(out)
}

// GET /medical-forms/fill-demo/:key — the employee fill screen for this template (demo submission)
func medFillDemoPage(c *gin.Context) {
	key := c.Param("key")
	if _, ok := formTemplates[key]; !ok {
		c.String(404, "לא נמצא")
		return
	}
	token := newToken()
	db.Exec(`INSERT INTO medical_forms(token,template_key,language,status,employee_name,created_at,updated_at)
		VALUES(?,?, 'he', 'pending', 'דמה עובד', ?, ?)`, token, key, now(), now())
	c.Redirect(http.StatusFound, "/m/"+token)
}

var _ = strings.TrimSpace
