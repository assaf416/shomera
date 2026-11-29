package db

import (
	"fmt"
	"log"
	"os"
	"perla/shared/models"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// InitDB initializes database connection based on environment
func InitDB() error {
	var dialector gorm.Dialector
	var err error

	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	switch env {
	case "production":
		dialector = postgres.Open(getPostgresConnectionString())
	default:
		// SQLite for development/testing
		dbPath := os.Getenv("SQLITE_PATH")
		if dbPath == "" {
			dbPath = "./perla.db"
		}
		dialector = sqlite.Open(dbPath)
	}

	var logLevel logger.LogLevel
	if os.Getenv("LOG_LEVEL") == "debug" {
		logLevel = logger.Info
	} else {
		logLevel = logger.Error
	}

	DB, err = gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})

	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Printf("✓ Connected to %s database", env)
	return nil
}

func getPostgresConnectionString() string {
	user := os.Getenv("POSTGRES_USER")
	if user == "" {
		user = "postgres"
	}

	password := os.Getenv("POSTGRES_PASSWORD")
	host := os.Getenv("POSTGRES_HOST")
	if host == "" {
		host = "localhost"
	}

	port := os.Getenv("POSTGRES_PORT")
	if port == "" {
		port = "5432"
	}

	dbname := os.Getenv("POSTGRES_DB")
	if dbname == "" {
		dbname = "perla_v2"
	}

	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, user, password, dbname, port)
}

// Migrate runs all model migrations
func Migrate() error {
	return DB.AutoMigrate(
		&models.User{},
		&models.Employee{},
		&models.Employer{},
		&models.Employment{},
		&models.InsuranceCompany{},
		&models.Agent{},
		&models.Policy{},
		&models.AgreementTemplate{},
		&models.Agreement{},
		&models.MedicalForm{},
		&models.APIToken{},
		&models.Activity{},
	)
}

// Close closes the database connection
func Close() error {
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// GetDB returns the database instance
func GetDB() *gorm.DB {
	return DB
}
