package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/fgoncalvesaf/capitole-challenge/internal/api"
	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products"
	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products/repository"
	"github.com/fgoncalvesaf/capitole-challenge/internal/api/products/service"
	"github.com/fgoncalvesaf/capitole-challenge/internal/database"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(".env"); err != nil {
		log.Fatalf("Error loading .env file: %s", err)
	}

	// signal handling for graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Initialize database connection
	dsn := fmt.Sprintf("postgres://%s:%s@localhost:%s/%s?sslmode=disable", os.Getenv("POSTGRES_USER"), os.Getenv("POSTGRES_PASSWORD"), os.Getenv("POSTGRES_PORT"), os.Getenv("POSTGRES_DB"))
	db, close := database.New(dsn)
	defer close()

	// Initialize repositories
	prodRepo := repository.NewProductsRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)

	// Initialize services
	prodSvc := service.NewProductService(prodRepo)
	categoriesSvc := service.NewCategoryService(categoryRepo)

	// initialize handlers
	catalogHandler := products.NewCatalogHandler(prodSvc)
	categoryHandler := products.NewCategoryHandler(categoriesSvc)

	// Set up routing
	mux := http.NewServeMux()

	// catalog endpoint
	mux.HandleFunc("GET /catalog", catalogHandler.HandleGetAllProducts)
	mux.HandleFunc("GET /catalog/{code}", catalogHandler.HandleGetProductDetails)

	// categories endpoint
	mux.HandleFunc("GET /categories", categoryHandler.HandleGetAllCategories)
	mux.HandleFunc("POST /categories", categoryHandler.HandleCreateCategory)

	// Apply middleware
	var handler http.Handler = mux
	handler = api.LoggingMiddleware(handler)
	handler = api.ErrorRecoveryMiddleware(handler)

	// Set up the HTTP server
	srv := &http.Server{
		Addr:    fmt.Sprintf("localhost:%s", os.Getenv("HTTP_PORT")),
		Handler: handler,
	}

	// Start the server
	go func() {
		log.Printf("Starting server on http://%s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %s", err)
		}

		log.Println("Server stopped gracefully")
	}()

	<-ctx.Done()
	log.Println("Shutting down server...")
	srv.Shutdown(ctx)
	stop()
}
