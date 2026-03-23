package service_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products"
	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products/model"
	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products/service"
	"github.com/stretchr/testify/assert"
)

type categoryRepositoryMock struct {
	fail bool
}

func (m *categoryRepositoryMock) GetAllCategories(ctx context.Context) ([]model.ProductCategory, error) {
	if m.fail {
		return nil, fmt.Errorf("failed to get all categories")
	}
	return []model.ProductCategory{
		{Code: "CAT001", Name: "Shoes"},
	}, nil
}

func (m *categoryRepositoryMock) CreateCategory(ctx context.Context, code string, name string) error {
	if m.fail {
		return fmt.Errorf("failed to create category")
	}
	return nil
}

func TestCategoryService_CreateCategory(t *testing.T) {
	// Named input parameters for target function.
	type args struct {
		code string
		name string
	}

	tests := []struct {
		name string // description of this test case
		r    service.CategoryRepository
		args
		wantErr bool
	}{
		{
			name: "[NEGATIVE] should return error when failed to create category",
			r:    &categoryRepositoryMock{fail: true},
			args: args{
				code: "CAT001",
				name: "Shoes",
			},
			wantErr: true,
		},
		{
			name: "should create category successfully",
			r:    &categoryRepositoryMock{},
			args: args{
				code: "CAT001",
				name: "Shoes",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := service.NewCategoryService(tt.r)
			gotErr := s.CreateCategory(context.Background(), tt.code, tt.name)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("CreateCategory() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("CreateCategory() succeeded unexpectedly")
			}
		})
	}
}

func TestCategoryService_GetAllCategories(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		r       service.CategoryRepository
		want    *products.CategoriesResponse
		wantErr bool
	}{
		{
			name:    "[NEGATIVE] should return error when failed to get all categories",
			r:       &categoryRepositoryMock{fail: true},
			wantErr: true,
		},
		{
			name: "should return all categories successfully",
			r:    &categoryRepositoryMock{},
			want: &products.CategoriesResponse{
				Categories: []products.ProductCategory{
					{Code: "CAT001", Name: "Shoes"},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := service.NewCategoryService(tt.r)
			got, gotErr := s.GetAllCategories(context.Background())
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("GetAllCategories() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("GetAllCategories() succeeded unexpectedly")
			}
			
			assert.Equal(t, tt.want, got, "GetAllCategories() = %v, want %v", got, tt.want)
		})
	}
}
