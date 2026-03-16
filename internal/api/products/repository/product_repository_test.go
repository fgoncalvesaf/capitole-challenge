package repository_test

import (
	"context"
	"testing"

	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products/model"
	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products/repository"
	"github.com/fgoncalvesaf/capitole-challenge/internal/database"
	"github.com/fgoncalvesaf/capitole-challenge/internal/mock"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func setupDatabase(t *testing.T, ctx context.Context, mockDB *gorm.DB) {
	// create tables using raw SQL from migration file
	err := mockDB.WithContext(ctx).Exec(`CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,
    code VARCHAR(32),
    price DECIMAL(10, 2) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
	)`).Error
	if err != nil {
		t.Fatalf("failed to create products table: %v", err)
	}

	err = mockDB.WithContext(ctx).Exec(`CREATE TABLE IF NOT EXISTS product_variants (
    id SERIAL PRIMARY KEY,
    product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    name VARCHAR(256) NOT NULL,
    sku VARCHAR(32) UNIQUE,
    price DECIMAL(10, 2) NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
	)`).Error
	if err != nil {
		t.Fatalf("failed to create product_variants table: %v", err)
	}

	err = mockDB.WithContext(ctx).Exec(`CREATE TABLE IF NOT EXISTS product_categories (
    id SERIAL PRIMARY KEY,
    code VARCHAR(32) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
	)`).Error
	if err != nil {
		t.Fatalf("failed to create product_categories table: %v", err)
	}

	// add category_id column to products table and create product_categories table
	err = mockDB.WithContext(ctx).Exec(`ALTER TABLE products ADD COLUMN category_id INTEGER REFERENCES product_categories(id)`).Error
	if err != nil {
		t.Fatalf("failed to create product_categories table: %v", err)
	}

	// insert new category
	err = mockDB.WithContext(ctx).Create(&model.ProductCategory{Code: "CAT001", Name: "Shoes"}).Error
	if err != nil {
		t.Fatalf("failed to insert data into product_categories table: %v", err)
	}
}

func TestProductsRepository_GetProductByCode_Database_Error(t *testing.T) {
	// Setup mock database
	ctx := context.Background()
	dsn := mock.GetMockDB(t, ctx, "testdb", "postgres", "postgres")
	mockDB, cancel := database.New(dsn)
	defer cancel()

	t.Run("[NEGATIVE] should fail to get product", func(t *testing.T) {
		r := repository.NewProductsRepository(mockDB)
		got, gotErr := r.GetProductByCode(ctx, "")
		assert.Error(t, gotErr, "expected an error when getting a product - no database schema")
		assert.Nil(t, got, "expected nil return")
	})
}

func TestProductsRepository_GetProductByCode(t *testing.T) {
	// Setup mock database
	ctx := context.Background()
	dsn := mock.GetMockDB(t, ctx, "testdb", "postgres", "postgres")
	mockDB, cancel := database.New(dsn)
	defer cancel()

	setupDatabase(t, ctx, mockDB)

	// insert new product
	price, err := decimal.NewFromString("19.99")
	if err != nil {
		t.Fatalf("failed to parse price: %v", err)
	}
	err = mockDB.WithContext(ctx).Create(&model.Product{Code: "PROD001", Price: price, CategoryID: 1}).Error
	if err != nil {
		t.Fatalf("failed to insert data into products table: %v", err)
	}

	// insert new product variant
	err = mockDB.WithContext(ctx).Create(&model.Variant{ProductID: 1, Name: "Red Shoes", SKU: "SKU001", Price: price}).Error
	if err != nil {
		t.Fatalf("failed to insert data into product_variants table: %v", err)
	}

	t.Run("should get product", func(t *testing.T) {
		r := repository.NewProductsRepository(mockDB)
		got, gotErr := r.GetProductByCode(ctx, "PROD001")
		assert.NoError(t, gotErr, "expected no error when getting a product")
		assert.NotNil(t, got, "expected non-nil return")
		expected := &model.Product{
			ID:    1,
			Code:  "PROD001",
			Price: price,
			Variants: []model.Variant{
				{
					ID:        1,
					ProductID: 1,
					Name:      "Red Shoes",
					SKU:       "SKU001",
					Price:     price,
				},
			},
			CategoryID: 1,
			Category: model.ProductCategory{
				ID:   1,
				Code: "CAT001",
				Name: "Shoes",
			},
		}
		assert.Equal(t, expected, got, "GetProductByCode() = %v, want %v", got, expected)
	})
}

func TestProductsRepository_GetAllProducts_Empty_Database(t *testing.T) {
	// Setup mock database
	ctx := context.Background()
	dsn := mock.GetMockDB(t, ctx, "testdb", "postgres", "postgres")
	mockDB, cancel := database.New(dsn)
	defer cancel()

	t.Run("[NEGATIVE] should fail to get all products", func(t *testing.T) {
		r := repository.NewProductsRepository(mockDB)
		got, _, gotErr := r.GetAllProducts(ctx, 0, 0, "", float64(0))
		assert.Error(t, gotErr, "expected an error when getting all products from an empty database")
		assert.Nil(t, got, "expected nil return")
	})
}

func TestProductsRepository_GetAllProducts(t *testing.T) {
	// Setup mock database
	ctx := context.Background()
	dsn := mock.GetMockDB(t, ctx, "testdb", "postgres", "postgres")
	mockDB, cancel := database.New(dsn)
	defer cancel()

	setupDatabase(t, ctx, mockDB)

	err := mockDB.WithContext(ctx).Create(&model.ProductCategory{Code: "CAT002", Name: "Clothing"}).Error
	if err != nil {
		t.Fatalf("failed to insert data into product_categories table: %v", err)
	}

	price, err := decimal.NewFromString("19.99")
	if err != nil {
		t.Fatalf("failed to parse price: %v", err)
	}

	// insert new product
	err = mockDB.WithContext(ctx).Create(&model.Product{Code: "PROD001", Price: price, CategoryID: 1}).Error
	if err != nil {
		t.Fatalf("failed to insert data into products table: %v", err)
	}

	err = mockDB.WithContext(ctx).Create(&model.Product{Code: "PROD002", Price: price, CategoryID: 2}).Error
	if err != nil {
		t.Fatalf("failed to insert data into products table: %v", err)
	}

	// insert new product variant
	err = mockDB.WithContext(ctx).Create(&model.Variant{ProductID: 1, Name: "Red Shoes", SKU: "SKU001", Price: price}).Error
	if err != nil {
		t.Fatalf("failed to insert data into product_variants table: %v", err)
	}

	t.Run("should get product", func(t *testing.T) {
		r := repository.NewProductsRepository(mockDB)
		got1, got2, gotErr := r.GetAllProducts(ctx, 0, 2, "CAT001", float64(20.00))
		assert.NoError(t, gotErr, "expected no error when getting a product")
		assert.NotNil(t, got1, "expected non-nil return")
		assert.Equal(t, int64(1), got2, "expected total elements to be 1")
		expectedProduct := model.Product{
			ID:    1,
			Code:  "PROD001",
			Price: price,
			Variants: []model.Variant{
				{
					ID:        1,
					ProductID: 1,
					Name:      "Red Shoes",
					SKU:       "SKU001",
					Price:     price,
				},
			},
			CategoryID: 1,
			Category: model.ProductCategory{
				ID:   1,
				Code: "CAT001",
				Name: "Shoes",
			},
		}

		expected := []model.Product{expectedProduct}
		assert.Equal(t, expected, got1, "GetAllProducts() = %v, want %v", got1, expected)
	})
}

func TestProductsRepository_GetAllProducts_Pagination(t *testing.T) {
	// Setup mock database
	ctx := context.Background()
	dsn := mock.GetMockDB(t, ctx, "testdb", "postgres", "postgres")
	mockDB, cancel := database.New(dsn)
	defer cancel()

	setupDatabase(t, ctx, mockDB)

	// insert new product
	price, err := decimal.NewFromString("19.99")
	if err != nil {
		t.Fatalf("failed to parse price: %v", err)
	}
	err = mockDB.WithContext(ctx).Create(&model.Product{Code: "PROD001", Price: price, CategoryID: 1}).Error
	if err != nil {
		t.Fatalf("failed to insert data into products table: %v", err)
	}

	err = mockDB.WithContext(ctx).Create(&model.Product{Code: "PROD002", Price: price, CategoryID: 1}).Error
	if err != nil {
		t.Fatalf("failed to insert data into products table: %v", err)
	}

	err = mockDB.WithContext(ctx).Create(&model.Product{Code: "PROD003", Price: price, CategoryID: 1}).Error
	if err != nil {
		t.Fatalf("failed to insert data into products table: %v", err)
	}

	// insert new product variant
	err = mockDB.WithContext(ctx).Create(&model.Variant{ProductID: 1, Name: "Red Shoes", SKU: "SKU001", Price: price}).Error
	if err != nil {
		t.Fatalf("failed to insert data into product_variants table: %v", err)
	}

	t.Run("should get product 1", func(t *testing.T) {
		r := repository.NewProductsRepository(mockDB)
		got1, got2, gotErr := r.GetAllProducts(ctx, 0, 1, "CAT001", float64(20.00))
		assert.NoError(t, gotErr, "expected no error when getting a product")
		assert.NotNil(t, got1, "expected non-nil return")
		assert.Equal(t, int64(3), got2, "expected total elements to be 3")
		expectedProduct1 := model.Product{
			ID:    1,
			Code:  "PROD001",
			Price: price,
			Variants: []model.Variant{
				{
					ID:        1,
					ProductID: 1,
					Name:      "Red Shoes",
					SKU:       "SKU001",
					Price:     price,
				},
			},
			CategoryID: 1,
			Category: model.ProductCategory{
				ID:   1,
				Code: "CAT001",
				Name: "Shoes",
			},
		}

		expected := []model.Product{expectedProduct1}
		assert.Equal(t, expected, got1, "GetAllProducts() = %v, want %v", got1, expected)
	})

	t.Run("should get product 1 and 2", func(t *testing.T) {
		r := repository.NewProductsRepository(mockDB)
		got1, got2, gotErr := r.GetAllProducts(ctx, 0, 2, "CAT001", float64(20.00))
		assert.NoError(t, gotErr, "expected no error when getting a product")
		assert.NotNil(t, got1, "expected non-nil return")
		assert.Equal(t, int64(3), got2, "expected total elements to be 3")
		expectedProduct1 := model.Product{
			ID:    1,
			Code:  "PROD001",
			Price: price,
			Variants: []model.Variant{
				{
					ID:        1,
					ProductID: 1,
					Name:      "Red Shoes",
					SKU:       "SKU001",
					Price:     price,
				},
			},
			CategoryID: 1,
			Category: model.ProductCategory{
				ID:   1,
				Code: "CAT001",
				Name: "Shoes",
			},
		}

		expectedProduct2 := model.Product{
			ID:    2,
			Code:  "PROD002",
			Price: price,
			Variants: []model.Variant{},
			CategoryID: 1,
			Category: model.ProductCategory{
				ID:   1,
				Code: "CAT001",
				Name: "Shoes",
			},
		}


		expected := []model.Product{expectedProduct1, expectedProduct2}
		assert.Equal(t, expected, got1, "GetAllProducts() = %v, want %v", got1, expected)
	})

	t.Run("should get product 1, 2, and 3", func(t *testing.T) {
		r := repository.NewProductsRepository(mockDB)
		got1, got2, gotErr := r.GetAllProducts(ctx, 0, 3, "CAT001", float64(20.00))
		assert.NoError(t, gotErr, "expected no error when getting a product")
		assert.NotNil(t, got1, "expected non-nil return")
		assert.Equal(t, int64(3), got2, "expected total elements to be 3")
		expectedProduct1 := model.Product{
			ID:    1,
			Code:  "PROD001",
			Price: price,
			Variants: []model.Variant{
				{
					ID:        1,
					ProductID: 1,
					Name:      "Red Shoes",
					SKU:       "SKU001",
					Price:     price,
				},
			},
			CategoryID: 1,
			Category: model.ProductCategory{
				ID:   1,
				Code: "CAT001",
				Name: "Shoes",
			},
		}

		expectedProduct2 := model.Product{
			ID:    2,
			Code:  "PROD002",
			Price: price,
			Variants: []model.Variant{},
			CategoryID: 1,
			Category: model.ProductCategory{
				ID:   1,
				Code: "CAT001",
				Name: "Shoes",
			},
		}

		expectedProduct3 := model.Product{
			ID:    3,
			Code:  "PROD003",
			Price: price,
			Variants: []model.Variant{},
			CategoryID: 1,
			Category: model.ProductCategory{
				ID:   1,
				Code: "CAT001",
				Name: "Shoes",
			},
		}

		expected := []model.Product{expectedProduct1, expectedProduct2, expectedProduct3}
		assert.Equal(t, expected, got1, "GetAllProducts() = %v, want %v", got1, expected)
	})

	t.Run("should get product 2", func(t *testing.T) {
		r := repository.NewProductsRepository(mockDB)
		got1, got2, gotErr := r.GetAllProducts(ctx, 1, 1, "CAT001", float64(20.00))
		assert.NoError(t, gotErr, "expected no error when getting a product")
		assert.NotNil(t, got1, "expected non-nil return")
		assert.Equal(t, int64(3), got2, "expected total elements to be 3")

		expectedProduct2 := model.Product{
			ID:    2,
			Code:  "PROD002",
			Price: price,
			Variants: []model.Variant{},
			CategoryID: 1,
			Category: model.ProductCategory{
				ID:   1,
				Code: "CAT001",
				Name: "Shoes",
			},
		}

		expected := []model.Product{expectedProduct2}
		assert.Equal(t, expected, got1, "GetAllProducts() = %v, want %v", got1, expected)
	})

	t.Run("should get product 2 and 3", func(t *testing.T) {
		r := repository.NewProductsRepository(mockDB)
		got1, got2, gotErr := r.GetAllProducts(ctx, 1, 2, "CAT001", float64(20.00))
		assert.NoError(t, gotErr, "expected no error when getting a product")
		assert.NotNil(t, got1, "expected non-nil return")
		assert.Equal(t, int64(3), got2, "expected total elements to be 3")

		expectedProduct2 := model.Product{
			ID:    2,
			Code:  "PROD002",
			Price: price,
			Variants: []model.Variant{},
			CategoryID: 1,
			Category: model.ProductCategory{
				ID:   1,
				Code: "CAT001",
				Name: "Shoes",
			},
		}

		expectedProduct3 := model.Product{
			ID:    3,
			Code:  "PROD003",
			Price: price,
			Variants: []model.Variant{},
			CategoryID: 1,
			Category: model.ProductCategory{
				ID:   1,
				Code: "CAT001",
				Name: "Shoes",
			},
		}

		expected := []model.Product{expectedProduct2, expectedProduct3}
		assert.Equal(t, expected, got1, "GetAllProducts() = %v, want %v", got1, expected)
	})
}
