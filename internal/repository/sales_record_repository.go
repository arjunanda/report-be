package repository

import (
	"report-be/internal/model"

	"gorm.io/gorm"
)

type SalesRecordAggregation struct {
	TotalSales float64 `json:"total_sales"`
	Count      int64   `json:"count"`
}

type SalesRecordRepository interface {
	CreateBatch(records []model.SalesRecord, batchSize int) error
	AggregateByDataSourceID(dataSourceID uint) (*SalesRecordAggregation, error)
}

type salesRecordRepository struct {
	db *gorm.DB
}

func NewSalesRecordRepository(db *gorm.DB) SalesRecordRepository {
	return &salesRecordRepository{db: db}
}

func (r *salesRecordRepository) CreateBatch(records []model.SalesRecord, batchSize int) error {
	return r.db.CreateInBatches(records, batchSize).Error
}

func (r *salesRecordRepository) AggregateByDataSourceID(dataSourceID uint) (*SalesRecordAggregation, error) {
	var result SalesRecordAggregation
	err := r.db.Model(&model.SalesRecord{}).
		Where("data_source_id = ?", dataSourceID).
		Select("COALESCE(SUM(total_amount), 0) as total_sales, COUNT(*) as count").
		Scan(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}
