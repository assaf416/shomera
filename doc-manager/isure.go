package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// insurer -> logo asset served from /isurebg
var insurerLogo = map[string]string{
	"menora":    "/isurebg/menora-logo.png",
	"ayalon":    "/isurebg/ayalon-logo.png",
	"harel":     "/isurebg/harel-logo.png",
	"hachshara": "/isurebg/hachshara.png",
}
var insurerHeb = map[string]string{
	"menora": "מנורה", "ayalon": "איילון", "harel": "הראל", "hachshara": "הכשרה",
}

func insurerList() []gin.H {
	out := []gin.H{}
	for _, k := range []string{"menora", "ayalon", "harel", "hachshara"} {
		out = append(out, gin.H{"key": k, "name": insurerHeb[k]})
	}
	return out
}

// GET /isure-certs — list + generate
func isurePage(c *gin.Context) {
	d := base("isure", "אישורי ביטוח")
	d["certs"] = query(`SELECT token,insurer,employee_name,passport,policy_no,start_date,end_date,created_at FROM isure_certificates ORDER BY id DESC LIMIT 100`)
	d["insurers"] = insurerList()
	d["base"] = cfg.Server.PublicBaseURL
	c.HTML(http.StatusOK, "layout.html", d)
}

// GET /isure/:token — employee-facing certificate (web + mobile, show on demand)
func isureViewPage(c *gin.Context) {
	rows := query(`SELECT * FROM isure_certificates WHERE token=?`, c.Param("token"))
	if len(rows) == 0 {
		c.String(404, "האישור לא נמצא")
		return
	}
	ic := rows[0]
	ins := str(ic["insurer"])
	c.HTML(http.StatusOK, "isure-view.html", gin.H{
		"title":       "אישור ביטוח",
		"insurerName": insurerHeb[ins],
		"logo":        insurerLogo[ins],
		"cert":        ic,
	})
}

// POST /api/v1/isure — generate a certificate (called from Perla or UI)
func apiCreateIsure(c *gin.Context) {
	var in struct {
		Insurer      string `json:"insurer"`
		EmployeeID   int    `json:"employee_id"`
		EmployerID   int    `json:"employer_id"`
		EmployeeName string `json:"employee_name"`
		Passport     string `json:"passport"`
		KpNo         string `json:"kp_no"`
		PolicyNo     string `json:"policy_no"`
		StartDate    string `json:"start_date"`
		EndDate      string `json:"end_date"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if insurerHeb[in.Insurer] == "" {
		c.JSON(400, gin.H{"error": "unknown insurer: " + in.Insurer})
		return
	}
	token := newToken()
	_, err := db.Exec(`INSERT INTO isure_certificates(token,insurer,employee_id,employer_id,employee_name,passport,kp_no,policy_no,start_date,end_date,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		token, in.Insurer, in.EmployeeID, in.EmployerID, in.EmployeeName, in.Passport, in.KpNo, in.PolicyNo, in.StartDate, in.EndDate, now())
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"token": token, "isure_url": cfg.Server.PublicBaseURL + "/isure/" + token})
}

// GET /api/v1/isure/:token — fetch certificate data
func apiIsureByToken(c *gin.Context) {
	rows := query(`SELECT token,insurer,employee_name,passport,kp_no,policy_no,start_date,end_date,created_at FROM isure_certificates WHERE token=?`, c.Param("token"))
	if len(rows) == 0 {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}
	c.JSON(200, rows[0])
}
