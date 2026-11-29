# language: he
תכונה: ניהול משתמשים
  כמנהל מערכת, אני רוצה ליצור, לעדכן ולמחוק משתמשים
  כדי לנהל גישה למערכת לעובדי שונים

  רקע:
    בהינתן שאני ב API
    והנני משתמש admin עם access_token תקף

  תרחיש: יצירת משתמש חדש כמנהל
    בהינתן שיש לי access_token של admin
    כאשר אני שולח בקשת POST ל "/api/v1/users" עם:
      | name | Test User |
      | email | newuser@test.com |
      | password | SecurePass123 |
      | role | employer_staff |
      | employer_id | 1 |
    אזי סטטוס התגובה הוא 201
    והתגובה מכילה את המשתמש החדש
    וסטטוס ה-is_active הוא true

  תרחיש: דחיית יצירת משתמש ללא תפקיד מנהל
    בהינתן שיש לי access_token של employer_staff
    כאשר אני שולח בקשת POST ל "/api/v1/users"
    אזי סטטוס התגובה הוא 403
    והתגובה מכילה קוד שגיאה "AUTH_FORBIDDEN"

  תרחיש: דחיית יצירת משתמש עם דוא"ל קיים
    בהינתן שיש לי access_token של admin
    וקיים משתמש עם דוא"ל "existing@test.com"
    כאשר אני שולח בקשת POST ל "/api/v1/users" עם:
      | name | Duplicate User |
      | email | existing@test.com |
      | password | SecurePass123 |
      | role | agent |
    אזי סטטוס התגובה הוא 400
    והתגובה מכילה קוד שגיאה "USER_EMAIL_EXISTS"

  תרחיש: דחיית יצירת משתמש עם סיסמה חלשה
    בהינתן שיש לי access_token של admin
    כאשר אני שולח בקשת POST ל "/api/v1/users" עם:
      | name | Weak Password User |
      | email | weakpass@test.com |
      | password | weak |
      | role | agent |
    אזי סטטוס התגובה הוא 400
    והתגובה מכילה קוד שגיאה "AUTH_INVALID_PASSWORD_FORMAT"

  תרחיש: עדכון פרטי המשתמש שלי
    בהינתן שיש לי access_token וID משתמש
    כאשר אני שולח בקשת PUT ל "/api/v1/users/:id" עם:
      | name | Updated Name |
    אזי סטטוס התגובה הוא 200
    וההודעה מכילה "User updated successfully"
    והשם המעודכן מופיע בתגובה

  תרחיש: דחיית עדכון של משתמש אחר ללא הרשאה
    בהינתן שיש לי access_token של employer_staff
    וID של משתמש אחר
    כאשר אני שולח בקשת PUT ל "/api/v1/users/:other_id"
    אזי סטטוס התגובה הוא 403
    והתגובה מכילה קוד שגיאה "AUTH_FORBIDDEN"

  תרחיש: מחיקת משתמש כמנהל
    בהינתן שיש לי access_token של admin
    וקיים משתמש עם ID 5
    כאשר אני שולח בקשת DELETE ל "/api/v1/users/5"
    אזי סטטוס התגובה הוא 204

  תרחיש: דחיית מחיקת משתמש ללא תפקיד מנהל
    בהינתן שיש לי access_token של employer_staff
    כאשר אני שולח בקשת DELETE ל "/api/v1/users/5"
    אזי סטטוס התגובה הוא 403
    והתגובה מכילה קוד שגיאה "AUTH_FORBIDDEN"

  תרחיש: קבלת רשימת משתמשים כמנהל
    בהינתן שיש לי access_token של admin
    כאשר אני שולח בקשת GET ל "/api/v1/users"
    אזי סטטוס התגובה הוא 200
    והתגובה מכילה מערך משתמשים
    והתגובה מכילה pagination

  תרחיש: דחיית קבלת רשימת משתמשים ללא הרשאה
    בהינתן שיש לי access_token של employee
    כאשר אני שולח בקשת GET ל "/api/v1/users"
    אזי סטטוס התגובה הוא 403
