package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Employer-scoped employee page: same template + common-action toolbar as agent-web,
// but data is this employer's only (in-memory myEmps/myPols from seed.json).

func empByPassport(passport string) (Employee, bool) {
	for _, e := range myEmps {
		if e.Passport == passport {
			return e, true
		}
	}
	return Employee{}, false
}

func polsByPassport(passport string) []Policy {
	out := []Policy{}
	for _, p := range myPols {
		if p.Passport == passport {
			out = append(out, p)
		}
	}
	return out
}

// employeePage — details panel + common toolbar + record cards for one employee.
func employeePage(c *gin.Context) {
	passport := c.Query("passport")
	emp, ok := empByPassport(passport)
	d := base(c, "employee", "")
	if !ok {
		d["notFound"] = true
		c.HTML(http.StatusNotFound, "layout.html", d)
		return
	}
	pols := polsByPassport(passport)
	insurer, empNo := "מנורה", ""
	latest := Policy{}
	if len(pols) > 0 {
		latest = pols[len(pols)-1]
		if latest.InsuranceCompanyName != "" {
			insurer = latest.InsuranceCompanyName
		}
		empNo = latest.EmployeeNo
	}
	// demo medical forms so the toolbar's "send SMS" (unsigned) + "signed form" are meaningful
	medforms := []map[string]interface{}{
		{"employer_name": employer.Name, "insurance_company_name": insurer, "status": "לא מולא", "sent_at": "10/12/2026"},
		{"employer_name": employer.Name, "insurance_company_name": insurer, "status": "מולא", "sent_at": "02/11/2026"},
	}
	employments := []map[string]interface{}{
		{"employer_name": employer.Name, "employee_no": empNo, "department": emp.Occupation,
			"phone_no": emp.PhoneNo, "start_date": "", "end_date": "", "status": "פעיל"},
	}
	empty := []map[string]interface{}{}

	d["title"] = emp.FirstName + " " + emp.LastName
	d["emp"] = emp
	d["employments"] = employments
	d["policies"] = pols
	d["medforms"] = medforms
	d["injuries"] = empty
	d["changes"] = empty
	d["documents"] = empty
	d["hasUnsigned"] = true
	d["smsInsurer"] = insurer
	d["latest"] = latest
	d["empNo"] = empNo
	c.HTML(http.StatusOK, "layout.html", d)
}

// employeeAction — isure / kp_card / send_sms via the real doc-manager (same as agent-web).
func employeeAction(c *gin.Context) {
	var in struct {
		Action       string `json:"action"`
		Passport     string `json:"passport"`
		EmployeeName string `json:"employee_name"`
		PhoneNo      string `json:"phone_no"`
		Insurer      string `json:"insurer"`
		KpName       string `json:"kp_name"`
		KpNo         string `json:"kp_no"`
		PolicyNo     string `json:"policy_no"`
		StartDate    string `json:"start_date"`
		EndDate      string `json:"end_date"`
		Label        string `json:"label"`
	}
	_ = c.ShouldBindJSON(&in)
	switch in.Action {
	case "isure":
		key := insurerKey[in.Insurer]
		if key == "" {
			c.JSON(200, gin.H{"ok": false, "message": "אין תבנית אישור ל" + in.Insurer})
			return
		}
		res, code, err := docPost("/api/v1/isure", map[string]interface{}{
			"insurer": key, "employee_name": in.EmployeeName, "passport": in.Passport,
			"kp_no": in.KpNo, "policy_no": in.PolicyNo, "start_date": in.StartDate, "end_date": in.EndDate,
		})
		if err != nil || code != 200 {
			c.JSON(200, gin.H{"ok": false, "message": "שגיאה בהפקת אישור ביטוח"})
			return
		}
		c.JSON(200, gin.H{"ok": true, "message": "אישור ביטוח הופק", "url": absURL(str2(res["isure_url"]))})
	case "kp_card":
		key := kpKey[in.KpName]
		if key == "" {
			c.JSON(200, gin.H{"ok": false, "message": "אין תבנית כרטיס ל" + in.KpName})
			return
		}
		res, code, err := docPost("/api/v1/kp-cards", map[string]interface{}{
			"card_type": key, "name": in.EmployeeName, "uid": in.KpNo, "passport": in.Passport,
		})
		if err != nil || code != 200 {
			c.JSON(200, gin.H{"ok": false, "message": "שגיאה בהפקת כרטיס קופ״ח"})
			return
		}
		c.JSON(200, gin.H{"ok": true, "message": "כרטיס קופת חולים הופק", "url": absURL(str2(res["card_url"]))})
	case "send_sms":
		tmpl := insurerMFTemplate[in.Insurer]
		if tmpl == "" {
			tmpl = "menora-img"
		}
		phone := in.PhoneNo
		if phone == "" {
			phone = "0500000000"
		}
		res, code, err := docPost("/api/v1/medical-forms", map[string]interface{}{
			"template": tmpl, "employee_name": in.EmployeeName, "passport": in.Passport, "phone_no": phone, "language": "he",
		})
		if err != nil || code != 200 {
			c.JSON(200, gin.H{"ok": false, "message": "שגיאה בשליחת SMS"})
			return
		}
		c.JSON(200, gin.H{"ok": true, "message": "SMS נשלח לעובד למילוי השאלון", "url": absURL(str2(res["fill_url"]))})
	default:
		msg := map[string]string{"show": "פותח מסמך…", "approve": "הבקשה אושרה", "reject": "הבקשה נדחתה"}[in.Action]
		if msg == "" {
			msg = "בוצע"
		}
		if in.Label != "" {
			msg += " · " + in.Label
		}
		c.JSON(200, gin.H{"ok": true, "message": msg})
	}
}

// employeeEdit — update the in-memory employee + policies (passport/name/phone/email/emp_no).
func employeeEdit(c *gin.Context) {
	var in struct {
		Passport  string `json:"passport"`
		NewPass   string `json:"new_passport"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Phone     string `json:"phone_no"`
		Email     string `json:"email"`
		EmpNo     string `json:"employee_no"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	np := in.NewPass
	if np == "" {
		np = in.Passport
	}
	for i := range myEmps {
		if myEmps[i].Passport == in.Passport {
			myEmps[i].FirstName, myEmps[i].LastName = in.FirstName, in.LastName
			myEmps[i].PhoneNo, myEmps[i].Email, myEmps[i].Passport = in.Phone, in.Email, np
		}
	}
	for i := range myPols {
		if myPols[i].Passport == in.Passport {
			myPols[i].Passport, myPols[i].EmployeeNo = np, in.EmpNo
		}
	}
	c.JSON(200, gin.H{"ok": true, "message": "הפרטים עודכנו", "passport": np})
}

func str2(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
