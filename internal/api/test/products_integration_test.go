package test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products"
	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products/repository"
	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products/service"
	"github.com/fgoncalvesaf/capitole-challenge/internal/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"gorm.io/gorm"
)

// setupTestDB initializes a test database container and runs migrations
func setupTestDB(t *testing.T, ctx context.Context) (*gorm.DB, func()) {
	// Start PostgreSQL container
	ctr, err := postgres.Run(
		ctx,
		"postgres:18-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("testuser"),
		postgres.WithPassword("testpass"),
		postgres.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, ctr)
	require.NoError(t, err)

	// Get connection string
	dsn, err := ctr.ConnectionString(ctx)
	require.NoError(t, err)

	// Connect to database
	db, close := database.New(dsn)

	// Run migrations
	_, err = db.DB()
	require.NoError(t, err)

	// Read and execute SQL migration files
	dir := "./../../../sql"
	files, err := os.ReadDir(dir)
	require.NoError(t, err)

	// Filter and sort .sql files
	var sqlFiles []os.DirEntry
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".sql") {
			sqlFiles = append(sqlFiles, file)
		}
	}
	sort.Slice(sqlFiles, func(i, j int) bool {
		return sqlFiles[i].Name() < sqlFiles[j].Name()
	})

	for _, file := range sqlFiles {
		path := filepath.Join(dir, file.Name())

		content, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("reading file %s failed: %v", file.Name(), err)
		}

		sql := string(content)
		if err := db.Exec(sql).Error; err != nil {
			t.Errorf("executing %s failed: %v", file.Name(), err)
		}
	}

	cleanup := func() {
		close()
		testcontainers.CleanupContainer(t, ctr)
	}

	return db, cleanup
}

// TestIntegration_GetAllProducts tests the GET /catalog endpoint (happy path)
func TestIntegration_GetAllProducts(t *testing.T) {
	ctx := context.Background()
	db, cleanup := setupTestDB(t, ctx)
	defer cleanup()

	// Initialize repositories and services
	prodRepo := repository.NewProductsRepository(db)
	prodSvc := service.NewProductService(prodRepo)
	catalogHandler := products.NewCatalogHandler(prodSvc)

	// Create HTTP request
	req := httptest.NewRequest(http.MethodGet, "/catalog?offset=0&limit=10", nil)
	recorder := httptest.NewRecorder()

	// Execute handler
	catalogHandler.HandleGetAllProducts(recorder, req)

	// Validate response
	assert.Equal(t, http.StatusOK, recorder.Code)

	var response products.ProductsSummaryResponse
	err := json.NewDecoder(recorder.Body).Decode(&response)
	require.NoError(t, err)

	// Assertions for happy path
	assert.NotNil(t, response.Products)
	assert.Greater(t, len(response.Products), 0, "products list should not be empty")
	assert.NotNil(t, response.Meta)
	assert.Equal(t, 0, response.Meta.Offset)
	assert.Equal(t, 10, response.Meta.Limit)
	assert.Greater(t, response.Meta.Total, int64(0), "total should be greater than 0")

	// Validate product structure
	for _, product := range response.Products {
		assert.NotEmpty(t, product.Code)
		assert.Greater(t, product.Price, 0.0)
		assert.NotEmpty(t, product.Category.Code)
		assert.NotEmpty(t, product.Category.Name)
	}
}

// TestIntegration_GetProductDetails tests the GET /catalog/{code} endpoint (happy path)
func TestIntegration_GetProductDetails(t *testing.T) {
	ctx := context.Background()
	db, cleanup := setupTestDB(t, ctx)
	defer cleanup()

	// Initialize repositories and services
	prodRepo := repository.NewProductsRepository(db)
	prodSvc := service.NewProductService(prodRepo)
	catalogHandler := products.NewCatalogHandler(prodSvc)

	// Create HTTP request for product PROD001
	req := httptest.NewRequest(http.MethodGet, "/catalog/PROD001", nil)
	req.SetPathValue("code", "PROD001")
	recorder := httptest.NewRecorder()

	// Execute handler
	catalogHandler.HandleGetProductDetails(recorder, req)

	// Validate response
	assert.Equal(t, http.StatusOK, recorder.Code)

	var response products.ProductDetails
	err := json.NewDecoder(recorder.Body).Decode(&response)
	require.NoError(t, err)

	// Assertions for happy path
	assert.Equal(t, "PROD001", response.Code)
	assert.Greater(t, response.Price, 0.0)
	assert.NotNil(t, response.Variants)
	assert.Greater(t, len(response.Variants), 0, "variants should not be empty")
	assert.NotEmpty(t, response.Category.Code)
	assert.NotEmpty(t, response.Category.Name)

	// Validate variant structure
	for _, variant := range response.Variants {
		assert.NotEmpty(t, variant.Name)
		assert.NotEmpty(t, variant.SKU)
		assert.Greater(t, variant.Price, 0.0)
	}
}

// TestIntegration_GetAllCategories tests the GET /categories endpoint (happy path)
func TestIntegration_GetAllCategories(t *testing.T) {
	ctx := context.Background()
	db, cleanup := setupTestDB(t, ctx)
	defer cleanup()

	// Initialize repositories and services
	categoryRepo := repository.NewCategoryRepository(db)
	categoriesSvc := service.NewCategoryService(categoryRepo)
	categoryHandler := products.NewCategoryHandler(categoriesSvc)

	// Create HTTP request
	req := httptest.NewRequest(http.MethodGet, "/categories", nil)
	recorder := httptest.NewRecorder()

	// Execute handler
	categoryHandler.HandleGetAllCategories(recorder, req)

	// Validate response
	assert.Equal(t, http.StatusOK, recorder.Code)

	var response products.CategoriesResponse
	err := json.NewDecoder(recorder.Body).Decode(&response)
	require.NoError(t, err)

	// Assertions for happy path
	assert.NotNil(t, response.Categories)
	assert.Greater(t, len(response.Categories), 0, "categories list should not be empty")

	// Validate category structure
	for _, category := range response.Categories {
		assert.NotEmpty(t, category.Code)
		assert.NotEmpty(t, category.Name)
	}
}

// TestIntegration_CreateCategory tests the POST /categories endpoint (happy path)
func TestIntegration_CreateCategory(t *testing.T) {
	ctx := context.Background()
	db, cleanup := setupTestDB(t, ctx)
	defer cleanup()

	// Initialize repositories and services
	categoryRepo := repository.NewCategoryRepository(db)
	categoriesSvc := service.NewCategoryService(categoryRepo)
	categoryHandler := products.NewCategoryHandler(categoriesSvc)

	// Create a new category
	newCategory := products.CategoryRequest{
		Code: "TEST_CATEGORY",
		Name: "Test Category",
	}

	// Convert to JSON
	bodyBytes, err := json.Marshal(newCategory)
	require.NoError(t, err)

	// Create HTTP request
	req := httptest.NewRequest(http.MethodPost, "/categories", strings.NewReader(string(bodyBytes)))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	// Execute handler
	categoryHandler.HandleCreateCategory(recorder, req)

	// Validate response
	assert.Equal(t, http.StatusCreated, recorder.Code)

	// Verify the category was created by retrieving all categories
	req2 := httptest.NewRequest(http.MethodGet, "/categories", nil)
	recorder2 := httptest.NewRecorder()
	categoryHandler.HandleGetAllCategories(recorder2, req2)

	var response products.CategoriesResponse
	err = json.NewDecoder(recorder2.Body).Decode(&response)
	require.NoError(t, err)

	// Check if the new category exists
	found := false
	for _, category := range response.Categories {
		if category.Code == "TEST_CATEGORY" && category.Name == "Test Category" {
			found = true
			break
		}
	}
	assert.True(t, found, "newly created category should be in the list")
}
