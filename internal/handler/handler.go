package handler

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"report-be/internal/model"
	"report-be/internal/repository"
	"report-be/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	dataSourceRepo repository.DataSourceRepository
	tenantRepo     repository.TenantRepository
	ingestion      *service.IngestionService
	reportService  *service.ReportService
}

func NewHandler(
	dataSourceRepo repository.DataSourceRepository,
	tenantRepo repository.TenantRepository,
	ingestion *service.IngestionService,
	reportService *service.ReportService,
) *Handler {
	return &Handler{
		dataSourceRepo: dataSourceRepo,
		tenantRepo:     tenantRepo,
		ingestion:      ingestion,
		reportService:  reportService,
	}
}

func (h *Handler) UploadDataSource(c *gin.Context) {
	// Handle file upload
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	// Save file
	uploadDir := "./uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create upload directory"})
		return
	}

	filePath := filepath.Join(uploadDir, fmt.Sprintf("%d_%s", time.Now().Unix(), file.Filename))
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	// Create DataSource record — require tenant_id in the multipart form
	tenantIDStr := c.PostForm("tenant_id")
	if tenantIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id is required"})
		return
	}
	tenantID, err := strconv.ParseUint(tenantIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid tenant_id"})
		return
	}

	dataSource := model.DataSource{
		TenantID: uint(tenantID),
		FileName: file.Filename,
		FilePath: filePath,
	}

	if err := h.dataSourceRepo.Create(&dataSource); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create data source record"})
		return
	}

	// Process file asynchronously
	go func() {
		if err := h.ingestion.ProcessAndStore(filePath, dataSource.ID); err != nil {
			fmt.Printf("Error processing file %s: %v\n", filePath, err)
		}
	}()

	c.JSON(http.StatusAccepted, gin.H{"message": "File uploaded and processing started", "data_source_id": dataSource.ID})
}

func (h *Handler) CreateTenant(c *gin.Context) {
	var tenant model.Tenant
	if err := c.ShouldBindJSON(&tenant); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Basic validation
	tenant.Name = strings.TrimSpace(tenant.Name)
	if tenant.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	// Ignore any provided ID to avoid duplicate primary key issues
	tenant.ID = 0

	// Check if a tenant with the same name already exists
	if existing, err := h.tenantRepo.FindByName(tenant.Name); err == nil && existing != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "tenant already exists"})
		return
	} else if err != nil && err != gorm.ErrRecordNotFound {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to check existing tenant: %v", err)})
		return
	}

	if err := h.tenantRepo.Create(&tenant); err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			c.JSON(http.StatusConflict, gin.H{"error": "duplicate tenant id or key"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to create tenant: %v", err)})
		return
	}

	c.JSON(http.StatusCreated, tenant)
}

func (h *Handler) CreateReport(c *gin.Context) {
	var report model.Report
	if err := c.ShouldBindJSON(&report); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.reportService.CreateReport(&report); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to save report: %v", err)})
		return
	}

	c.JSON(http.StatusCreated, report)
}

func (h *Handler) GetReport(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	report, aggregation, err := h.reportService.GetReportAggregation(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"report": report,
		"data":   aggregation,
	})
}

func (h *Handler) GetReports(c *gin.Context) {
	reports, err := h.reportService.GetReports()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch reports"})
		return
	}
	c.JSON(http.StatusOK, reports)
}

func (h *Handler) GetReportPDF(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	pdfBytes, filename, err := h.reportService.GenerateReportPDF(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate PDF"})
		return
	}

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}
