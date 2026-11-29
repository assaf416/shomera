# Perla V2 - Architecture & Design Document

## Executive Summary

Perla V2 is a modern, scalable microservices architecture rewriting the Rails 8 Perla application in Go. The system uses shared database tables with independent services for different business domains, enabling parallel development and independent deployment.

## System Architecture

### High-Level Overview

```
┌──────────────────────────────────────────────────────────────────┐
│                        External Clients                           │
│          (Browsers, Mobile Apps, Third-party Integrations)       │
└────────────────────────┬─────────────────────────────────────────┘
                         │
                         ▼
         ┌───────────────────────────────────┐
         │   API Gateway / Reverse Proxy     │
         │      (Kamal / Nginx)              │
         └───────────────────────────────────┘
                         │
        ┌────────────────┼────────────────┐
        ▼                ▼                ▼
    ┌────────┐      ┌──────────┐    ┌──────────┐
    │  Core  │      │  Agent   │    │Employer  │
    │  API   │      │  Web App │    │Web App   │
    │ :3001  │      │ :3002    │    │  :3003   │
    └────────┘      └──────────┘    └──────────┘
        │                │                │
        ├────────┬───────┼────────┬───────┤
        │        │       │        │       │
        ▼        ▼       ▼        ▼       ▼
    ┌─────────────────────────────────────────────┐
    │     Shared PostgreSQL Database              │
    │  (Employees, Employers, Employments, etc.)  │
    └─────────────────────────────────────────────┘
        ▲                                   ▲
        │                                   │
        ├─────────────────────┬─────────────┤
        │                     │             │
    ┌────────┐          ┌──────────┐  ┌────────┐
    │Medical │          │Documents │  │Admin   │
    │Forms   │          │& Agree.  │  │Events  │
    │Service │          │Service   │  │Logging │
    └────────┘          └──────────┘  └────────┘
     :3004                :3005         :5000
```

## Service Breakdown

### 1. Core API Service (:3001)
**Purpose:** Central API for all data operations, authentication, and system administration.

**Key Responsibilities:**
- RESTful API for CRUD operations on all entities
- User authentication and authorization
- API token generation and management
- Database migrations and seeding
- System statistics and monitoring
- Admin UI for setup and configuration

**Technology:**
- Gin web framework
- GORM ORM
- SQLite (dev) / PostgreSQL (prod)
- Swagger for API documentation

**Key Endpoints:**
```
GET/POST   /api/v1/employees
GET/PUT    /api/v1/employees/:id
GET/POST   /api/v1/employers
GET/PUT    /api/v1/employers/:id
GET/POST   /api/v1/employments
GET/PUT    /api/v1/employments/:id
POST       /api/v1/admin/tokens
GET        /api/v1/admin/stats
GET        /admin          (UI)
```

### 2. Agent Web App (:3002)
**Purpose:** Comprehensive management interface for insurance agents.

**Key Features:**
- Employee roster management
- Medical form distribution and tracking
- Policy management and renewals
- Insurance company administration
- Agreement management
- Performance reports and analytics

**Technology Stack:**
- Go Gin for backend
- HTMX for dynamic interactions
- Alpine.js for client-side logic
- Bootstrap 5 (desktop) + Bulma (mobile)
- Hebrew/English i18n

**Key Pages:**
- `/dashboard` - Agent dashboard
- `/employees` - Employee management
- `/medical-forms` - Medical form status
- `/policies` - Policy tracking
- `/agreements` - Agreement management
- `/reports` - Analytics and reports

### 3. Employer Web App (:3003)
**Purpose:** Employer-facing application for employee management and policy oversight.

**Key Features:**
- Company dashboard
- Employee roster (read-mostly)
- Policy status and renewals
- Document submissions and tracking
- Contact management
- Self-service features

**Technology Stack:**
- Go Gin for backend
- HTMX for dynamic interactions
- Alpine.js for client-side logic
- Bootstrap 5 (desktop) + Bulma (mobile)
- Hebrew/English i18n

**Key Pages:**
- `/dashboard` - Company overview
- `/employees` - Employee directory
- `/policies` - Company policies
- `/documents` - Document submissions
- `/profile` - Company settings

### 4. Medical Forms Service (:3004)
**Purpose:** Specialized service for medical form lifecycle management.

**Key Features:**
- Medical form invitations (SMS/Email)
- Form rendering engine
- E-signature collection
- Digital signature verification
- Form validation engine
- Question catalog management per insurance company
- Form templates and versioning

**Key Responsibilities:**
- Handle form distribution workflows
- Track form status and responses
- Manage signature lifecycle
- Integrate with insurance company question catalogs
- Generate audit trails

**Technology:**
- Go Gin for backend
- E-signature library integration
- SMS/Email service integration

### 5. Documents/Agreements Service (:3005)
**Purpose:** Document and agreement template management.

**Key Features:**
- Agreement template CRUD
- Document generation from templates
- E-signature workflows
- Document versioning and audit trails
- Multi-language support
- Document archival

**Technology:**
- Go Gin for backend
- Template engine for document generation
- E-signature provider integration

### 6. Admin & Logging
**Purpose:** System monitoring, logging, and administrative oversight.

**Features:**
- Activity logging and audit trail
- System health monitoring
- Error tracking and debugging
- Performance metrics
- User action history

**Components:**
- Centralized logging
- Metrics collection
- Event streaming

## Data Model

### Core Entities

```
Employee
├── id (PK)
├── first_name, last_name
├── passport (unique)
├── phone_no, email
├── birth_date, gender, country
├── occupation, status
├── bank information
├── documents and signatures
└── employments (1-to-many)

Employer
├── id (PK)
├── name, uid (unique)
├── contact info (email, phone, address)
├── industry, status
├── agent_id (FK to Agent)
├── api_token
├── users (1-to-many)
└── employments (1-to-many)

Employment
├── id (PK)
├── employee_id (FK)
├── employer_id (FK)
├── employee_no (varies per employer)
├── start_date, end_date
├── insurance_company_id (FK)
├── policy_no
├── status
├── various date tracking fields
└── forms (medical, agreements)

InsuranceCompany
├── id (PK)
├── name
├── medical_form_url
├── logo_url
└── medical questions

User
├── id (PK)
├── name, email (unique)
├── password_hash
├── employer_id (FK) - null for agents
├── agent flag
├── client flag
└── activity logs (1-to-many)

Policy
├── id (PK)
├── employer_id (FK)
├── policy_no
├── start_date, end_date
├── status
└── notes

Agreement
├── id (PK)
├── employee_id (FK)
├── employer_id (FK)
├── agreement_template_id (FK)
├── signature (base64)
├── sent_at, signed_at
└── audit fields

MedicalForm
├── id (PK)
├── employment_id (FK)
├── form_data (JSONB)
├── signature (base64)
├── status (draft/sent/signed/rejected)
└── tracking timestamps

APIToken
├── id (PK)
├── name, email, company
├── token (hash)
└── employers (many-to-many)
```

### Key Relationships

**One Employee → Many Employments (Many Employers)**
```
Employee:1 ──── (*) Employment ──── (1) Employer
```
This is the core business relationship. A foreign worker can be employed by multiple employers simultaneously, with different:
- Employee number (emp_no)
- Phone number
- Email
- Insurance company
- Policy information

**One User → Many Activities**
```
User:1 ──── (*) Activity
```
Tracks all user actions for audit trail.

**One InsuranceCompany → Many Employments**
```
InsuranceCompany:1 ──── (*) Employment
```
Tracks which insurance company covers each employment.

**One Employer → Many Users**
```
Employer:1 ──---- (*) User
```
Employer staff members who can access employer web app.

## Database Strategy

### Schema Design

**Shared Tables (All Services Can Read/Write):**
- employees
- employers
- employments
- users
- insurance_companies
- agents
- policies
- api_tokens
- activity

**Service-Specific Tables:**
- Core API: api_calls, api_logs
- Medical Forms: medical_forms, form_responses
- Documents: agreements, agreement_templates, documents
- Admin: activity_logs, audit_events

### Indexing Strategy

```
-- High-traffic queries need indexes
CREATE INDEX idx_employees_passport ON employees(passport);
CREATE INDEX idx_employees_email ON employees(email);
CREATE INDEX idx_employments_employee_id ON employments(employee_id);
CREATE INDEX idx_employments_employer_id ON employments(employer_id);
CREATE INDEX idx_employments_status ON employments(status);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_employer_id ON users(employer_id);
CREATE INDEX idx_activity_user_id ON activity(user_id);
CREATE INDEX idx_activity_action ON activity(action);
```

### Migration Strategy

- Each service handles its own migrations
- Core API provides base schema via GORM AutoMigrate
- Changes coordinated through version control
- Zero-downtime migrations for production

## API Design

### RESTful Conventions

```
GET    /api/v1/{resource}              List with pagination
POST   /api/v1/{resource}              Create
GET    /api/v1/{resource}/{id}         Retrieve single
PUT    /api/v1/{resource}/{id}         Update full
PATCH  /api/v1/{resource}/{id}         Partial update
DELETE /api/v1/{resource}/{id}         Delete
```

### Response Format

**Success (200 OK):**
```json
{
  "data": { /* resource(s) */ },
  "pagination": {
    "page": 1,
    "limit": 20,
    "total": 100
  }
}
```

**Error (4xx/5xx):**
```json
{
  "error": "Error message",
  "code": "ERROR_CODE",
  "details": { /* optional */ }
}
```

### Authentication

**Token-based API Authentication:**
- API tokens for server-to-server integration
- JWT for user sessions (future)
- CORS configured for browser access

## UI Architecture

### Frontend Stack

**Core Technologies:**
- HTMX: Server-driven dynamic interactions
- Alpine.js: Lightweight client-side reactivity
- Bootstrap 5: Desktop UI framework
- Bulma: Mobile-responsive CSS framework
- Bootstrap Icons: Icon library

### Design Patterns

**Server-Rendered with Progressive Enhancement:**
1. Full page renders from server (HTML)
2. HTMX adds dynamic interactions (no page reload)
3. Alpine.js adds real-time client logic
4. Fallback to traditional forms if JS disabled

**Responsive Design:**
- Bootstrap 5 for desktop (lg screens and up)
- Bulma CSS for mobile/tablet optimization
- CSS media queries for breakpoints
- Touch-friendly interactions on mobile

### I18n Strategy

**Two-Language Support:**
- Hebrew (עברית) - Default language
- English - Fallback language
- RTL layout for Hebrew, LTR for English
- Database-driven translations
- Language selector in UI

## Security Architecture

### Authentication & Authorization

**User Types:**
1. **Agents** - Full system access, all employers
2. **Employer Staff** - Limited to their employer's data
3. **Employees** - Read-only access to their own data

**API Token Authorization:**
- Server-to-server integration
- Scoped to specific employers
- Rate limiting per token
- Audit trail of token usage

### Data Protection

**At Rest:**
- Passwords hashed with bcrypt
- Sensitive data encrypted in database
- Audit trail of changes

**In Transit:**
- HTTPS required (enforced in production)
- CORS configured for browser access
- CSRF tokens for form submissions

**Access Control:**
- Authorization checks in all handlers
- Database-level constraints
- Audit logging of access

## Deployment Architecture

### Local Development

**SQLite:**
- Simple file-based database
- No setup required
- Perfect for development

**Docker Compose:**
- PostgreSQL instance
- pgAdmin for database inspection
- Fully isolated environment

### Production Deployment

**Kamal Orchestration:**
- Docker containers per service
- Zero-downtime deployments
- Database migrations before deploy
- Automated health checks

**DigitalOcean Managed PostgreSQL:**
- Production database cluster
- Automated backups
- Failover support
- Monitoring included

**Reverse Proxy:**
- Nginx or Traefik
- Load balancing across services
- SSL/TLS termination
- Request routing

## Scaling Strategy

### Horizontal Scaling

Each service can scale independently:
- Core API: Multiple instances behind load balancer
- Agent Web: Multiple instances
- Employer Web: Multiple instances
- Medical Forms: Multiple instances
- Documents: Multiple instances

### Database Scaling

**Read Replicas:**
- Primary for writes
- Read replicas for queries
- Read-only endpoints for analytics

**Connection Pooling:**
- PgBouncer for connection management
- Shared pool across services
- Prevents connection exhaustion

### Caching Strategy

**Redis Cache (Future):**
- Session storage
- API response caching
- Rate limit counters
- Real-time notifications

## Monitoring & Observability

### Logging

**Structured Logging:**
- JSON formatted logs
- Centralized log aggregation
- Searchable by context

**Log Levels:**
- ERROR: Errors that need attention
- WARN: Warnings about degraded state
- INFO: Normal operational events
- DEBUG: Detailed debugging info

### Metrics

**Key Metrics:**
- Request latency (p50, p95, p99)
- Error rate by endpoint
- Database query performance
- Active connections
- Authentication failures

### Health Checks

**Service Health:**
```
GET /health
```

Returns:
- Service status
- Database connection status
- Dependency status
- Version info

## CI/CD Pipeline

**GitHub Actions:**
1. **Build Stage:**
   - Compile Go binaries
   - Run lint checks
   - Run unit tests

2. **Test Stage:**
   - Run integration tests
   - Database migration tests
   - API contract tests

3. **Deploy Stage:**
   - Build Docker images
   - Push to registry
   - Deploy with Kamal
   - Run smoke tests

## Development Workflow

### Local Development

1. Clone repository
2. Copy `.env.example` to `.env`
3. Run `docker-compose up` for PostgreSQL (optional)
4. Run `go run main.go` to start service
5. API available at `http://localhost:300X`

### Code Organization

**Per Service:**
```
service/
├── main.go           # Entry point
├── handlers/         # HTTP handlers
├── models/           # Local models (extend shared)
├── routes/           # Route definitions
├── middleware/       # Custom middleware
├── templates/        # HTML templates
├── static/          # CSS, JS, images
└── tests/           # Unit & integration tests
```

**Shared:**
```
shared/
├── models/          # Shared data models
├── db/             # Database layer
├── utils/          # Utility functions
└── constants/      # Application constants
```

## Migration Path from Rails

### Phase 1: Core API (Complete)
- Database schema
- Core models and relationships
- REST API endpoints
- Admin interface

### Phase 2: Agent Web App
- Migrate all agent features
- Rebuild UI with HTMX + Bootstrap
- Implement medical form workflows
- Policy management

### Phase 3: Employer Web App
- Migrate employer-facing features
- Build self-service portal
- Implement reporting

### Phase 4: Specialized Services
- Medical Forms service
- Documents/Agreements service
- Advanced automation workflows

## Success Metrics

**Performance:**
- API response time < 100ms (p95)
- Database query time < 50ms (p95)
- Page load time < 1 second
- 99.9% uptime

**Reliability:**
- Zero data loss
- Automated backups
- Complete audit trail
- Error tracking and alerting

**Developer Experience:**
- Quick local setup (< 5 minutes)
- Clear API documentation
- Comprehensive logging
- Easy testing and debugging

---

**Version:** 1.0  
**Last Updated:** 2026-11-29  
**Status:** Architecture Complete, Phase 1 In Progress
