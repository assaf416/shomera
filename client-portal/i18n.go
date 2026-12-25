package main

// Hebrew → English dictionary, mirroring the Rails translations table + _t helper.
var dict = map[string]string{
	"ראשי":              "Home",
	"עובדים":            "Employees",
	"רשימת עובדים":      "Employee list",
	"עובדים בעדכון":     "Employees to update",
	"עדכוני עובדים":     "Employee updates",
	"פוליסות":           "Policies",
	"פוליסות לפתיחה":    "Policies to open",
	"פוליסות לחידוש":    "Policies to renew",
	"פוליסות לביטול":    "Policies to cancel",
	"פוליסות פעילות":    "Active policies",
	"פוליסות מבוטלות":   "Cancelled policies",
	"פוליסות בברור":     "Pending policies",
	"פוליסות שנדחו":     "Rejected policies",
	"מסמכים":            "Documents",
	"שאלונים רפואיים":   "Medical forms",
	"חוזים":             "Contracts",
	"דיווחי תאונות":     "Injury reports",
	"דוחות":             "Reports",
	"יצוא פעילים":       "Export active",
	"יצוא פוליסות מבוטלות": "Export cancelled",
	"יצוא כל הפוליסות":  "Export all",
	"חיפוש":             "Search",
	"יציאה":             "Logout",
	"תבנית בהירה":       "Light theme",
	"תבנית כהה":         "Dark theme",
	"עברית":             "Hebrew",
	"הודעות":            "Messages",
	"עובד":              "Employee",
	"עובד חדש":          "New employee",
	"פוליסה":            "Policy",
	"חברת ביטוח":        "Insurer",
	"מספר פוליסה":       "Policy no.",
	"סטטוס":             "Status",
	"תאריך":             "Date",
	"מתאריך":            "From",
	"עד":                "To",
	"שם":                "Name",
	"שם פרטי":           "First name",
	"שם משפחה":          "Last name",
	"דרכון":             "Passport",
	"טלפון":             "Phone",
	"מחלקה":             "Department",
	"מדינה":             "Country",
	"מין":               "Gender",
	"פרטי עובד":         "Employee details",
	"סקירה":             "Overview",
	"איבר שנפגע":        "Injured limb",
	"תאריך פגיעה":       "Injury date",
	"מצב":               "State",
	"ממתין למילוי":      "To fill",
	"מולאו":             "Filled",
	"הועלו":             "Uploaded",
	"צפייה":             "View",
	"הצג":               "Open",
	"קובץ":              "File",
	"סוג":               "Type",
	"אין נתונים":        "No data",
}

func translate(he, lang string) string {
	if lang == "English" {
		if en, ok := dict[he]; ok && en != "" {
			return en
		}
	}
	return he
}
