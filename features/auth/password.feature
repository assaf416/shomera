# language: he
תכונה: ניהול סיסמאות
  כמשתמש, אני רוצה להיות מסוגל לשנות את הסיסמה שלי
  כדי לשמור על ביטחון החשבון שלי

  רקע:
    בהינתן שאני ב API
    וקיים משתמש עם דוא"ל "user@test.com" וסיסמה "CurrentPass123"
    והוא התחבר בהצלחה וקיבל access_token

  תרחיש: שינוי סיסמה מוצלח
    בהינתן שיש לי access_token תקף
    כאשר אני שולח בקשת POST ל "/api/v1/auth/change-password" עם:
      | old_password | CurrentPass123 |
      | new_password | NewSecure456 |
    אזי סטטוס התגובה הוא 200
    והתגובה מכילה את ההודעה "Password changed successfully"
    וברשימה החשבון שלי עם הסיסמה הישנה כבר לא עובד

  תרחיש: דחיית שינוי סיסמה עם סיסמה ישנה שגויה
    בהינתן שיש לי access_token תקף
    כאשר אני שולח בקשת POST ל "/api/v1/auth/change-password" עם:
      | old_password | WrongPassword |
      | new_password | NewSecure456 |
    אזי סטטוס התגובה הוא 401
    והתגובה מכילה קוד שגיאה "AUTH_INVALID_OLD_PASSWORD"

  תרחיש: דחיית שינוי סיסמה עם סיסמה חלשה
    בהינתן שיש לי access_token תקף
    כאשר אני שולח בקשת POST ל "/api/v1/auth/change-password" עם:
      | old_password | CurrentPass123 |
      | new_password | weak |
    אזי סטטוס התגובה הוא 400
    והתגובה מכילה קוד שגיאה "AUTH_INVALID_PASSWORD"

  תרחיש: דחיית שינוי סיסמה ללא התחברות
    בהינתן שאני ב API
    כאשר אני שולח בקשת POST ל "/api/v1/auth/change-password" ללא Authorization header
    אזי סטטוס התגובה הוא 401
    והתגובה מכילה קוד שגיאה "AUTH_NOT_AUTHENTICATED"
