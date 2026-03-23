package products

import (
	"encoding/json"
	"log"
	"net/http"
)

// The implementation of these response helper functions might be more suited in a middleware or in a separate package, 
// and since they are only used in the products handlers, they are implemented here.

// ErrorResponse represents the default structure of an error response.
type ErrorResponse struct {
	Error string `json:"error"`
}

// okResponse returns an json response with status 200 and the provided data as body.
func okResponse(w http.ResponseWriter, data any) {
	// Return the products as a JSON response
	w.Header().Set("Content-Type", "application/json")

	// Encode the data as JSON and write it to the response
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("failed to encode response: %v", err)
		errorResponse(w, http.StatusInternalServerError, "something went wrong")
		return
	}
}

// errorResponse returns an json error response with format {"error": "message"} as expected by the provided unit test.
func errorResponse(w http.ResponseWriter, status int, message string) {
	// Return the products as a JSON response
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(status)
	res := ErrorResponse{Error: message}
	// Encode the data as JSON and write it to the response
	if err := json.NewEncoder(w).Encode(res); err != nil {
		log.Printf("failed to encode error response: %v", err)
		http.Error(w, "something went wrong", http.StatusInternalServerError)
		return
	}
}
