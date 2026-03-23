package repository

import (
	"context"

	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products/model"
	"gorm.io/gorm"
)

// ProductsRespository provides methods to interact with the products data in the database.
type ProductsRepository struct {
	db *gorm.DB
}

// NewProductsRepository creates a new concrete instance of ProductsRepository with the given database connection.
func NewProductsRepository(db *gorm.DB) *ProductsRepository {
	return &ProductsRepository{
		db: db,
	}
}

// GetAllProducts retrieves all products from the database.
func (r *ProductsRepository) GetAllProducts(ctx context.Context, offset int, limit int, categoryCode string, priceLimit float64) ([]model.Product, int64, error) {
    var products []model.Product
    var totalElements int64
    
    // init query with context and model
    db := r.db.WithContext(ctx).Model(&model.Product{})

    // price filter
    if priceLimit > 0 {
        db = db.Where("price < ?", priceLimit)
    }

    // category filter
    if categoryCode != "" {
        db = db.Joins("Category").Where("\"Category\".code = ?", categoryCode)
    }

    // count before pagination filters
    if err := db.Count(&totalElements).Error; err != nil {
        return nil, 0, err
    }

    // preloads and final query with pagination
    err := db.Preload("Variants").
        Preload("Category").
        Offset(offset).
        Limit(limit).
      	Order("products.id ASC").
        Find(&products).Error
    if err != nil {
        return nil, 0, err
    }

    return products, totalElements, nil
}

// GetProductByCode retrieves a product by its code from the database, including its category and variants.
func (r *ProductsRepository) GetProductByCode(ctx context.Context, code string) (*model.Product, error) {
	var product model.Product
	if err := r.db.WithContext(ctx).Preload("Category").Preload("Variants").Where("code = ?", code).First(&product).Error; err != nil {
		return nil, err
	}
	return &product, nil
}
