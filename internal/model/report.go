package model

import (
	"gorm.io/datatypes"
)

type Report struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	TenantID     uint           `gorm:"not null;index" json:"tenant_id"`
	DataSourceID uint           `gorm:"index" json:"data_source_id,omitempty"`
	Title        string         `gorm:"not null" json:"title"`
	Period       string         `json:"period"`
	Config       datatypes.JSON `json:"config"`
	Tenant       Tenant         `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
	DataSource   DataSource     `gorm:"foreignKey:DataSourceID" json:"data_source,omitempty"`
}
