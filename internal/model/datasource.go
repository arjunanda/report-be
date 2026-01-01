package model

import (
	"gorm.io/datatypes"
)

type DataSource struct {
	ID                uint           `gorm:"primaryKey" json:"id"`
	TenantID          uint           `gorm:"not null;index" json:"tenant_id"`
	FileName          string         `gorm:"not null" json:"file_name"`
	FilePath          string         `gorm:"not null" json:"file_path"`
	ColumnDefinitions datatypes.JSON `json:"column_definitions"` // Stores metadata about columns
	RowCount          int64          `json:"row_count"`
	Tenant            Tenant         `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
}
