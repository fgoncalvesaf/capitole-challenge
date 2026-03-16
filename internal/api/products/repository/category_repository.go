package repository

import (
	"context"

	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products/model"
	"gorm.io/gorm"
)

type CategoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{
		db: db,
	}
}

// GetAllCategories retrieves all product categories from the database.
func (r *CategoryRepository) GetAllCategories(ctx context.Context) ([]model.ProductCategory, error) {
	var categories []model.ProductCategory
	if err := r.db.WithContext(ctx).Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

// CreateCategory creates a new product category in the database with the given code and name.
func (r *CategoryRepository) CreateCategory(ctx context.Context, code string, name string) error {
	if err := r.db.WithContext(ctx).Create(&model.ProductCategory{Code: code, Name: name}).Error; err != nil {
		return err
	}

	return nil
}
