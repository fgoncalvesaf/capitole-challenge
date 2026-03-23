package repository_test

import (
	"context"
	"testing"

	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products/model"
	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products/repository"
	"github.com/fgoncalvesaf/capitole-challenge/internal/database"
	"github.com/fgoncalvesaf/capitole-challenge/internal/mock"
	"github.com/stretchr/testify/assert"
)

func TestCategoryRepository_GetAllCategories_Database_Error(t *testing.T) {
	// Setup mock database
	ctx := context.Background()
	dsn := mock.GetMockDB(t, ctx, "testdb", "postgres", "postgres")
	mockDB, cancel := database.New(dsn)
	defer cancel()

	t.Run("[NEGATIVE] should fail to get all categories", func(t *testing.T) {
		r := repository.NewCategoryRepository(mockDB)
		got, gotErr := r.GetAllCategories(ctx)
		assert.Error(t, gotErr, "expected an error when getting categories - no database schema")
		assert.Nil(t, got, "expected nil return")
	})
}

func TestCategoryRepository_GetAllCategories(t *testing.T) {
	// Setup mock database
	ctx := context.Background()
	dsn := mock.GetMockDB(t, ctx, "testdb", "postgres", "postgres")
	mockDB, cancel := database.New(dsn)
	defer cancel()

	// create table using raw SQL from migration file
	err := mockDB.WithContext(ctx).Exec("CREATE TABLE IF NOT EXISTS product_categories (id SERIAL PRIMARY KEY,code VARCHAR(32) UNIQUE NOT NULL,name VARCHAR(255) NOT NULL)").Error
	if err != nil {
		t.Fatalf("failed to create product_categories table: %v", err)
	}

	// insert new category
	err = mockDB.WithContext(ctx).Create(&model.ProductCategory{Code: "CAT001", Name: "Shoes"}).Error
	if err != nil {
		t.Fatalf("failed to insert data into product_categories table: %v", err)
	}

	t.Run("should get all categories", func(t *testing.T) {
		r := repository.NewCategoryRepository(mockDB)
		got, gotErr := r.GetAllCategories(ctx)
		assert.NoError(t, gotErr, "expected no error when getting categories from a populated database")

		expected := []model.ProductCategory{
			{ID: 1, Code: "CAT001", Name: "Shoes"},
		}
		assert.Equalf(t, expected, got, "GetAllCategories() = %v, want %v", got, expected)
	})
}

func TestCategoryRepository_CreateCategory_Empty_Database(t *testing.T) {
	// Setup mock database
	ctx := context.Background()
	dsn := mock.GetMockDB(t, ctx, "testdb", "postgres", "postgres")
	mockDB, cancel := database.New(dsn)
	defer cancel()

	t.Run("[NEGATIVE] should fail to create category", func(t *testing.T) {
		r := repository.NewCategoryRepository(mockDB)
		gotErr := r.CreateCategory(ctx, "CAT002", "Clothing")
		assert.Error(t, gotErr, "expected an error when creating category in an empty database")
	})
}

func TestCategoryRepository_CreateCategory(t *testing.T) {
	// Setup mock database
	ctx := context.Background()
	dsn := mock.GetMockDB(t, ctx, "testdb", "postgres", "postgres")
	mockDB, cancel := database.New(dsn)
	defer cancel()

	// create table using raw SQL from migration file
	err := mockDB.WithContext(ctx).Exec("CREATE TABLE IF NOT EXISTS product_categories (id SERIAL PRIMARY KEY,code VARCHAR(32) UNIQUE NOT NULL,name VARCHAR(255) NOT NULL)").Error
	if err != nil {
		t.Fatalf("failed to create product_categories table: %v", err)
	}

	t.Run("should create category", func(t *testing.T) {
		r := repository.NewCategoryRepository(mockDB)
		gotErr := r.CreateCategory(ctx, "CAT002", "Clothing")
		assert.NoError(t, gotErr, "expected no error when creating category in a populated database")
	})
}

