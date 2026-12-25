package main

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// questionLangs — every language column on the questions table, with a display label.
var questionLangs = []gin.H{
	{"col": "hebrew", "label": "עברית"},
	{"col": "english", "label": "English"},
	{"col": "russian", "label": "Русский"},
	{"col": "chinese", "label": "中文"},
	{"col": "romanian", "label": "Română"},
	{"col": "thai", "label": "ไทย"},
	{"col": "hindu", "label": "हिन्दी"},
	{"col": "tigray", "label": "ትግርኛ"},
	{"col": "sinhala", "label": "සිංහල"},
}

var questionLangCols = []string{"hebrew", "english", "russian", "chinese", "romanian", "thai", "hindu", "tigray", "sinhala"}

func questionsPage(c *gin.Context) {
	d := base("questions", "שאלונים לפי חברת ביטוח")
	cols := "id,insurance_company_id,key,qtype,ordinal," + strings.Join(questionLangCols, ",")
	companies := query(`SELECT id,name,logo_url FROM insurance_companies ORDER BY id`)
	for _, co := range companies {
		co["questions"] = query(`SELECT `+cols+` FROM questions WHERE insurance_company_id=? ORDER BY ordinal, id`, co["id"])
	}
	d["companies"] = companies
	d["langdefs"] = questionLangs
	// flat list for the edit-modal JS lookup
	d["allQuestions"] = query(`SELECT ` + cols + ` FROM questions`)
	c.HTML(http.StatusOK, "layout.html", d)
}

type questionInput struct {
	CompanyID int               `json:"insurance_company_id"`
	Key       string            `json:"key"`
	Qtype     string            `json:"qtype"`
	Ordinal   int               `json:"ordinal"`
	Langs     map[string]string `json:"langs"`
}

func (in questionInput) langArgs() []interface{} {
	out := make([]interface{}, len(questionLangCols))
	for i, c := range questionLangCols {
		out[i] = in.Langs[c]
	}
	return out
}

func apiCreateQuestion(c *gin.Context) {
	var in questionInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if in.CompanyID == 0 {
		c.JSON(400, gin.H{"error": "חובה לבחור חברת ביטוח"})
		return
	}
	if strings.TrimSpace(in.Key) == "" {
		c.JSON(400, gin.H{"error": "מפתח (key) חובה"})
		return
	}
	if in.Qtype == "" {
		in.Qtype = "yesno"
	}
	cols := "insurance_company_id,key,qtype,ordinal," + strings.Join(questionLangCols, ",")
	ph := strings.Repeat(",?", len(questionLangCols))
	args := append([]interface{}{in.CompanyID, in.Key, in.Qtype, in.Ordinal}, in.langArgs()...)
	res, err := db.Exec(`INSERT INTO questions(`+cols+`) VALUES(?,?,?,?`+ph+`)`, args...)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	c.JSON(200, gin.H{"ok": true, "id": id})
}

func apiUpdateQuestion(c *gin.Context) {
	var in questionInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if strings.TrimSpace(in.Key) == "" {
		c.JSON(400, gin.H{"error": "מפתח (key) חובה"})
		return
	}
	set := "key=?,qtype=?,ordinal=?"
	for _, col := range questionLangCols {
		set += "," + col + "=?"
	}
	args := append([]interface{}{in.Key, in.Qtype, in.Ordinal}, in.langArgs()...)
	args = append(args, c.Param("id"))
	if _, err := db.Exec(`UPDATE questions SET `+set+` WHERE id=?`, args...); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"ok": true})
}

func apiDeleteQuestion(c *gin.Context) {
	if _, err := strconv.Atoi(c.Param("id")); err != nil {
		c.JSON(400, gin.H{"error": "bad id"})
		return
	}
	if _, err := db.Exec(`DELETE FROM questions WHERE id=?`, c.Param("id")); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"ok": true})
}
