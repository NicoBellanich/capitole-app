package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/mytheresa/go-hiring-challenge/application/usecases"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/cache"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/http/catalog"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/http/categories"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/http/docs"
	connection "github.com/mytheresa/go-hiring-challenge/infrastructure/storage/database"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/storage/repositories"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Prometheus metrics
var (
	requestCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests processed",
		},
		[]string{"method", "path", "status"},
	)
	requestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latencies in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path", "status"},
	)
)

func init() {
	prometheus.MustRegister(requestCounter)
	prometheus.MustRegister(requestDuration)
}

// statusResponseWriter captures status code and bytes written
type statusResponseWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (w *statusResponseWriter) WriteHeader(code int) {
	if !w.wroteHeader {
		w.status = code
		w.wroteHeader = true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusResponseWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

// instrumentHTTP wraps handlers to record metrics
func instrumentHTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/metrics" {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		srw := &statusResponseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(srw, r)
		status := fmt.Sprintf("%d", srw.status)
		labels := prometheus.Labels{
			"method": r.Method,
			"path":   r.URL.Path,
			"status": status,
		}
		requestCounter.With(labels).Inc()
		dur := time.Since(start)
		requestDuration.With(labels).Observe(dur.Seconds())
		log.Printf("%s %s -> %s in %s", r.Method, r.URL.Path, status, dur)
	})
}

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

	// cache
	cache.InitRedis()

	// repositories
	prodRepo := repositories.NewProductsRepository(db)
	catRepo := repositories.NewCategoriesRepository(db)

	// usecases
	useCaseListProducts := usecases.NewListProducts(prodRepo)
	useCaseGetProductDetails := usecases.NewGetProductDetails(prodRepo)
	usecaseListCategories := usecases.NewListCategoriesUseCase(catRepo)
	usecaseCreateCategories := usecases.NewCreateCategoryUseCase(catRepo)

	// handlers
	catalog := catalog.NewCatalogHandler(useCaseListProducts, useCaseGetProductDetails, cache.RDB)
	category := categories.NewCategoriesHandler(usecaseListCategories, usecaseCreateCategories)

	// Set up routing
	mux := http.NewServeMux()
	mux.HandleFunc("GET /catalog", catalog.HandleGet)
	mux.HandleFunc("GET /catalog/{code}", catalog.HandleGetByCode)
	mux.HandleFunc("GET /categories", category.HandleList)
	mux.HandleFunc("POST /categories", category.HandleCreate)
	// Swagger endpoints
	mux.HandleFunc("GET /swagger", docs.SwaggerUIHandler)
	mux.HandleFunc("GET /swagger.yaml", docs.SwaggerSpecHandler)
	// Prometheus metrics endpoint
	mux.Handle("/metrics", promhttp.Handler())

	// Set up the HTTP server
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", os.Getenv("HTTP_PORT")),
		Handler: instrumentHTTP(mux),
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
