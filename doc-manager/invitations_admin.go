package main

import (
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// GET /invitations — admin UI to track invitation requests (who/what/when sent)
// and when the employee clicked. Server-side filter + pagination.
func invitationsPage(c *gin.Context) {
	kind := c.Query("kind")
	status := c.Query("status")
	q := c.Query("q")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	const pageSize = 20
	rows, total := invitationQuery(kind, status, q, page, pageSize)
	pages := (total + pageSize - 1) / pageSize
	if pages < 1 {
		pages = 1
	}
	from := (page-1)*pageSize + 1
	to := page * pageSize
	if to > total {
		to = total
	}
	if total == 0 {
		from = 0
	}

	badge := func(s string) string {
		col := map[string]string{"pending": "#64748b", "sent": "#018ccf", "clicked": "#16a34a", "completed": "#0e7a3a", "failed": "#dc2626"}[s]
		if col == "" {
			col = "#64748b"
		}
		lbl := map[string]string{"pending": "ממתין", "sent": "נשלח", "clicked": "נלחץ", "completed": "הושלם", "failed": "נכשל"}[s]
		if lbl == "" {
			lbl = s
		}
		return fmt.Sprintf(`<span class="bdg" style="background:%s">%s</span>`, col, lbl)
	}

	var tb strings.Builder
	for _, r := range rows {
		cell := func(k string) string { return html.EscapeString(docCell(r[k])) }
		klabel := invKindLabel[docCell(r["kind"])]
		if klabel == "" {
			klabel = cell("kind")
		}
		link := cfg.Server.PublicBaseURL + "/i/" + docCell(r["token"])
		tb.WriteString("<tr>")
		tb.WriteString("<td>" + strconv.Itoa(int(docFloat(r["id"]))) + "</td>")
		tb.WriteString("<td><b>" + html.EscapeString(klabel) + "</b></td>")
		tb.WriteString("<td>" + cell("employee_name") + "</td>")
		tb.WriteString("<td dir=ltr>" + cell("phone") + "</td>")
		tb.WriteString("<td>" + badge(docCell(r["status"])) + "</td>")
		tb.WriteString("<td>" + cell("caller") + "</td>")
		tb.WriteString("<td dir=ltr style='font-size:.8rem'>" + cell("sent_at") + "</td>")
		tb.WriteString("<td dir=ltr style='font-size:.8rem;color:#16a34a;font-weight:700'>" + cell("clicked_at") + "</td>")
		tb.WriteString("<td dir=ltr style='font-size:.8rem'>" + cell("completed_at") + "</td>")
		tb.WriteString("<td><a href='" + html.EscapeString(link) + "' target='_blank' style='font-size:.75rem;direction:ltr'>" + html.EscapeString(docCell(r["token"])) + "</a></td>")
		tb.WriteString("</tr>")
	}
	if len(rows) == 0 {
		tb.WriteString("<tr><td colspan=10 style='text-align:center;color:#94a3b8;padding:24px'>אין הזמנות</td></tr>")
	}

	// funnel counts (overall)
	cnt := func(s string) int {
		var n int
		if s == "" {
			db.QueryRow("SELECT COUNT(*) FROM invitations").Scan(&n)
		} else {
			db.QueryRow("SELECT COUNT(*) FROM invitations WHERE status=?", s).Scan(&n)
		}
		return n
	}

	// kind filter options
	var kindOpts strings.Builder
	kindOpts.WriteString(`<option value="">כל הסוגים</option>`)
	for k, l := range invKindLabel {
		sel := ""
		if k == kind {
			sel = " selected"
		}
		kindOpts.WriteString(fmt.Sprintf(`<option value="%s"%s>%s</option>`, k, sel, l))
	}
	statusOpt := func(v, l string) string {
		sel := ""
		if v == status {
			sel = " selected"
		}
		return fmt.Sprintf(`<option value="%s"%s>%s</option>`, v, sel, l)
	}
	qp := invQS(kind, status, q)

	htmlOut := fmt.Sprintf(`<!DOCTYPE html><html dir="rtl" lang="he"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>הזמנות — doc-manager</title>
<style>
 :root{--blue:#018ccf;--navy:#0e2a63;--line:#e2e8f0;--muted:#64748b;}
 *{box-sizing:border-box;}body{margin:0;font-family:'Assistant','Segoe UI',Arial,sans-serif;background:#f4f6fb;color:#1e293b;}
 .top{background:linear-gradient(135deg,var(--navy),#0a1f4d);color:#fff;padding:14px 20px;display:flex;align-items:center;gap:10px;}
 .top h1{margin:0;font-size:1.2rem;} .top .sub{opacity:.8;font-size:.82rem;}
 .wrap{max-width:1200px;margin:0 auto;padding:16px;}
 .cards{display:flex;gap:10px;flex-wrap:wrap;margin-bottom:14px;}
 .kpi{background:#fff;border:1px solid var(--line);border-radius:12px;padding:12px 18px;min-width:120px;}
 .kpi .n{font-size:1.6rem;font-weight:800;color:var(--navy);} .kpi .l{color:var(--muted);font-size:.82rem;}
 form.flt{display:flex;gap:8px;flex-wrap:wrap;margin-bottom:12px;}
 form.flt select,form.flt input{border:1px solid var(--line);border-radius:8px;padding:.45rem .7rem;font-family:inherit;font-size:.86rem;}
 form.flt button{background:var(--blue);color:#fff;border:0;border-radius:8px;padding:.45rem 1rem;font-weight:800;cursor:pointer;}
 .tablewrap{background:#fff;border:1px solid var(--line);border-radius:12px;overflow-x:auto;}
 table{width:100%%;border-collapse:collapse;font-size:.86rem;min-width:900px;}
 th{background:#f1f5fb;color:var(--navy);text-align:right;padding:9px 11px;font-weight:800;white-space:nowrap;}
 td{padding:8px 11px;border-top:1px solid var(--line);vertical-align:top;}
 .bdg{display:inline-block;color:#fff;border-radius:6px;padding:1px 9px;font-size:.74rem;font-weight:800;}
 .pager{display:flex;align-items:center;justify-content:space-between;margin-top:12px;gap:8px;flex-wrap:wrap;}
 .pager a,.pager span{border:1px solid var(--line);background:#fff;border-radius:8px;padding:.35rem .7rem;font-weight:700;font-size:.82rem;text-decoration:none;color:#1e293b;}
 .pager a.dis{opacity:.4;pointer-events:none;} .pager .cur{background:var(--navy);color:#fff;}
 .info{color:var(--muted);font-size:.82rem;}
</style></head><body>
<div class="top"><span style="font-size:1.4rem;">📨</span><div><h1>הזמנות (Invitations)</h1><div class="sub">מעקב אחר בקשות SMS מ-Perla ולחיצות העובדים</div></div></div>
<div class="wrap">
 <div class="cards">
  <div class="kpi"><div class="n">%d</div><div class="l">סה״כ</div></div>
  <div class="kpi"><div class="n" style="color:#018ccf">%d</div><div class="l">נשלחו</div></div>
  <div class="kpi"><div class="n" style="color:#16a34a">%d</div><div class="l">נלחצו</div></div>
  <div class="kpi"><div class="n" style="color:#0e7a3a">%d</div><div class="l">הושלמו</div></div>
  <div class="kpi"><div class="n" style="color:#dc2626">%d</div><div class="l">נכשלו</div></div>
 </div>
 <form class="flt" method="get" action="/invitations">
  <select name="kind">%s</select>
  <select name="status"><option value="">כל הסטטוסים</option>%s%s%s%s%s</select>
  <input type="text" name="q" value="%s" placeholder="שם / טלפון / מקור…">
  <button type="submit">סינון</button>
 </form>
 <div class="tablewrap"><table>
  <thead><tr><th>#</th><th>סוג</th><th>שם העובד</th><th>טלפון</th><th>סטטוס</th><th>מקור</th><th>נשלח</th><th>נלחץ</th><th>הושלם</th><th>קישור</th></tr></thead>
  <tbody>%s</tbody>
 </table></div>
 <div class="pager">
  <span class="info">מציג %d–%d מתוך %d</span>
  <div>
   <a class="%s" href="/invitations?%spage=%d">« הקודם</a>
   <span class="cur">עמוד %d / %d</span>
   <a class="%s" href="/invitations?%spage=%d">הבא »</a>
  </div>
 </div>
</div></body></html>`,
		cnt(""), cnt("sent"), cnt("clicked"), cnt("completed"), cnt("failed"),
		kindOpts.String(),
		statusOpt("pending", "ממתין"), statusOpt("sent", "נשלח"), statusOpt("clicked", "נלחץ"), statusOpt("completed", "הושלם"), statusOpt("failed", "נכשל"),
		html.EscapeString(q),
		tb.String(),
		from, to, total,
		disabledIf(page <= 1), qp, page-1,
		page, pages,
		disabledIf(page >= pages), qp, page+1,
	)
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(htmlOut))
}

func disabledIf(b bool) string {
	if b {
		return "dis"
	}
	return ""
}

// invQS builds the kept query-string prefix (kind/status/q) for pagination links.
func invQS(kind, status, q string) string {
	var b strings.Builder
	add := func(k, v string) {
		if v != "" {
			b.WriteString(k + "=" + v + "&")
		}
	}
	add("kind", kind)
	add("status", status)
	add("q", q)
	return b.String()
}

func docFloat(v interface{}) float64 {
	switch x := v.(type) {
	case int64:
		return float64(x)
	case float64:
		return x
	case int:
		return float64(x)
	}
	return 0
}
