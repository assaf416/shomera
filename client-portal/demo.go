package main

// Built-in sample data matching the Perla /api/client/* response shapes
// (see features/support/perla_api.rb in the Rails app). Lets the web + mobile
// UI render with realistic content with no live backend.

func m(kv ...interface{}) map[string]interface{} {
	o := map[string]interface{}{}
	for i := 0; i+1 < len(kv); i += 2 {
		o[kv[i].(string)] = kv[i+1]
	}
	return o
}

var demoSummary = m(
	"employees", 24, "employees_to_edit", 3, "open_policies", 5, "to_cancel_policies", 2,
	"cancelled_policies", 8, "active_policies", 18, "rejected_policies", 1, "pending_policies", 4,
	"renew_policies", 6, "medical_forms_to_fill", 7,
)

var demoMessages = []map[string]interface{}{
	m("from", "חברת מנורה", "subject", "חידוש פוליסות לרבעון הקרוב", "body", "נא להשלים חידוש ל-6 עובדים עד סוף החודש.", "date", "19/12/2026"),
	m("from", "מערכת דלור", "subject", "3 עובדים בעדכון פרטים", "body", "חסר מספר עובד ל-3 עובדים. יש להשלים כדי להפיק פוליסה.", "date", "17/12/2026"),
	m("from", "איילון ביטוח", "subject", "אישור קבלת מסמכים", "body", "המסמכים שהעלית נקלטו בהצלחה.", "date", "15/12/2026"),
}

func emp(id int, first, last, passport, phone, dept, gender, country string) map[string]interface{} {
	return m("id", id, "first_name", first, "last_name", last, "passport", passport,
		"phone_no", phone, "department", dept, "gender", gender, "country", country,
		"emp_no", "E-"+itoa(1000+id), "passport_picture", "")
}

var demoEmployees = []map[string]interface{}{
	emp(1, "IVAN", "PETROV", "AB1385251", "0509910241", "בניין", "זכר", "אוקראינה"),
	emp(2, "ANNA", "KOVALENKO", "CD7781902", "0521234567", "ניקיון", "נקבה", "אוקראינה"),
	emp(3, "RAJ", "KUMAR", "N4521887", "0538887777", "חקלאות", "זכר", "הודו"),
	emp(4, "MARIA", "SANTOS", "P9087654", "0547776666", "סיעוד", "נקבה", "פיליפינים"),
	emp(5, "CHEN", "WEI", "E12349876", "0526665555", "בניין", "זכר", "סין"),
	emp(6, "SUPHA", "WONG", "TH556677", "0553334444", "מסעדנות", "נקבה", "תאילנד"),
	emp(7, "OLEKSII", "SHEVCHENKO", "AB9988776", "0502223333", "בניין", "זכר", "אוקראינה"),
	emp(8, "PRIYA", "SHARMA", "N7766554", "0541112222", "סיעוד", "נקבה", "הודו"),
	emp(9, "DMYTRO", "BONDAR", "AB1122334", "0509998888", "חקלאות", "זכר", "אוקראינה"),
	emp(10, "LUZ", "REYES", "P4433221", "0547778888", "ניקיון", "נקבה", "פיליפינים"),
}

func pol(company, no, status, start, end, name, passport string) map[string]interface{} {
	return m("insurance_company", company, "policy_no", no, "status", status,
		"start_date", start, "end_date", end, "employee_name", name, "passport", passport)
}

var demoPolicies = []map[string]interface{}{
	pol("מנורה", "MN-100245", "פעילה", "01/01/2026", "31/12/2026", "IVAN PETROV", "AB1385251"),
	pol("איילון", "AY-553201", "פעילה", "15/02/2026", "14/02/2027", "ANNA KOVALENKO", "CD7781902"),
	pol("הראל", "HR-889012", "בקשת חידוש", "01/01/2025", "31/12/2025", "RAJ KUMAR", "N4521887"),
	pol("מנורה", "MN-100788", "בקשת חידוש ברצף", "01/03/2025", "28/02/2026", "MARIA SANTOS", "P9087654"),
	pol("הכשרה", "HK-220114", "פתיחה", "", "", "CHEN WEI", "E12349876"),
	pol("איילון", "AY-553990", "פתיחה", "", "", "SUPHA WONG", "TH556677"),
	pol("מנורה", "MN-101002", "בקשת ביטול", "01/01/2026", "31/12/2026", "OLEKSII SHEVCHENKO", "AB9988776"),
	pol("הראל", "HR-889777", "מבוטלת", "01/06/2025", "31/05/2026", "PRIYA SHARMA", "N7766554"),
	pol("מנורה", "MN-100333", "בברור", "", "", "DMYTRO BONDAR", "AB1122334"),
	pol("הכשרה", "HK-220998", "נדחה", "", "", "LUZ REYES", "P4433221"),
	pol("איילון", "AY-554120", "פעילה", "10/01/2026", "09/01/2027", "IVAN PETROV", "AB1385251"),
	pol("מנורה", "MN-101234", "בקשת חידוש", "01/02/2025", "31/01/2026", "ANNA KOVALENKO", "CD7781902"),
}

func mf(id int, name, passport, status, date string) map[string]interface{} {
	return m("id", id, "employee_name", name, "passport", passport, "status", status, "date", date, "insurance_company", "מנורה")
}

var demoMedicalForms = []map[string]interface{}{
	mf(101, "IVAN PETROV", "AB1385251", "מולא", "12/12/2026"),
	mf(102, "ANNA KOVALENKO", "CD7781902", "מולא", "10/12/2026"),
	mf(103, "RAJ KUMAR", "N4521887", "לא מולא", ""),
	mf(104, "MARIA SANTOS", "P9087654", "לא מולא", ""),
	mf(105, "CHEN WEI", "E12349876", "לא מולא", ""),
	mf(106, "SUPHA WONG", "TH556677", "UPLOADED", "08/12/2026"),
	mf(107, "PRIYA SHARMA", "N7766554", "UPLOADED", "05/12/2026"),
}

var demoInjuryForms = []map[string]interface{}{
	m("id", 201, "employee_name", "IVAN PETROV", "passport", "AB1385251", "injury_date", "03/11/2026", "injured_limb", "יד ימין", "injury_location", "אתר בנייה"),
	m("id", 202, "employee_name", "CHEN WEI", "passport", "E12349876", "injury_date", "21/10/2026", "injured_limb", "גב תחתון", "injury_location", "מחסן"),
}

var demoAggrements = []map[string]interface{}{
	m("id", 301, "employee_name", "IVAN PETROV", "passport", "AB1385251", "status", "חתום", "signed_at", "01/01/2026", "kind", "חוזה העסקה"),
	m("id", 302, "employee_name", "ANNA KOVALENKO", "passport", "CD7781902", "status", "ממתין לחתימה", "signed_at", "", "kind", "חוזה העסקה"),
	m("id", 303, "employee_name", "RAJ KUMAR", "passport", "N4521887", "status", "חתום", "signed_at", "15/02/2026", "kind", "נספח שכר"),
}

var demoDocuments = []map[string]interface{}{
	m("id", 401, "employee_name", "IVAN PETROV", "passport", "AB1385251", "kind", "דרכון", "filename", "passport_ivan.pdf", "created_at", "01/01/2026"),
	m("id", 402, "employee_name", "ANNA KOVALENKO", "passport", "CD7781902", "kind", "ויזה", "filename", "visa_anna.pdf", "created_at", "15/02/2026"),
	m("id", 403, "employee_name", "RAJ KUMAR", "passport", "N4521887", "kind", "אישור רפואי", "filename", "medical_raj.pdf", "created_at", "20/02/2026"),
}

// a full single-employee profile (employee + related records)
var demoEmployee = m(
	"employee", m("id", 1, "first_name", "IVAN", "last_name", "PETROV", "passport", "AB1385251",
		"passport_picture", "", "gender", "זכר", "birth_date", "01/01/1990", "country", "אוקראינה",
		"country_code", "UA", "department", "בניין", "emp_no", "E-1001", "phone_no", "0509910241"),
	"policies", []map[string]interface{}{
		pol("מנורה", "MN-100245", "פעילה", "01/01/2026", "31/12/2026", "IVAN PETROV", "AB1385251"),
		pol("איילון", "AY-554120", "פעילה", "10/01/2026", "09/01/2027", "IVAN PETROV", "AB1385251"),
	},
	"medical_forms", []map[string]interface{}{mf(101, "IVAN PETROV", "AB1385251", "מולא", "12/12/2026")},
	"injury_forms", []map[string]interface{}{demoInjuryForms[0]},
	"aggrements", []map[string]interface{}{demoAggrements[0]},
	"documents", []map[string]interface{}{demoDocuments[0]},
	"aggrement_templates", []map[string]interface{}{m("id", 1, "name", "חוזה העסקה (עברית)"), m("id", 2, "name", "נספח שכר")},
)
