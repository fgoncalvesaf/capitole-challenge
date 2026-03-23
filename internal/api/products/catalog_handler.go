package products

import (
	"context"
	"log"
	"net/http"
	"strconv"

)

// pagination defaults
const (
	defaultLimit  = 10
	maxLimit      = 100
	minLimit      = 1
	defaultOffset = 0
)

// ProductsSummaryResponse represents the products summary response structure, including pagination metadata and links.
type ProductsSummaryResponse struct {
	// Pagination Data
	Meta  *PageMeta  `json:"meta,omitempty"`
	Links *PageLinks `json:"links,omitempty"`

	// Products Data
	Products []ProductSummary `json:"products"`
}

// ProductSummary represents a simplified product structure for the list response.
type ProductSummary struct {
	Code     string          `json:"code"`
	Price    float64         `json:"price"`
	Category ProductCategory `json:"category"`
}

// ProductDetails represents the detailed product structure for the product details response.
type ProductDetails struct {
	Code     string           `json:"code"`
	Price    float64          `json:"price"`
	Variants []ProductVariant `json:"variants"`
	Category ProductCategory  `json:"category"`
}

type ProductVariant struct {
	Name  string  `json:"name"`
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
}

// Pagination metadata and links for the products summary response
type PageMeta struct {
	Offset int   `json:"offset"`
	Limit  int   `json:"limit"`
	Total  int64 `json:"totalElements"`
}

type PageLinks struct {
	Next string `json:"next,omitempty"`
	Prev string `json:"prev,omitempty"`
	Self string `json:"self,omitempty"`
}

type ProductService interface {
	GetAllProducts(ctx context.Context, offset int, limit int, categoryCode string, priceLimit float64) (*ProductsSummaryResponse, error)
	GetProductByCode(ctx context.Context, code string) (*ProductDetails, error)
}

type CatalogHandler struct {
	svc ProductService
}

func NewCatalogHandler(s ProductService) *CatalogHandler {
	return &CatalogHandler{
		svc: s,
	}
}

// HandleGetAllProducts handles the GET /products endpoint to retrieve a paginated list of products with optional filters of category and price limit.
func (h *CatalogHandler) HandleGetAllProducts(w http.ResponseWriter, r *http.Request) {

	// get pagination params from query
	offset, limit := getPaginationParams(r)

	// get filters from query
	categoryCode, priceLimit := getFilters(r)

	// Get products summary response from the service
	response, err := h.svc.GetAllProducts(r.Context(), offset, limit, categoryCode, priceLimit)
	if err != nil {
		log.Printf("failed to get all products: %v", err)
		errorResponse(w, http.StatusInternalServerError, "failed to retrieve products")
		return
	}

	okResponse(w, response)
}

// HandleGetProductDetails handles the GET /products/{code} endpoint to retrieve product details by code.
func (h *CatalogHandler) HandleGetProductDetails(w http.ResponseWriter, r *http.Request) {

	// product code path param
	code := r.PathValue("code")
	if code == "" {
		errorResponse(w, http.StatusBadRequest, "product code is required")
		return
	}

	// Get product details response from the service
	response, err := h.svc.GetProductByCode(r.Context(), code)
	if err != nil {
		log.Printf("failed to get product details: %v", err)
		errorResponse(w, http.StatusInternalServerError, "failed to retrieve product details")
		return
	}

	okResponse(w, response)
}

func getFilters(r *http.Request) (string, float64) {
	// Get filters from query parameters
	categoryCode := r.URL.Query().Get("category")
	priceLimitStr := r.URL.Query().Get("priceLimit")

	var priceLimit float64
	if priceLimitStr != "" {
		var err error
		priceLimit, err = strconv.ParseFloat(priceLimitStr, 64)

		// 0 will be ignored in the service, so we set it to 0 if parsing fails
		if err != nil {
			priceLimit = 0
		}
	}

	return categoryCode, priceLimit
}

// pagination logic is simple enough to be implemented in the handler for this single endpoint, 
// but if it gets more complex it should be moved to a separate pagination package 
// or in a middleware that parses the pagination params and adds them to the context for the service to use
func getPaginationParams(r *http.Request) (int, int) {
	// Parse query parameters for pagination
	offset := r.URL.Query().Get("offset")
	limit := r.URL.Query().Get("limit")

	// Convert to integers with defaults
	offsetInt, err := strconv.Atoi(offset)
	if err != nil {
		offsetInt = defaultOffset
	}

	limitInt, err := strconv.Atoi(limit)
	if err != nil {
		limitInt = defaultLimit
	}

	// Apply limits
	if limitInt < minLimit {
		limitInt = minLimit
	}

	if limitInt > maxLimit {
		limitInt = maxLimit
	}

	return offsetInt, limitInt
}
