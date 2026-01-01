package main

import (
	"log"

	"report-be/internal/model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// DB Connection
	dsn := "host=localhost user=admin_local password=admin112233 dbname=report_db port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	log.Println("Running migrations...")

	// AutoMigrate
	err = db.AutoMigrate(
		&model.Tenant{},
		&model.User{},
		&model.DataSource{},
		&model.SalesRecord{},
		&model.Report{},
	)
	if err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	log.Println("Migration completed successfully.")
}
