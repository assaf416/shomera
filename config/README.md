# הגדרות הודעות (אימייל + SMS)

כל השירותים של פרלה שולחים אימייל ו-SMS דרך הגדרה מרכזית אחת.

## קבצים
- `messaging.json` — ההגדרות האמיתיות עם סיסמאות/טוקנים. **לא נכנס ל-git** (ב-`.gitignore`).
- `messaging.example.json` — תבנית עם placeholders. **כן נכנס ל-git**.

המקור: הועתק מהמערכת הישנה (`~/projects/perla`) — SMTP של SendGrid ו-SMS של upsend (שער inforu).

## שימוש מתוך אפליקציית Go

הוסף ל-`go.mod` של האפליקציה:
```
require perla/shared/messaging v0.0.0
replace perla/shared/messaging => ../shared/messaging
```

ואז בקוד:
```go
import "perla/shared/messaging"

m, err := messaging.Load("")              // מאתר אוטומטית את config/messaging.json
if err != nil { log.Fatal(err) }

m.SendEmail("client@example.com", "נושא", "<p>שלום</p>")
m.SendSMS("972501234567", "הודעת בדיקה")
```

`Load("")` מחפש את `config/messaging.json` כלפי מעלה מתיקיית העבודה, כך שכל שירות
(גם אם רץ מתיקיית-המשנה שלו) מוצא את אותו קובץ הגדרות.

## מבנה
| מקטע | שדות |
|------|------|
| `smtp` | host, port, username, password, from_email, from_name, starttls |
| `sms`  | provider, endpoint, username, token, sender, signature, message_param |
