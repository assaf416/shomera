# Platform Core - פלטפורמת ניהול קבצים ודוקומנטים

שרות מיקרו ניהול קבצים, שאלונים רפואיים וחוזים עבור מערכת פרלה.

## 🏗️ ארכיטקטורה

שלוש קטגוריות ניהול נפרדות:

1. **Documents Service** - ניהול קבצים ודוקומנטים
2. **Medical Forms Service** - שאלונים רפואיים וטפסים
3. **Contracts Service** - תבניות וניהול חוזים

## 🚀 התחלה מהירה

### דרישות
- Go 1.21+
- PostgreSQL
- Port 3004 זמין

### התקנה

```bash
cd platform-core
go mod download
go run main.go
```

השרות יהיה זמין ב: `http://localhost:3004`

## 📡 API Endpoints

### Health Check
```
GET /api/v1/health
```

### Documents
```
GET  /api/v1/documents           - קבל רשימת מסמכים
POST /api/v1/documents           - יצור מסמך חדש
GET  /api/v1/documents/{id}      - קבל מסמך מסוים
DELETE /api/v1/documents/{id}    - מחק מסמך
```

### Medical Forms
```
GET  /api/v1/medical-forms              - קבל רשימת שאלונים
GET  /api/v1/medical-forms/{insuranceId} - קבל שאלונים לחברה
POST /api/v1/medical-forms              - צור שאלון חדש
```

### Contracts
```
GET  /api/v1/contracts           - קבל רשימת חוזים
POST /api/v1/contracts           - צור חוזה חדש
GET  /api/v1/contracts/{id}      - קבל חוזה מסוים
PUT  /api/v1/contracts/{id}      - עדכן חוזה
```

## 🌐 UI Pages

- `/` - עמוד בית
- `/documents` - ניהול מסמכים
- `/medical-forms` - שאלונים רפואיים
- `/contracts` - ניהול חוזים

## 🎨 UI Framework

- **Desktop**: CoreUI Bootstrap RTL
- **Mobile**: Bulma CSS (בעתיד)
- **Language**: Hebrew (עברית)

## 📊 Database

כל טבלה צריכה `employer_id` עבור multi-tenant isolation:

```sql
ALTER TABLE documents ADD COLUMN employer_id INT;
ALTER TABLE medical_forms ADD COLUMN employer_id INT;
ALTER TABLE contracts ADD COLUMN employer_id INT;
```

## 🔗 Integration

שרות זה מתכנן עם:
- **Main App** (port 3002) - סוכנים ומעסיקים
- **Core API** (port 3001) - אימות וניהול משתמשים
- **S3** - אחסון קבצים
- **External Chat Server** - הודעות

## 📝 התפתחות

### Phase 1
- ✅ Setup CoreUI UI
- ✅ Dashboard ותפריט
- ⏳ Database integration

### Phase 2
- ⏳ Documents Service (S3 integration)
- ⏳ Medical Forms (PDF generation)
- ⏳ Contracts (Template engine)

### Phase 3
- ⏳ API Integration
- ⏳ Multi-tenant isolation
- ⏳ Performance tuning

## 🛠️ Development

כדי להוסיף נתיב חדש:

```go
// main.go
r.GET("/path", handlerFunc)
```

כדי להוסיף template חדש:

```go
// main.go
c.HTML(http.StatusOK, "layout.html", gin.H{
    "page": "new-page",
})

// templates/new-page-content.html
{{ define "new-page-content" }}
...content...
{{ end }}
```

## 📋 License

© 2026 Perla - All rights reserved
