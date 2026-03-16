package service

import (
	"context"

	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products"
	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products/model"
)

type CategoryService struct {
	repo CategoryRepository
}

func NewCategoryService(r CategoryRepository) *CategoryService {
	return &CategoryService{
		repo: r,
	}
}

type CategoryRepository interface {
	GetAllCategories(ctx context.Context) ([]model.ProductCategory, error)
	CreateCategory(ctx context.Context, code string, name string) error
}

// GetAllCategories retrieves all product categories and maps them to the response format.
func (s *CategoryService) GetAllCategories(ctx context.Context) (*products.CategoriesResponse, error) {
	categories, err := s.repo.GetAllCategories(ctx)
	if err != nil {
		return nil, err
	}

	// Map response
	res := make([]products.ProductCategory, 0, len(categories))
	for _, category := range categories {
		res = append(res, products.ProductCategory{
			Code: category.Code,
			Name: category.Name,
		})
	}

	return &products.CategoriesResponse{
		Categories: res,
	}, nil
}

// CreateCategory creates a new product category with the given code and name.
func (s *CategoryService) CreateCategory(ctx context.Context, code string, name string) error {
	return s.repo.CreateCategory(ctx, code, name)
}
