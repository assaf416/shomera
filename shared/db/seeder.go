package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"perla/shared/models"
	"time"
)

// SeedData represents the structure of the export JSON
type SeedData struct {
	ExportedAt string         `json:"exported_at"`
	Users      []UserJSON     `json:"users"`
	Employees  []EmployeeJSON `json:"employees"`
	Employers  []EmployerJSON `json:"employers"`
	Employments []EmploymentJSON `json:"employments"`
	InsuranceCompanies []InsuranceCompanyJSON `json:"insurance_companies"`
	Agents []AgentJSON `json:"agents"`
}

type UserJSON struct {
	ID         int         `json:"id"`
	Name       string      `json:"name"`
	Email      string      `json:"email"`
	PhoneNo    interface{} `json:"phone_no"`
	ImageURL   interface{} `json:"image_url"`
	EmployerID int         `json:"employer_id"`
	Agent      bool        `json:"agent"`
	Client     bool        `json:"client"`
	BlockedAt  interface{} `json:"blocked_at"`
	CreatedAt  string      `json:"created_at"`
	UpdatedAt  string      `json:"updated_at"`
}

type EmployeeJSON struct {
	ID            int         `json:"id"`
	FirstName     string      `json:"first_name"`
	LastName      string      `json:"last_name"`
	Passport      string      `json:"passport"`
	Email         interface{} `json:"email"`
	PhoneNo       interface{} `json:"phone_no"`
	BirthDate     interface{} `json:"birth_date"`
	Gender        interface{} `json:"gender"`
	Country       interface{} `json:"country"`
	Occupation    interface{} `json:"occupation"`
	EnterDate     interface{} `json:"enter_date"`
	Status        interface{} `json:"status"`
	CreatedAt     string      `json:"created_at"`
	UpdatedAt     string      `json:"updated_at"`
}

type EmployerJSON struct {
	ID         int         `json:"id"`
	Name       string      `json:"name"`
	UID        interface{} `json:"uid"`
	Email      interface{} `json:"email"`
	PhoneNo    interface{} `json:"phone_no"`
	Contact    interface{} `json:"contact"`
	Street     interface{} `json:"street"`
	HouseNo    interface{} `json:"house_no"`
	City       interface{} `json:"city"`
	Country    interface{} `json:"country"`
	Industry   interface{} `json:"industry"`
	AgentID    interface{} `json:"agent_id"`
	Status     interface{} `json:"status"`
	ClosedOn   interface{} `json:"closed_on"`
	CreatedAt  string      `json:"created_at"`
	UpdatedAt  string      `json:"updated_at"`
}

type EmploymentJSON struct {
	ID                 int         `json:"id"`
	EmployeeID         int         `json:"employee_id"`
	EmployerID         int         `json:"employer_id"`
	EmployeeNo         interface{} `json:"employee_no"`
	EmployeeName       interface{} `json:"employee_name"`
	EmployerName       interface{} `json:"employer_name"`
	Department         interface{} `json:"department"`
	StartDate          interface{} `json:"start_date"`
	EndDate            interface{} `json:"end_date"`
	Status             interface{} `json:"status"`
	PolicyNo           interface{} `json:"policy_no"`
	InsuranceCompanyID interface{} `json:"insurance_company_id"`
	CreatedAt          string      `json:"created_at"`
	UpdatedAt          string      `json:"updated_at"`
}

type InsuranceCompanyJSON struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	MedicalFormURL interface{} `json:"medical_form_url"`
	LogoURL        interface{} `json:"logo_url"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

type AgentJSON struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// SeedFromJSON loads seed data from JSON file
func SeedFromJSON(filePath string) error {
	log.Printf("Loading seed data from %s", filePath)

	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read seed file: %w", err)
	}

	var seedData SeedData
	if err := json.Unmarshal(data, &seedData); err != nil {
		return fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Seed in order of dependencies
	if err := seedAgents(seedData.Agents); err != nil {
		return err
	}

	if err := seedInsuranceCompanies(seedData.InsuranceCompanies); err != nil {
		return err
	}

	if err := seedEmployers(seedData.Employers); err != nil {
		return err
	}

	if err := seedEmployees(seedData.Employees); err != nil {
		return err
	}

	if err := seedEmployments(seedData.Employments); err != nil {
		return err
	}

	if err := seedUsers(seedData.Users); err != nil {
		return err
	}

	log.Println("✓ Seed data loaded successfully")
	return nil
}

func seedAgents(agents []AgentJSON) error {
	if len(agents) == 0 {
		log.Println("  No agents to seed")
		return nil
	}

	for _, a := range agents {
		agent := models.Agent{
			ID:   uint(a.ID),
			Name: a.Name,
		}
		if err := DB.FirstOrCreate(&agent, models.Agent{ID: uint(a.ID)}).Error; err != nil {
			return fmt.Errorf("failed to seed agent %d: %w", a.ID, err)
		}
	}
	log.Printf("  ✓ Seeded %d agents", len(agents))
	return nil
}

func seedInsuranceCompanies(companies []InsuranceCompanyJSON) error {
	if len(companies) == 0 {
		log.Println("  No insurance companies to seed")
		return nil
	}

	for _, c := range companies {
		ic := models.InsuranceCompany{
			ID:   uint(c.ID),
			Name: c.Name,
		}
		if err := DB.FirstOrCreate(&ic, models.InsuranceCompany{ID: uint(c.ID)}).Error; err != nil {
			return fmt.Errorf("failed to seed insurance company %d: %w", c.ID, err)
		}
	}
	log.Printf("  ✓ Seeded %d insurance companies", len(companies))
	return nil
}

func seedEmployers(employers []EmployerJSON) error {
	if len(employers) == 0 {
		log.Println("  No employers to seed")
		return nil
	}

	for _, e := range employers {
		employer := models.Employer{
			ID:     uint(e.ID),
			Name:   e.Name,
			Status: nullableString(e.Status),
			City:   nullableString(e.City),
		}
		if err := DB.FirstOrCreate(&employer, models.Employer{ID: uint(e.ID)}).Error; err != nil {
			return fmt.Errorf("failed to seed employer %d: %w", e.ID, err)
		}
	}
	log.Printf("  ✓ Seeded %d employers", len(employers))
	return nil
}

func seedEmployees(employees []EmployeeJSON) error {
	if len(employees) == 0 {
		log.Println("  No employees to seed")
		return nil
	}

	for _, e := range employees {
		employee := models.Employee{
			ID:        uint(e.ID),
			FirstName: e.FirstName,
			LastName:  e.LastName,
			Passport:  e.Passport,
			Email:     nullableString(e.Email),
			PhoneNo:   nullableString(e.PhoneNo),
			Gender:    nullableString(e.Gender),
			Country:   nullableString(e.Country),
			Status:    nullableString(e.Status),
		}
		if err := DB.FirstOrCreate(&employee, models.Employee{ID: uint(e.ID)}).Error; err != nil {
			return fmt.Errorf("failed to seed employee %d: %w", e.ID, err)
		}
	}
	log.Printf("  ✓ Seeded %d employees", len(employees))
	return nil
}

func seedEmployments(employments []EmploymentJSON) error {
	if len(employments) == 0 {
		log.Println("  No employments to seed")
		return nil
	}

	for _, e := range employments {
		employment := models.Employment{
			ID:         uint(e.ID),
			EmployeeID: uint(e.EmployeeID),
			EmployerID: uint(e.EmployerID),
			EmployeeNo: nullableString(e.EmployeeNo),
			Status:     nullableString(e.Status),
		}
		if err := DB.FirstOrCreate(&employment, models.Employment{ID: uint(e.ID)}).Error; err != nil {
			return fmt.Errorf("failed to seed employment %d: %w", e.ID, err)
		}
	}
	log.Printf("  ✓ Seeded %d employments", len(employments))
	return nil
}

func seedUsers(users []UserJSON) error {
	if len(users) == 0 {
		log.Println("  No users to seed")
		return nil
	}

	for _, u := range users {
		employerID := uint(u.EmployerID)
		user := models.User{
			ID:         uint(u.ID),
			Name:       u.Name,
			Email:      u.Email,
			EmployerID: &employerID,
			Agent:      u.Agent,
			Client:     u.Client,
		}
		if err := DB.FirstOrCreate(&user, models.User{ID: uint(u.ID)}).Error; err != nil {
			return fmt.Errorf("failed to seed user %d: %w", u.ID, err)
		}
	}
	log.Printf("  ✓ Seeded %d users", len(users))
	return nil
}

func nullableString(v interface{}) sql.NullString {
	if v == nil {
		return sql.NullString{Valid: false}
	}

	str, ok := v.(string)
	if !ok {
		return sql.NullString{Valid: false}
	}

	if str == "" {
		return sql.NullString{Valid: false}
	}

	return sql.NullString{String: str, Valid: true}
}

func parseDateTime(dateStr interface{}) *time.Time {
	if dateStr == nil {
		return nil
	}

	str, ok := dateStr.(string)
	if !ok {
		return nil
	}

	t, err := time.Parse(time.RFC3339, str)
	if err != nil {
		return nil
	}

	return &t
}
