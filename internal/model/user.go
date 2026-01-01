package model

type User struct {
	ID           uint   `gorm:"primaryKey" json:"id"`
	TenantID     uint   `gorm:"not null;index" json:"tenant_id"`
	Email        string `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash string `gorm:"not null" json:"-"`
	FullName     string `json:"full_name"`
	Tenant       Tenant `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
}
