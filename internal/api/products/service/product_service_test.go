package service

import (
	"context"
	"errors"
	"testing"

	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products"
	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products/model"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

type productRepositoryMock struct {
	fail bool
}

func (m *productRepositoryMock) GetAllProducts(ctx context.Context, offset int, limit int, categoryCode string, priceLimit float64) ([]model.Product, int64, error) {
	if m.fail {
		return nil, 0, errors.New("failed to get all products")
	}
	return []model.Product{
		{
			Code:  "PROD001",
			Price: decimal.NewFromFloat(100.0),
			Category: model.ProductCategory{
				Code: "CAT001",
				Name: "Shoes",
			},
		},
		{
			Code:  "PROD002",
			Price: decimal.NewFromFloat(150.0),
			Category: model.ProductCategory{
				Code: "CAT002",
				Name: "Clothing",
			},
		},
		{
			Code:  "PROD003",
			Price: decimal.NewFromFloat(200.0),
			Category: model.ProductCategory{
				Code: "CAT003",
				Name: "Accessories",
			},
		},
	}, 3, nil
}

func (m *productRepositoryMock) GetProductByCode(ctx context.Context, code string) (*model.Product, error) {
	if m.fail {
		return nil, errors.New("failed to get product by code")
	}
	return &model.Product{}, nil
}

func Test_buildLink(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		path   string
		offset int
		limit  int
		want   string
	}{
		{
			name:   "should build link with no filters",
			path: "/catalog",
			offset: 10,
			limit:	20,
			want:   "/catalog?offset=10&limit=20",
		},
		{
			name:   "should build link with existing query parameters",
			path: "/catalog?category=CAT001",
			offset: 10,
			limit:	20,
			want:   "/catalog?category=CAT001&offset=10&limit=20",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildLink(tt.path, tt.offset, tt.limit)
			assert.Equal(t, tt.want, got, "buildLink() = %v, want %v", got, tt.want)
		})
	}
}

func TestProductService_GetAllProducts(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		r ProductRepository
		// Named input parameters for target function.
		offset       int
		limit        int
		categoryCode string
		priceLimit   float64
		want         *products.ProductsSummaryResponse
		wantErr      bool
	}{
		{
			name: "[NEGATIVE] should return error when failed to get all products",
			r: &productRepositoryMock{
				fail: true,
			},
			wantErr: true,
		},
		{
			name: "should return all products and pagination data",
			r: &productRepositoryMock{},
			offset: 0,
			limit: 3,
			want: &products.ProductsSummaryResponse{
				Products: []products.ProductSummary{
					{
						Code:  "PROD001",
						Price: decimal.NewFromFloat(100.0).InexactFloat64(),
						Category: products.ProductCategory{
							Code: "CAT001",
							Name: "Shoes",
						},
					},
					{
						Code:  "PROD002",
						Price: decimal.NewFromFloat(150.0).InexactFloat64(),
						Category: products.ProductCategory{
							Code: "CAT002",
							Name: "Clothing",
						},
					},
					{
						Code:  "PROD003",
						Price: decimal.NewFromFloat(200.0).InexactFloat64(),
						Category: products.ProductCategory{
							Code: "CAT003",
							Name: "Accessories",
						},
					},
				},
				Meta: &products.PageMeta{
					Offset: 0,
					Limit: 3,
					Total: 3,
				},
				Links: &products.PageLinks{
					Self: "/catalog?offset=0&limit=3",
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewProductService(tt.r)
			got, gotErr := s.GetAllProducts(context.Background(), tt.offset, tt.limit, tt.categoryCode, tt.priceLimit)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("GetAllProducts() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("GetAllProducts() succeeded unexpectedly")
			}
			
			assert.Equal(t, tt.want, got, "GetAllProducts() = %v, want %v", got, tt.want)
		})
	}
}
