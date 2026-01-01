package model

import (
	"time"

	"gorm.io/datatypes"
)

type SalesRecord struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	DataSourceID uint           `gorm:"not null;index" json:"data_source_id"`
	RawData      datatypes.JSON `json:"raw_data"`
	SaleDate     time.Time      `gorm:"index" json:"sale_date"`
	TotalAmount  float64        `gorm:"index" json:"total_amount"`
	DataSource   DataSource     `gorm:"foreignKey:DataSourceID" json:"-"`
}
