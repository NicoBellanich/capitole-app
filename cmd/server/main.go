package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/mytheresa/go-hiring-challenge/application/usecases"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/http/catalog"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/http/categories"
	connection "github.com/mytheresa/go-hiring-challenge/infrastructure/storage/database"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/storage/repositories"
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
	db, close := connection.NewPostgres(
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"),
		os.Getenv("POSTGRES_DB"),
		os.Getenv("POSTGRES_PORT"),
	)
	defer close()

	// repositories
	prodRepo := repositories.NewProductsRepository(db)
	catRepo := repositories.NewCategoriesRepository(db)

	// usecases
	useCaseListProducts := usecases.NewListProducts(prodRepo)
	useCaseGetProductDetails := usecases.NewGetProductDetails(prodRepo)
	usecaseListCategories := usecases.NewListCategoriesUseCase(catRepo)
	usecaseCreateCategories := usecases.NewCreateCategoryUseCase(catRepo)

	// handlers
	catalog := catalog.NewCatalogHandler(useCaseListProducts, useCaseGetProductDetails)
	category := categories.NewCategoriesHandler(usecaseListCategories, usecaseCreateCategories)

	// Set up routing
	mux := http.NewServeMux()
	mux.HandleFunc("GET /catalog", catalog.HandleGet)
	mux.HandleFunc("GET /catalog/{code}", catalog.HandleGetByCode)
	mux.HandleFunc("GET /categories", category.HandleList)
	mux.HandleFunc("POST /categories", category.HandleCreate)

	// Set up the HTTP server
	srv := &http.Server{
		Addr:    fmt.Sprintf("localhost:%s", os.Getenv("HTTP_PORT")),
		Handler: mux,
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
