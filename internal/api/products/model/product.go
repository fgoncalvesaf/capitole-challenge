package model

import (
	"github.com/shopspring/decimal"
)

// Product represents a product in the catalog.
// It includes a unique code and a price.
type Product struct {
	// gorm default model fields
	// gorm.Model
	ID         uint            `gorm:"primaryKey"`
	Code       string          `gorm:"uniqueIndex;not null"`
	Price      decimal.Decimal `gorm:"type:decimal(10,2);not null"`
	Variants   []Variant       `gorm:"foreignKey:ProductID"`
	CategoryID uint
	Category   ProductCategory `gorm:"foreignKey:CategoryID"`
}

func (p *Product) TableName() string {
	return "products"
}
