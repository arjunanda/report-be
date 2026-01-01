package main

import (
	"fmt"
	"log"
	"os"

	"report-be/internal/handler"
	"report-be/internal/model"
	"report-be/internal/repository"
	"report-be/internal/service"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// DB Connection
	// In production, use environment variables
	dsn := "host=localhost user=admin_local password=admin112233 dbname=report_db port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		// Just log error but don't crash immediately for development if DB is not up yet
		// But for "Pair Programming", we should probably fail if we can't connect.
		// However, I'm not starting the DB in this turn, so I'll wrap it.
		log.Printf("failed to connect database: %v", err)
	}

	if db != nil {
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
	}

	// Repositories
	dataSourceRepo := repository.NewDataSourceRepository(db)
	tenantRepo := repository.NewTenantRepository(db)
	salesRepo := repository.NewSalesRecordRepository(db)
	reportRepo := repository.NewReportRepository(db)

	// Services
	parserService := service.NewParserService()
	ingestionService := service.NewIngestionService(salesRepo, parserService)
	pdfService := service.NewPDFService()
	reportService := service.NewReportService(reportRepo, salesRepo, pdfService)

	// Handler
	h := handler.NewHandler(dataSourceRepo, tenantRepo, ingestionService, reportService)

	// Router
	r := gin.Default()

	// CORS Configuration
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:5173", "http://localhost:5174"} // Allow Vite dev servers
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept"}
	r.Use(cors.New(config))

	// 8MB limit for multipart forms
	r.MaxMultipartMemory = 8 << 20

	v1 := r.Group("/api/v1")
	{
		v1.POST("/data-sources/upload", h.UploadDataSource)
		v1.POST("/tenants", h.CreateTenant)
		v1.POST("/reports", h.CreateReport)
		v1.GET("/reports", h.GetReports)
		v1.GET("/reports/:id", h.GetReport)
		v1.GET("/reports/:id/pdf", h.GetReportPDF)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := fmt.Sprintf(":%s", port)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
