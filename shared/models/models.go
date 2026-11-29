package models

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"time"
)

// User represents an application user (agent or employer staff)
type User struct {
	ID              uint           `gorm:"primaryKey"`
	Name            string
	Email           string `gorm:"uniqueIndex"`
	PhoneNo         sql.NullString
	ImageURL        sql.NullString
	EmployerID      *uint
	Employer        *Employer
	PasswordHash    string // Hashed password (bcrypt)
	Role            string // agent, employer_staff, employee, admin
	Agent           bool   // Legacy field, use Role instead
	Client          bool   // Legacy field, use Role instead
	IsActive        bool   `gorm:"default:true"`
	LastLoginAt     *time.Time
	LoginAttempts   int    `gorm:"default:0"`
	LockedUntil     *time.Time
	BlockedAt       *time.Time
	RedirectURL     sql.NullString
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Employee represents a foreign worker
type Employee struct {
	ID                      uint              `gorm:"primaryKey"`
	FirstName               string
	LastName                string
	Passport                string `gorm:"index"`
	UID                     sql.NullString    `gorm:"index"`
	KPNo                    sql.NullString
	Email                   sql.NullString    `gorm:"index"`
	PhoneNo                 sql.NullString
	BirthDate               *time.Time
	Gender                  sql.NullString
	Country                 sql.NullString
	Occupation              sql.NullString    `gorm:"index"`
	EnterDate               *time.Time
	Status                  sql.NullString
	BankName                sql.NullString
	BankNo                  sql.NullString
	BankAccountName         sql.NullString
	BankAccount             sql.NullString
	BankAddress             sql.NullString
	SwiftCode               sql.NullString
	ContactName             sql.NullString
	ContactUID              sql.NullString
	ContactRelation         sql.NullString
	ContactPhoneNo          sql.NullString
	Street                  sql.NullString
	HouseNo                 sql.NullString
	City                    sql.NullString
	Zip                     sql.NullString
	OldPassports            sql.NullString
	Signature               sql.NullString `gorm:"column:signiture"` // Note: DB has typo
	PassportPicture         sql.NullString
	VisaPicture             sql.NullString
	SkipMedicalForm         bool
	OfficeNotes             sql.NullString
	Token                   sql.NullString    `gorm:"index"`
	UpdateRequest           sql.NullString
	UpdateRequestAt         *time.Time
	UpdateRequestEmployerID *uint
	UpdateRequestID         *uint
	UpdateRequestKind       sql.NullString
	UpdateRequestByUserName sql.NullString
	UpdateRequestByUserID   *uint
	ImportID                *uint
	CreatedAt               time.Time
	UpdatedAt               time.Time

	// Relationships
	Employments []Employment
}

// Employer represents a company/employer
type Employer struct {
	ID            uint              `gorm:"primaryKey"`
	Name          string
	UID           sql.NullString    `gorm:"index"`
	Email         sql.NullString    `gorm:"index"`
	PhoneNo       sql.NullString
	Contact       sql.NullString
	Street        sql.NullString
	HouseNo       sql.NullString
	City          sql.NullString
	Country       sql.NullString
	Industry      sql.NullString
	AgentID       *uint
	Agent         *Agent
	Status        sql.NullString
	ClosedOn      *time.Time
	APIToken      sql.NullString    `gorm:"index"`
	AyalonDays    *int
	CancelDays    *int
	OfficeNotes   sql.NullString
	BulkRenewAt   *time.Time
	BulkRenewNote sql.NullString
	BulkRenewByID *uint
	ImportID      *uint
	CreatedAt     time.Time
	UpdatedAt     time.Time

	// Relationships
	Employments []Employment
	Users       []User
	Policies    []Policy
}

// Employment represents the relationship between Employee and Employer
type Employment struct {
	ID                     uint              `gorm:"primaryKey"`
	EmployeeID             uint
	Employee               *Employee
	EmployerID             uint
	Employer               *Employer
	EmployeeName           sql.NullString
	EmployerName           sql.NullString
	EmployeeNo             sql.NullString
	Department             sql.NullString
	StartDate              *time.Time
	EndDate                *time.Time
	ReqStartDate           *time.Time
	ReqEndDate             *time.Time
	ReqExtendedEndDate     *time.Time
	ReqCancelDate          *time.Time
	Status                 sql.NullString
	PolicyNo               sql.NullString
	InsuranceCompanyID     *uint
	InsuranceCompanyName   sql.NullString
	InsuranceCompany       *InsuranceCompany
	KPNo                   sql.NullString
	KPName                 sql.NullString
	Passport               sql.NullString
	Landing                bool
	AcceptedAt             *time.Time
	PendingAt              *time.Time
	PendingNote            sql.NullString
	RejectedAt             *time.Time
	RejectedReason         sql.NullString
	CancelRequestAt        *time.Time
	CancelledAt            *time.Time
	CancelledByUserName    sql.NullString
	CardRequestedAt        *time.Time
	CardApprovedAt         *time.Time
	SentExpirationSMSAt    *time.Time
	SentExpirationEmailAt  *time.Time
	SentKPSMSAt            *time.Time
	SentISureSMSAt         *time.Time
	ReqKPSMSAt             *time.Time
	ReqISureSMSAt          *time.Time
	ReqEmployeeNoChangeAt  *time.Time
	ReqRenewAt             *time.Time
	RenewCompany           sql.NullString
	RenewPolicyNote        sql.NullString
	RenewUserName          sql.NullString
	OpenPolicyNote         sql.NullString
	OfficeNotes            sql.NullString
	BMI                    *float64
	Token                  sql.NullString
	UpdateRequestAt        *time.Time
	UpdateRequestEmployerID *uint
	UpdateRequestID        *uint
	ImportID               *uint
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

// InsuranceCompany represents insurance providers
type InsuranceCompany struct {
	ID              uint              `gorm:"primaryKey"`
	Name            string
	MedicalFormURL  sql.NullString
	LogoURL         sql.NullString
	CreatedAt       time.Time
	UpdatedAt       time.Time

	// Relationships
	Employments []Employment
}

// Agent represents a sales/support agent
type Agent struct {
	ID        uint              `gorm:"primaryKey"`
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time

	// Relationships
	Employers []Employer
}

// Policy represents an insurance policy
type Policy struct {
	ID          uint              `gorm:"primaryKey"`
	EmployerID  uint
	Employer    *Employer
	PolicyNo    sql.NullString    `gorm:"index"`
	Status      sql.NullString
	StartDate   *time.Time
	EndDate     *time.Time
	Notes       sql.NullString
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// AgreementTemplate represents a document template
type AgreementTemplate struct {
	ID        uint
	Name      string
	Code      string `gorm:"index"`
	Language  string `gorm:"index"`
	Year      *int   `gorm:"index"`
	Body      string `gorm:"type:longtext"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Agreement represents a signed agreement
type Agreement struct {
	ID                   uint
	EmployeeID           uint
	Employee             *Employee
	EmployerID           uint
	Employer             *Employer
	AgreementTemplateID  uint
	AgreementTemplate    *AgreementTemplate
	Passport             sql.NullString `gorm:"index"`
	Signature            sql.NullString `gorm:"column:signiture"` // DB has typo
	SentAt               *time.Time
	SignedAt             *time.Time     `gorm:"index"`
	Removed              bool           `gorm:"index"`
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// MedicalForm represents a medical form for an employee
type MedicalForm struct {
	ID                uint
	EmployeeID        uint
	Employee          *Employee
	EmployerID        uint
	Employer          *Employer
	EmploymentID      uint
	Employment        *Employment
	InsuranceCompanyID uint
	Status            sql.NullString // draft, sent, signed, rejected
	PhoneNo           sql.NullString
	Signature         sql.NullString
	FormData          JSONB
	SentAt            *time.Time
	SignedAt          *time.Time
	RejectedAt        *time.Time
	RejectionReason   sql.NullString
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// JSONB for PostgreSQL JSONB type
type JSONB json.RawMessage

func (j JSONB) Value() (driver.Value, error) {
	return json.RawMessage(j), nil
}

func (j *JSONB) Scan(value interface{}) error {
	bytes, _ := value.([]byte)
	*j = JSONB(bytes)
	return nil
}

// APIToken represents an API authentication token
type APIToken struct {
	ID        uint
	Name      string
	Email     string
	PhoneNo   sql.NullString
	Company   string
	Token     string `gorm:"index"`
	CreatedAt time.Time
	UpdatedAt time.Time

	// Relationships
	Employers []Employer `gorm:"many2many:api_token_employers"`
}

// Activity represents a user action log
type Activity struct {
	ID        uint
	UserID    *uint
	UserName  sql.NullString    `gorm:"index"`
	Action    sql.NullString    `gorm:"index"`
	Message   sql.NullString
	JSON      sql.NullString `gorm:"type:longtext"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
