package main

import (
	"encoding/json"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func kpCardTypeList() []gin.H {
	out := []gin.H{}
	for k, raw := range kpTemplates {
		var t struct{ Name string `json:"name"` }
		_ = json.Unmarshal(raw, &t)
		out = append(out, gin.H{"key": k, "name": t.Name})
	}
	return out
}

// GET /kp-cards/templates — card templates per health fund (editor / preview / PDF upload)
func kpTemplatesPage(c *gin.Context) {
	d := base("kptemplates", "תבניות כרטיס קופת חולים")
	d["cardTypes"] = kpCardTypeList()
	c.HTML(http.StatusOK, "layout.html", d)
}

// GET /kp-cards — list generated cards + a generate form
func kpCardsPage(c *gin.Context) {
	d := base("kpcards", "כרטיסים שנוצרו לפוליסות")
	d["cards"] = query(`SELECT token,card_type,name,uid,passport,created_at FROM kp_cards ORDER BY id DESC LIMIT 100`)
	d["cardTypes"] = kpCardTypeList()
	d["base"] = cfg.Server.PublicBaseURL
	c.HTML(http.StatusOK, "layout.html", d)
}

// GET /kp-cards/editor?template=clalit — visual drag editor for field positions
func kpEditorPage(c *gin.Context) {
	key := c.DefaultQuery("template", "clalit")
	tmpl, ok := kpTemplates[key]
	if !ok {
		c.String(404, "תבנית כרטיס לא נמצאה")
		return
	}
	c.HTML(http.StatusOK, "kp-editor.html", gin.H{
		"title": "עורך כרטיס — " + key, "tmplKey": key, "tmplJSON": tmpl, "types": kpCardTypeList(),
	})
}

// GET /kp-cards/preview/:key — editor preview with demo data (web + phone via ?phone=1)
func kpPreviewPage(c *gin.Context) {
	key := c.Param("key")
	tmpl, ok := kpTemplates[key]
	if !ok {
		c.String(404, "תבנית כרטיס לא נמצאה")
		return
	}
	c.HTML(http.StatusOK, "kp-preview.html", gin.H{
		"title":    "תצוגה מקדימה — " + key,
		"tmplKey":  key,
		"tmplJSON": tmpl,
		"phone":    c.Query("phone") != "",
		"answers":  gin.H{"name": "IVAN AFANASII", "uid": "9731770632", "passport": "AB1385251"},
	})
}

// GET /kp/:token — employee-facing card view (web + mobile, "show on demand")
func kpViewPage(c *gin.Context) {
	rows := query(`SELECT token,card_type,name,uid,passport FROM kp_cards WHERE token=?`, c.Param("token"))
	if len(rows) == 0 {
		c.String(404, "הכרטיס לא נמצא")
		return
	}
	card := rows[0]
	tmpl, ok := kpTemplates[str(card["card_type"])]
	if !ok {
		c.String(500, "תבנית כרטיס חסרה")
		return
	}
	c.HTML(http.StatusOK, "kp-view.html", gin.H{
		"title":   "כרטיס קופת חולים",
		"tmplJSON": tmpl,
		"answers": gin.H{"name": card["name"], "uid": card["uid"], "passport": card["passport"]},
	})
}

// POST /api/v1/kp-cards — generate a card (called from Perla or the UI)
func apiCreateKpCard(c *gin.Context) {
	var in struct {
		CardType   string `json:"card_type"`
		EmployeeID int    `json:"employee_id"`
		EmployerID int    `json:"employer_id"`
		Name       string `json:"name"`
		UID        string `json:"uid"`
		Passport   string `json:"passport"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if _, ok := kpTemplates[in.CardType]; !ok {
		c.JSON(400, gin.H{"error": "unknown card_type: " + in.CardType})
		return
	}
	token := newToken()
	_, err := db.Exec(`INSERT INTO kp_cards(token,card_type,employee_id,employer_id,name,uid,passport,created_at)
		VALUES(?,?,?,?,?,?,?,?)`, token, in.CardType, in.EmployeeID, in.EmployerID, in.Name, in.UID, in.Passport, now())
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"token": token, "card_url": cfg.Server.PublicBaseURL + "/kp/" + token})
}

// GET /api/v1/kp-cards/:token — fetch a card's data
func apiKpCardByToken(c *gin.Context) {
	rows := query(`SELECT token,card_type,name,uid,passport,created_at FROM kp_cards WHERE token=?`, c.Param("token"))
	if len(rows) == 0 {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}
	c.JSON(200, rows[0])
}

// POST /api/v1/kp-card-templates/:key — editor saves new field coordinates
func apiSaveKpTemplate(c *gin.Context) {
	key := c.Param("key")
	if _, ok := kpTemplates[key]; !ok {
		c.JSON(404, gin.H{"error": "unknown template"})
		return
	}
	raw, err := c.GetRawData()
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	// validate it is JSON
	var check map[string]interface{}
	if err := json.Unmarshal(raw, &check); err != nil {
		c.JSON(400, gin.H{"error": "invalid json"})
		return
	}
	kpTemplates[key] = json.RawMessage(raw)
	// persist the whole map back to disk
	b, _ := json.MarshalIndent(kpTemplates, "", " ")
	if err := os.WriteFile("data/kp-card-templates.json", b, 0644); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"saved": true, "template": key})
}
