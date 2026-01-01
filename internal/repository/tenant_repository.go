package repository

import (
	"report-be/internal/model"

	"gorm.io/gorm"
)

type TenantRepository interface {
	Create(tenant *model.Tenant) error
	FindByID(id uint) (*model.Tenant, error)
	FindByName(name string) (*model.Tenant, error)
	FindAll() ([]model.Tenant, error)
}

type tenantRepository struct {
	db *gorm.DB
}

func NewTenantRepository(db *gorm.DB) TenantRepository {
	return &tenantRepository{db: db}
}

func (r *tenantRepository) Create(tenant *model.Tenant) error {
	return r.db.Create(tenant).Error
}

func (r *tenantRepository) FindByID(id uint) (*model.Tenant, error) {
	var t model.Tenant
	if err := r.db.First(&t, id).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *tenantRepository) FindByName(name string) (*model.Tenant, error) {
	var t model.Tenant
	if err := r.db.Where("name = ?", name).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *tenantRepository) FindAll() ([]model.Tenant, error) {
	var tenants []model.Tenant
	if err := r.db.Order("id desc").Find(&tenants).Error; err != nil {
		return nil, err
	}
	return tenants, nil
}
