# language: he
תכונה: ניהול JWT Tokens
  כמשתמש משוחרר, אני רוצה שהטוקן שלי יפוג לאחר זמן
  וברצוני להיות מסוגל לרענן את ה-access_token שלי באמצעות refresh_token

  רקע:
    בהינתן שאני ב API
    וקיים משתמש פעיל עם דוא"ל "agent@test.com"
    והוא התחבר בהצלחה וקיבל access_token ו-refresh_token

  תרחיש: גישה לנתונים מוגנים עם access_token תקף
    בהינתן שיש לי access_token תקף
    כאשר אני שולח בקשת GET ל "/api/v1/auth/me" עם Authorization header
    אזי סטטוס התגובה הוא 200
    והתגובה מכילה את פרטי המשתמש

  תרחיש: דחיית גישה ללא access_token
    בהינתן שאני ב API
    כאשר אני שולח בקשת GET ל "/api/v1/auth/me" ללא Authorization header
    אזי סטטוס התגובה הוא 401
    והתגובה מכילה קוד שגיאה "AUTH_MISSING_TOKEN"

  תרחיש: דחיית גישה עם access_token פקוע
    בהינתן שיש לי access_token שפקע
    כאשר אני שולח בקשת GET ל "/api/v1/auth/me" עם Authorization header
    אזי סטטוס התגובה הוא 401
    והתגובה מכילה קוד שגיאה "AUTH_INVALID_TOKEN"

  תרחיש: רענון access_token עם refresh_token תקף
    בהינתן שיש לי refresh_token תקף
    כאשר אני שולח בקשת POST ל "/api/v1/auth/refresh" עם:
      | refresh_token | <valid_refresh_token> |
    אזי סטטוס התגובה הוא 200
    וקיבלתי access_token חדש
    והטוקן החדש תקף

  תרחיש: דחיית רענון עם refresh_token פקוע
    בהינתן שיש לי refresh_token שפקע
    כאשר אני שולח בקשת POST ל "/api/v1/auth/refresh" עם:
      | refresh_token | <expired_refresh_token> |
    אזי סטטוס התגובה הוא 401
    והתגובה מכילה קוד שגיאה "AUTH_INVALID_REFRESH_TOKEN"

  תרחיש: דחיית רענון עם refresh_token שגוי
    בהינתן שאני ב API
    כאשר אני שולח בקשת POST ל "/api/v1/auth/refresh" עם:
      | refresh_token | invalid_token |
    אזי סטטוס התגובה הוא 401
    והתגובה מכילה קוד שגיאה "AUTH_INVALID_REFRESH_TOKEN"

  תרחיש: התנתקות משיחה
    בהינתן שיש לי access_token תקף
    כאשר אני שולח בקשת POST ל "/api/v1/auth/logout" עם Authorization header
    אזי סטטוס התגובה הוא 200
    והתגובה מכילה את ההודעה "Logged out successfully"
