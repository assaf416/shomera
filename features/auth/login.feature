# language: he
תכונה: הזדהות משתמשים עם JWT
  כסוכן או מעסיק, אני רוצה להיות מסוגל להתחבר לעבודה עם דוא"ל וסיסמה
  כדי לקבל JWT tokens שאני יכול להשתמש בהם לגישה לשירותים אחרים

  רקע:
    בהינתן שיש לנו שירות ה-API הפועל
    וקיימים המשתמשים הבאים:
      | דוא"ל | סיסמה | תפקיד | סטטוס |
      | agent@test.com | password123 | agent | פעיל |
      | employer@test.com | password456 | employer_staff | פעיל |
      | inactive@test.com | password789 | employee | לא פעיל |

  תרחיש: התחברות מוצלחת עם בעלי הסמכות תקפים
    בהינתן שאני ב API
    וקיים משתמש פעיל עם דוא"ל "agent@test.com" וסיסמה "password123"
    כאשר אני שולח בקשת POST ל "/api/v1/auth/login" עם:
      | email | agent@test.com |
      | password | password123 |
    אזי סטטוס התגובה הוא 200
    וקיבלתי access_token
    וקיבלתי refresh_token
    והתגובה מכילה את המשתמש עם תפקיד "agent"
    וה-access_token מכיל את דוא"ל המשתמש

  תרחיש: התחברות כושלת עם סיסמה שגויה
    בהינתן שאני ב API
    וקיים משתמש עם דוא"ל "agent@test.com" וסיסמה "password123"
    כאשר אני שולח בקשת POST ל "/api/v1/auth/login" עם:
      | email | agent@test.com |
      | password | wrongpassword |
    אזי סטטוס התגובה הוא 401
    והתגובה מכילה קוד שגיאה "AUTH_INVALID_CREDENTIALS"

  תרחיש: התחברות כושלת עם דוא"ל שאינו קיים
    בהינתן שאני ב API
    כאשר אני שולח בקשת POST ל "/api/v1/auth/login" עם:
      | email | nonexistent@test.com |
      | password | password123 |
    אזי סטטוס התגובה הוא 401
    והתגובה מכילה קוד שגיאה "AUTH_INVALID_CREDENTIALS"

  תרחיש: התחברות כושלת למשתמש לא פעיל
    בהינתן שאני ב API
    וקיים משתמש לא פעיל עם דוא"ל "inactive@test.com" וסיסמה "password789"
    כאשר אני שולח בקשת POST ל "/api/v1/auth/login" עם:
      | email | inactive@test.com |
      | password | password789 |
    אזי סטטוס התגובה הוא 401
    והתגובה מכילה קוד שגיאה "AUTH_INVALID_CREDENTIALS"

  תרחיש: נעילת חשבון לאחר ניסיונות התחברות כושלים מרובים
    בהינתן שאני ב API
    וקיים משתמש עם דוא"ל "agent@test.com" וסיסמה "password123"
    כאשר אני משדר 5 בקשות POST ל "/api/v1/auth/login" עם סיסמה שגויה
    אזי סטטוס התגובה הוא 401
    והתגובה מכילה קוד שגיאה "AUTH_ACCOUNT_LOCKED"
    וחשבון המשתמש נעול לשיבוציים 30 דקות

  תרחיש: איפוס ניסיונות התחברות על התחברות מוצלחת
    בהינתן שאני ב API
    וקיים משתמש עם דוא"ל "agent@test.com" וסיסמה "password123"
    וניסיון התחברות כושל אחד
    כאשר אני שולח בקשת POST ל "/api/v1/auth/login" עם בעלי הסמכות נכונים
    אזי סטטוס התגובה הוא 200
    וקיבלתי access_token חדש
    וכמות ניסיונות ההתחברות הכושלים אפסה
