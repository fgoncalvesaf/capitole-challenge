package products

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
)

// CategoryRequest represents the request body structure for creating a new category.
type CategoryRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// ProductCategory represents the product category structure used in responses.
type ProductCategory struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// CategoriesResponse represents the response structure for the GET /categories endpoint.
type CategoriesResponse struct {
	Categories []ProductCategory `json:"categories"`
}

type CategoryService interface {
	GetAllCategories(ctx context.Context) (*CategoriesResponse, error)
	CreateCategory(ctx context.Context, code string, name string) error
}

type CategoryHandler struct {
	svc CategoryService
}

func NewCategoryHandler(s CategoryService) *CategoryHandler {
	return &CategoryHandler{
		svc: s,
	}
}

// HandleGetAllCategories handles the GET /categories endpoint to retrieve all product categories.
func (h *CategoryHandler) HandleGetAllCategories(w http.ResponseWriter, r *http.Request) {
	// Get categories response from the service
	response, err := h.svc.GetAllCategories(r.Context())
	if err != nil {
		log.Printf("failed to get all categories: %v", err)
		errorResponse(w, http.StatusInternalServerError, "failed to retrieve categories")
		return
	}

	okResponse(w, response)
}

// HandleCreateCategory handles the POST /categories endpoint to create a new product category.
func (h *CategoryHandler) HandleCreateCategory(w http.ResponseWriter, r *http.Request) {
	var req CategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("failed to decode request body: %v", err)
		errorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Code == "" || req.Name == "" {
		errorResponse(w, http.StatusBadRequest, "code and name are required")
		return
	}

	// Create category using the service
	if err := h.svc.CreateCategory(r.Context(), req.Code, req.Name); err != nil {
		log.Printf("failed to create category: %v", err)
		errorResponse(w, http.StatusInternalServerError, "failed to create category")
		return
	}

	w.WriteHeader(http.StatusCreated)
}
