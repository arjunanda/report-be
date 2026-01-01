package repository

import (
	"report-be/internal/model"

	"gorm.io/gorm"
)

type DataSourceRepository interface {
	Create(dataSource *model.DataSource) error
	FindByID(id uint) (*model.DataSource, error)
}

type dataSourceRepository struct {
	db *gorm.DB
}

func NewDataSourceRepository(db *gorm.DB) DataSourceRepository {
	return &dataSourceRepository{db: db}
}

func (r *dataSourceRepository) Create(dataSource *model.DataSource) error {
	return r.db.Create(dataSource).Error
}

func (r *dataSourceRepository) FindByID(id uint) (*model.DataSource, error) {
	var ds model.DataSource
	if err := r.db.First(&ds, id).Error; err != nil {
		return nil, err
	}
	return &ds, nil
}
