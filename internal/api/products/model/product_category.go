package model

type ProductCategory struct {
	// gorm default model fields
	// gorm.Model
	ID   uint   `gorm:"primaryKey"`
	Code string `gorm:"uniqueIndex;not null"`
	Name string `gorm:"not null"`
}

func (v *ProductCategory) TableName() string {
	return "product_categories"
}
