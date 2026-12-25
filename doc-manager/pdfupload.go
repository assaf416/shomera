package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

// Generic "load a PDF → stitched PNG background → new template" flow, reusing the
// medical-form pipeline (pdfToStitchedPNG). A new template copies the fields of an
// existing one so the user just repositions them on the new background in the
// drag editor. Used for injury forms and KP cards (same html-over-png pattern).

// pdfToBackground saves the uploaded PDF, converts it to one stitched PNG under
// bgDir/custom, and returns (key, bgURL, width, height).
func pdfToBackground(c *gin.Context, bgDir, bgURLPrefix string) (key, bgURL string, w, h int, err error) {
	file, ferr := c.FormFile("pdf")
	if ferr != nil {
		return "", "", 0, 0, fmt.Errorf("pdf file required")
	}
	tmpPDF := filepath.Join(os.TempDir(), newToken()+".pdf")
	if err = c.SaveUploadedFile(file, tmpPDF); err != nil {
		return
	}
	defer os.Remove(tmpPDF)

	key = "custom-" + newToken()[:8]
	os.MkdirAll(bgDir+"/custom", 0755)
	pngRel := "custom/" + key + ".png"
	if err = pdfToStitchedPNG(tmpPDF, bgDir+"/"+pngRel); err != nil {
		return "", "", 0, 0, fmt.Errorf("conversion failed: %v", err)
	}
	w, h = pngDims(bgDir + "/" + pngRel)
	bgURL = bgURLPrefix + "/" + pngRel
	return
}

// cloneTemplateFields returns a copy of srcRaw's "fields" array (so a new template
// starts with the same fields to reposition).
func cloneTemplateFields(srcRaw json.RawMessage) []interface{} {
	var m map[string]interface{}
	_ = json.Unmarshal(srcRaw, &m)
	if f, ok := m["fields"].([]interface{}); ok {
		return f
	}
	return []interface{}{}
}

// POST /api/v1/injury-form-templates/upload — PDF → new injury template (T-250 fields copied)
func apiUploadInjuryTemplate(c *gin.Context) {
	key, bgURL, w, h, err := pdfToBackground(c, "../resources/injury-backgrounds", "/injurybg")
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	title := c.PostForm("title")
	if title == "" {
		title = "טופס פגיעה — " + key
	}
	src := injuryTemplates["t250-2026"] // copy the known T-250 field layout
	tmpl := map[string]interface{}{
		"name": title, "bg": bgURL, "w": w, "h": h, "coordW": w,
		"fields": cloneTemplateFields(src),
	}
	raw, _ := json.Marshal(tmpl)
	injuryTemplates[key] = raw
	if err := saveInjuryTemplates(); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"key": key, "editor_url": "/injury-forms/editor?template=" + key, "pages_px": h})
}

// POST /api/v1/kp-card-templates/upload — PDF/image → new KP card template (clalit fields copied)
func apiUploadKpTemplate(c *gin.Context) {
	key, bgURL, w, h, err := pdfToBackground(c, "../resources/kp-card-backgrounds", "/kpbg")
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	title := c.PostForm("title")
	if title == "" {
		title = "כרטיס — " + key
	}
	var src json.RawMessage
	for _, k := range []string{"clalit", "leumit", "meuhedet"} {
		if t, ok := kpTemplates[k]; ok {
			src = t
			break
		}
	}
	tmpl := map[string]interface{}{
		"name": title, "bg": bgURL, "w": w, "h": h, "coordW": w,
		"fields": cloneTemplateFields(src),
	}
	raw, _ := json.Marshal(tmpl)
	kpTemplates[key] = raw
	if err := saveKpTemplates(); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"key": key, "editor_url": "/kp-cards/editor?template=" + key, "pages_px": h})
}

func saveInjuryTemplates() error {
	b, _ := json.MarshalIndent(injuryTemplates, "", " ")
	return os.WriteFile("data/injury-templates.json", b, 0644)
}
func saveKpTemplates() error {
	b, _ := json.MarshalIndent(kpTemplates, "", " ")
	return os.WriteFile("data/kp-card-templates.json", b, 0644)
}
