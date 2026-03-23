package products

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

type productServiceMock struct {
	fail bool
}

func (m *productServiceMock) GetAllProducts(ctx context.Context, offset int, limit int, categoryCode string, priceLimit float64) (*ProductsSummaryResponse, error) {
	if m.fail {
		return nil, http.ErrServerClosed
	}
	return &ProductsSummaryResponse{}, nil
}

func (m *productServiceMock) GetProductByCode(ctx context.Context, code string) (*ProductDetails, error) {
	if m.fail {
		return nil, http.ErrServerClosed
	}
	return &ProductDetails{}, nil
}

func TestCatalogHandler_HandleGetAllProducts(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		s ProductService
		// Named input parameters for target function.
		r              *http.Request
		wantStatusCode int
		wantBody       any
	}{
		{
			name:           "[Negative] should return 500 if service returns an error",
			s:              &productServiceMock{fail: true},
			r:              httptest.NewRequest(http.MethodGet, "/products", nil),
			wantStatusCode: http.StatusInternalServerError,
			wantBody:       ErrorResponse{Error: "failed to retrieve products"},
		},
		{
			name:           "should return 200 and products summary",
			s:              &productServiceMock{},
			r:              httptest.NewRequest(http.MethodGet, "/products", nil),
			wantStatusCode: http.StatusOK,
			wantBody:       ProductsSummaryResponse{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewCatalogHandler(tt.s)
			recorder := httptest.NewRecorder()
			h.HandleGetAllProducts(recorder, tt.r)

			assert.Equal(t, tt.wantStatusCode, recorder.Code, "expected status code %d, got %d", tt.wantStatusCode, recorder.Code)
			bodyBytes, err := json.Marshal(tt.wantBody)
			if err != nil {
				t.Fatalf("failed to marshal want body: %v", err)
			}

			assert.JSONEq(t, string(bodyBytes), recorder.Body.String(), "response body does not match expected")
		})
	}
}

func TestCatalogHandler_HandleGetProductDetails(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		s ProductService
		// Named input parameters for target function.
		r              *http.Request
		pathValue      map[string]string
		wantStatusCode int
		wantBody       any
	}{
		{
			name:           "[Negative] should return 400 if product code is missing",
			s:              &productServiceMock{},
			r:              httptest.NewRequest(http.MethodGet, "/products/", nil),
			wantStatusCode: http.StatusBadRequest,
			wantBody:       ErrorResponse{Error: "product code is required"},
		},
		{
			name:           "[Negative] should return 500 if service returns an error",
			s:              &productServiceMock{fail: true},
			r:              httptest.NewRequest(http.MethodGet, "/products/123", nil),
			pathValue:      map[string]string{"code": "123"},
			wantStatusCode: http.StatusInternalServerError,
			wantBody:       ErrorResponse{Error: "failed to retrieve product details"},
		},
		{
			name:           "should return 200 and product details",
			s:              &productServiceMock{},
			r:              httptest.NewRequest(http.MethodGet, "/products/123", nil),
			pathValue:      map[string]string{"code": "123"},
			wantStatusCode: http.StatusOK,
			wantBody:       ProductDetails{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewCatalogHandler(tt.s)
			recorder := httptest.NewRecorder()
			if tt.pathValue != nil {
				for k, v := range tt.pathValue {
					tt.r.SetPathValue(k, v)
				}
			}

			h.HandleGetProductDetails(recorder, tt.r)

			assert.Equal(t, tt.wantStatusCode, recorder.Code, "expected status code %d, got %d", tt.wantStatusCode, recorder.Code)
			bodyBytes, err := json.Marshal(tt.wantBody)
			if err != nil {
				t.Fatalf("failed to marshal want body: %v", err)
			}

			assert.JSONEq(t, string(bodyBytes), recorder.Body.String(), "response body does not match expected")
		})
	}
}

func Test_getFilters(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		r     *http.Request
		want  string
		want2 float64
	}{
		{
			name:  "should return 0 value filters",
			r:     httptest.NewRequest(http.MethodGet, "/catalog", nil),
			want:  "",
			want2: 0,
		},
		{
			name:  "should return filters",
			r:     httptest.NewRequest(http.MethodGet, "/catalog?category=CAT001&priceLimit=100.00", nil),
			want:  "CAT001",
			want2: 100.00,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got2 := getFilters(tt.r)
			assert.Equal(t, tt.want, got, "getFilters() = %v, want %v", got, tt.want)
			assert.Equal(t, tt.want2, got2, "getFilters() = %v, want %v", got2, tt.want2)
		})
	}
}

func Test_getPaginationParams(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		r     *http.Request
		want  int
		want2 int
	}{
		{
			name:  "should return default pagination params",
			r:     httptest.NewRequest(http.MethodGet, "/catalog", nil),
			want:  0,
			want2: 10,
		},
		{
			name:  "should return default offset and min limit",
			r:     httptest.NewRequest(http.MethodGet, "/catalog?limit=0", nil),
			want:  0,
			want2: 1,
		},
		{
			name:  "should return default offset and max limit",
			r:     httptest.NewRequest(http.MethodGet, "/catalog?limit=9999", nil),
			want:  0,
			want2: 100,
		},
		{
			name:  "should return provided offset and limit",
			r:     httptest.NewRequest(http.MethodGet, "/catalog?offset=5&limit=20", nil),
			want:  5,
			want2: 20,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got2 := getPaginationParams(tt.r)
			assert.Equal(t, tt.want, got, "getPaginationParams() = %v, want %v", got, tt.want)
			assert.Equal(t, tt.want2, got2, "getPaginationParams() = %v, want %v", got2, tt.want2)
		})
	}
}
