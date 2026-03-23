package service

import (
	"context"
	"fmt"

	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products"
	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products/model"
)

const (
	basePath = "/catalog"
)

type ProductRepository interface {
	GetAllProducts(ctx context.Context, offset int, limit int, categoryCode string, priceLimit float64) ([]model.Product, int64, error)
	GetProductByCode(ctx context.Context, code string) (*model.Product, error)
}

type ProductService struct {
	repo ProductRepository
}

func NewProductService(r ProductRepository) *ProductService {
	return &ProductService{
		repo: r,
	}
}

// GetAllProducts retrieves all products from the repository, applies pagination and filtering, and maps them to the summary response format.
func (s *ProductService) GetAllProducts(ctx context.Context, offset int, limit int, categoryCode string, priceLimit float64) (*products.ProductsSummaryResponse, error) {
	prod, totalElements, err := s.repo.GetAllProducts(ctx, offset, limit, categoryCode, priceLimit)
	if err != nil {
		return nil, err
	}

	qty := len(prod)

	// Map response
	res := make([]products.ProductSummary, 0, qty)
	for _, p := range prod {
		product := products.ProductSummary{
			Code:  p.Code,
			Price: p.Price.InexactFloat64(),
			Category: products.ProductCategory{
				Code: p.Category.Code,
				Name: p.Category.Name,
			},
		}
		res = append(res, product)
	}

	links := &products.PageLinks{}

	hasNext := int64(offset+qty) < totalElements
	hasPrev := offset > 0

	// build base path with filters
	// url path builder should be used if this logic gets more complex, but for this is simple enough for this test
	path := basePath
	if categoryCode != "" {
		path += fmt.Sprintf("?category=%s", categoryCode)
	}

	if priceLimit > 0 {
		if categoryCode != "" {
			path += fmt.Sprintf("&priceLimit=%.2f", priceLimit)
		} else {
			path += fmt.Sprintf("?priceLimit=%.2f", priceLimit)
		}
	}

	// build pagination links
	if hasNext {
		links.Next = buildLink(path, offset+qty, limit)
	}
	if hasPrev {
		links.Prev = buildLink(path, offset-qty, limit)
	}
	links.Self = buildLink(path, offset, limit)

	return &products.ProductsSummaryResponse{
		Products: res,
		Meta: &products.PageMeta{
			Offset: offset,
			Limit:  limit,
			Total:  totalElements,
		},
		Links: links,
	}, nil
}

// pagination logic is simple enough to be implemented in the handler for this single endpoint, 
// but if it gets more complex it should be moved to a separate pagination package 
// or in a middleware that parses the pagination params and adds them to the context for the service to use
func buildLink(path string, offset int, limit int) string {
	// no filters applied, use base path
	if path == basePath {
		return fmt.Sprintf("%s?offset=%d&limit=%d", basePath, offset, limit)
	}

	// filters applied, append pagination params to the existing path
	return fmt.Sprintf("%s&offset=%d&limit=%d", path, offset, limit)
}

// GetProductByCode retrieves a product by its code and maps it to the detailed response format.
func (s *ProductService) GetProductByCode(ctx context.Context, code string) (*products.ProductDetails, error) {
	product, err := s.repo.GetProductByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	variants := make([]products.ProductVariant, 0, len(product.Variants))
	for _, v := range product.Variants {

		// variants without specific price should inherit the price from the product
		price := product.Price
		if v.Price.IsPositive() {
			price = v.Price
		}

		variant := products.ProductVariant{
			Name:  v.Name,
			SKU:   v.SKU,
			Price: price.InexactFloat64(),
		}
		variants = append(variants, variant)
	}

	return &products.ProductDetails{
		Code:  product.Code,
		Price: product.Price.InexactFloat64(),
		Variants: variants,
		Category: products.ProductCategory{
			Code: product.Category.Code,
			Name: product.Category.Name,
		},
	}, nil
}
