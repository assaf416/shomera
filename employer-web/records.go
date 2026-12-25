package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Generic employer-scoped CRUD records: medical forms, injury forms, documents.
// In-memory (like myEmps/myPols), seeded with demo rows. One template + one set
// of handlers drive all three via a field-definition config.

type recField struct {
	Key     string
	Label   string
	Type    string // text | date | select
	Options []string
}

type recConf struct {
	Title  string
	Icon   string
	Fields []recField
}

var recConfig = map[string]recConf{
	"medforms": {"שאלונים רפואיים", "bi-clipboard2-pulse", []recField{
		{"employee_name", "שם העובד", "text", nil},
		{"passport", "דרכון", "text", nil},
		{"insurance_company", "חברת ביטוח", "select", []string{"מנורה", "איילון", "הראל", "הכשרה"}},
		{"status", "סטטוס", "select", []string{"לא מולא", "מולא"}},
		{"sent_at", "נשלח", "date", nil},
	}},
	"injuries": {"דיווחי פגיעה", "bi-bandaid", []recField{
		{"employee_name", "שם העובד", "text", nil},
		{"passport", "דרכון", "text", nil},
		{"injury_date", "תאריך הפגיעה", "date", nil},
		{"injured_limb", "איבר שנפגע", "text", nil},
		{"injury_location", "מקום", "text", nil},
		{"status", "סטטוס", "select", []string{"דווח", "בטיפול", "טופל"}},
	}},
	"documents": {"מסמכים", "bi-folder2-open", []recField{
		{"employee_name", "שם העובד", "text", nil},
		{"passport", "דרכון", "text", nil},
		{"kind", "סוג", "select", []string{"דרכון", "ויזה", "אישור רפואי", "חוזה", "אחר"}},
		{"filename", "קובץ", "text", nil},
		{"created_at", "תאריך", "date", nil},
	}},
}

var recStore = map[string][]gin.H{}
var recSeq int

func seedRecords() {
	add := func(entity string, rows ...gin.H) {
		for _, r := range rows {
			recSeq++
			r["id"] = strconv.Itoa(recSeq)
			recStore[entity] = append(recStore[entity], r)
		}
	}
	add("medforms",
		gin.H{"employee_name": "IVAN PETROV", "passport": "AB1385251", "insurance_company": "מנורה", "status": "לא מולא", "sent_at": "10/12/2026"},
		gin.H{"employee_name": "ANNA KOVALENKO", "passport": "CD7781902", "insurance_company": "איילון", "status": "מולא", "sent_at": "02/11/2026"},
	)
	add("injuries",
		gin.H{"employee_name": "IVAN PETROV", "passport": "AB1385251", "injury_date": "03/11/2026", "injured_limb": "יד ימין", "injury_location": "אתר בנייה", "status": "דווח"},
	)
	add("documents",
		gin.H{"employee_name": "IVAN PETROV", "passport": "AB1385251", "kind": "דרכון", "filename": "passport.pdf", "created_at": "01/01/2026"},
		gin.H{"employee_name": "ANNA KOVALENKO", "passport": "CD7781902", "kind": "ויזה", "filename": "visa.pdf", "created_at": "15/02/2026"},
	)
}

func recordsPage(entity string) gin.HandlerFunc {
	return func(c *gin.Context) {
		cfg, ok := recConfig[entity]
		if !ok {
			c.String(404, "not found")
			return
		}
		d := base(c, entity, "")
		d["title"] = cfg.Title
		d["entity"] = entity
		d["recTitle"] = cfg.Title
		d["recIcon"] = cfg.Icon
		d["fields"] = cfg.Fields
		d["rows"] = recStore[entity]
		c.HTML(http.StatusOK, "layout.html", d)
	}
}

// POST /api/v1/records/:entity — create
func apiRecCreate(c *gin.Context) {
	entity := c.Param("entity")
	if _, ok := recConfig[entity]; !ok {
		c.JSON(404, gin.H{"error": "unknown entity"})
		return
	}
	var body gin.H
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	recSeq++
	body["id"] = strconv.Itoa(recSeq)
	recStore[entity] = append(recStore[entity], body)
	c.JSON(200, gin.H{"ok": true, "message": "נוסף"})
}

// POST /api/v1/records/:entity/:id — update
func apiRecUpdate(c *gin.Context) {
	entity, id := c.Param("entity"), c.Param("id")
	var body gin.H
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	for _, row := range recStore[entity] {
		if str2(row["id"]) == id {
			for k, v := range body {
				if k != "id" {
					row[k] = v
				}
			}
			c.JSON(200, gin.H{"ok": true, "message": "עודכן"})
			return
		}
	}
	c.JSON(404, gin.H{"error": "not found"})
}

// POST /api/v1/records/:entity/:id/delete — delete
func apiRecDelete(c *gin.Context) {
	entity, id := c.Param("entity"), c.Param("id")
	out := recStore[entity][:0]
	for _, row := range recStore[entity] {
		if str2(row["id"]) != id {
			out = append(out, row)
		}
	}
	recStore[entity] = out
	c.JSON(200, gin.H{"ok": true, "message": "נמחק"})
}
