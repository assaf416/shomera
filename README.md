# Perla V2 - Go Microservices Architecture

A complete rewrite of the Rails-based Perla application into a modern microservices architecture using Go, HTMX, Alpine.js, and Bootstrap.

## 📋 Architecture Overview

The system is built as 4-6 independent Go services sharing a common PostgreSQL database:

```
┌─────────────────────────────────────────────────────────────┐
│                   Shared PostgreSQL Database                │
│        (Employees, Employers, Employments, Policies)        │
└─────────────────────────────────────────────────────────────┘
     ▲                    ▲                    ▲
     │                    │                    │
┌────┴────┐    ┌──────────┴───┐    ┌──────────┴──────┐
│  Core   │    │   Agent Web  │    │  Employer Web   │
│   API   │    │     App      │    │      App        │
│ Port    │    │   Port 3002  │    │   Port 3003     │
│ 3001    │    └──────────────┘    └─────────────────┘
└─────────┘
     ▲
     │ Shared Data Models
     ▼
┌──────────────────────────────────────────────────────────────┐
│                    /shared/models & /shared/db               │
│               (Reused across all services)                   │
└──────────────────────────────────────────────────────────────┘
```

### Services

1. **Core API** (`/core`)
   - REST API for all data operations
   - Admin dashboard for system setup
   - API token management
   - Database initialization and seeding
   - Runs on port 3001

2. **Agent Web App** (`/agent-web`)
   - Full-featured employee & medical form management
   - Insurance company administration
   - Policy and agreement management
   - Hebrew/English i18n
   - Bootstrap UI for desktop, Bulma for mobile
   - Runs on port 3002

3. **Employer Web App** (`/employer-web`)
   - Employer-facing dashboard
   - Employee roster management
   - Policy renewal tracking
   - Reports and analytics
   - Bootstrap UI for desktop, Bulma for mobile
   - Runs on port 3003

4. **Medical Forms App** (`/medical-forms`)
   - Medical form invitations (SMS/Email)
   - E-signature collection
   - Signature tracking and verification
   - Medical question catalog management
   - Form rendering engine

5. **Documents/Agreements App** (`/documents`)
   - Agreement template management
   - Document generation
   - E-signature and approval workflows
   - Document versioning and audit trail

6. **Admin Dashboard** (embedded in Core API)
   - User and API token management
   - System monitoring and analytics
   - Seed data import and management
   - Configuration UI

## 🚀 Quick Start

### Prerequisites

- Go 1.23+
- PostgreSQL 14+ (for production)
- SQLite 3+ (included with Go)
- Make

### Setup

1. **Clone and navigate to project:**
   ```bash
   cd ~/projects/perla-v2
   ```

2. **Install dependencies:**
   ```bash
   make install
   ```

3. **Configure environment:**
   ```bash
   cd core
   cp .env.example .env
   # Edit .env with your settings
   ```

4. **Run Core API (with seed data):**
   ```bash
   cd core
   PORT=3001 SEED_DATA_PATH=../import\ data/perla-export-tables.json go run main.go
   ```

The server will:
- ✓ Initialize SQLite database
- ✓ Run all migrations
- ✓ Seed data from JSON
- ✓ Start API on port 3001
- ✓ Serve admin UI at http://localhost:3001/admin
- ✓ Serve API docs at http://localhost:3001/swagger

### Development

**Run all services:**
```bash
# Terminal 1
make run-core

# Terminal 2
make run-agent

# Terminal 3
make run-employer
```

**Available Make commands:**
```bash
make install      # Install Go dependencies
make build        # Build all services
make run-core     # Run Core API
make run-agent    # Run Agent Web App
make run-employer # Run Employer Web App
make seed         # Seed database
make clean        # Clean build artifacts
```

## 📊 Database Schema

### Core Tables (Shared)

- **employees** - Foreign worker records
- **employers** - Company/employer records
- **employments** - Employee-to-Employer relationships (one employee can work for multiple employers)
- **users** - System users (agents, employer staff)
- **insurance_companies** - Insurance providers
- **agents** - Sales/support agents
- **policies** - Insurance policies
- **api_tokens** - API authentication tokens
- **activity_logs** - Audit trail

### Key Relationships

```
Employee (1) ──── (*) Employment ──── (1) Employer
                        │
                        └──── (1) InsuranceCompany
                        
User (1) ──── (*) Employer
         └──── (*) Activity
```

**Important:** Employees can work for multiple employers simultaneously. Each employment record captures:
- employee_no (varies per employer)
- phone_no (may vary)
- email (may vary)
- start_date, end_date
- insurance company
- policy information

## 🌍 Internationalization

- **Default language:** Hebrew (עברית)
- **Alternative:** English
- **i18n approach:** Database-driven translations with fallback to English

## 🎨 UI Stack

- **Frontend:** HTMX + Alpine.js for interactivity
- **Desktop CSS:** Bootstrap 5 + CoreUI theme
- **Mobile CSS:** Bulma responsive framework
- **Templates:** Go html/template with i18n support
- **Icons:** Bootstrap Icons

## 🔐 Security

- API tokens for external integration
- Password hashing (bcrypt)
- CORS middleware configured
- Activity logging for audit trail
- SQL injection protection via GORM
- CSRF protection with tokens

## 📡 API Documentation

API documentation is auto-generated and available at:
```
http://localhost:3001/swagger/index.html
```

### Key Endpoints

**Employees:**
- `GET /api/v1/employees` - List all employees
- `GET /api/v1/employees/:id` - Get employee details
- `POST /api/v1/employees` - Create employee
- `PUT /api/v1/employees/:id` - Update employee

**Employers:**
- `GET /api/v1/employers` - List all employers
- `GET /api/v1/employers/:id` - Get employer details
- `POST /api/v1/employers` - Create employer
- `PUT /api/v1/employers/:id` - Update employer

**Employments:**
- `GET /api/v1/employments` - List employments
- `GET /api/v1/employments/:id` - Get employment details
- `POST /api/v1/employments` - Create employment
- `PUT /api/v1/employments/:id` - Update employment

**Admin:**
- `POST /api/v1/admin/tokens` - Create API token
- `GET /api/v1/admin/tokens` - List tokens
- `DELETE /api/v1/admin/tokens/:id` - Revoke token
- `GET /api/v1/admin/stats` - System statistics

## 🗄️ Data Import

The system can be seeded with existing data from the Rails app:

```bash
SEED_DATA_PATH=../import\ data/perla-export-tables.json go run main.go
```

The seed file (`perla-export-tables.json`) contains:
- Users
- Employees
- Employers
- Employments
- Insurance Companies
- Agents

## 🚢 Deployment

### Kamal Configuration

Each service includes a `config/deploy.yml` for Kamal deployment:

```bash
# Build and deploy
kamal deploy

# View logs
kamal logs

# SSH into server
kamal ssh
```

### Environment Variables

**Production:**
```bash
ENV=production
POSTGRES_HOST=your-db.db.ondigitalocean.com
POSTGRES_USER=postgres
POSTGRES_PASSWORD=your-password
POSTGRES_DB=perla_v2
```

**Development:**
```bash
ENV=development
SQLITE_PATH=./perla.db
```

## 📈 Monitoring

System statistics available at:
```
GET /api/v1/admin/stats
```

Returns:
- Total employees
- Total employers
- Total employments
- Total users

## 🧪 Testing

```bash
make test
```

(Test implementation coming soon)

## 📝 Project Structure

```
perla-v2/
├── core/                      # Core API service
│   ├── main.go              # Entry point
│   ├── handlers/            # HTTP handlers
│   │   ├── health.go
│   │   ├── employee.go
│   │   ├── employer.go
│   │   ├── employment.go
│   │   ├── admin.go
│   │   └── auth.go
│   ├── routes/              # Route definitions
│   │   └── routes.go
│   ├── templates/           # HTML templates
│   │   ├── admin_dashboard.html
│   │   └── setup.html
│   └── go.mod
├── agent-web/               # Agent web application
│   └── main.go
├── employer-web/            # Employer web application
│   └── main.go
├── medical-forms/           # Medical forms service
│   └── main.go
├── documents/               # Documents/Agreements service
│   └── main.go
├── shared/                  # Shared code
│   ├── models/             # Data models
│   │   └── models.go
│   └── db/                 # Database layer
│       ├── database.go
│       └── seeder.go
├── import data/            # Seed data
│   └── perla-export-tables.json
├── README.md
├── Makefile
└── CLAUDE.md
```

## 🛠️ Development Guide

### Adding a New Model

1. Add struct to `shared/models/models.go`
2. Update `shared/db/database.go` Migrate() function
3. Create handler in appropriate service
4. Add routes in `routes/routes.go`

### Adding a New Endpoint

1. Create handler in `handlers/*.go`
2. Add swagger comments
3. Register route in `routes/routes.go`
4. Test via `/api/v1/*`

## 📚 Resources

- [Go Documentation](https://golang.org/doc/)
- [Gin Framework](https://github.com/gin-gonic/gin)
- [GORM Database](https://gorm.io/)
- [HTMX](https://htmx.org/)
- [Alpine.js](https://alpinejs.dev/)
- [Bootstrap 5](https://getbootstrap.com/)
- [Bulma CSS](https://bulma.io/)

## 🤝 Contributing

1. Create a feature branch
2. Make changes
3. Test locally: `make run-core`
4. Commit with clear messages
5. Push to repository

## 📞 Support

For issues or questions:
1. Check existing issues
2. Create detailed bug report
3. Include environment info and reproduction steps

---

**Built with ❤️ using Go, HTMX, and Alpine.js**
