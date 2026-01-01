package repository

import (
	"report-be/internal/model"

	"gorm.io/gorm"
)

type ReportRepository interface {
	Create(report *model.Report) error
	FindByID(id uint) (*model.Report, error)
	FindAll() ([]model.Report, error)
}

type reportRepository struct {
	db *gorm.DB
}

func NewReportRepository(db *gorm.DB) ReportRepository {
	return &reportRepository{db: db}
}

func (r *reportRepository) Create(report *model.Report) error {
	return r.db.Create(report).Error
}

func (r *reportRepository) FindByID(id uint) (*model.Report, error) {
	var report model.Report
	if err := r.db.Preload("DataSource").First(&report, id).Error; err != nil {
		return nil, err
	}
	return &report, nil
}

func (r *reportRepository) FindAll() ([]model.Report, error) {
	var reports []model.Report
	if err := r.db.Preload("DataSource").Order("id desc").Find(&reports).Error; err != nil {
		return nil, err
	}
	return reports, nil
}
