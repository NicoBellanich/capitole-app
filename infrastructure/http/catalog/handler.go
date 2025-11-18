package catalog

import (
	"log"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/application/usecases"
	"github.com/mytheresa/go-hiring-challenge/domain"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/http/api"
	mapping "github.com/mytheresa/go-hiring-challenge/infrastructure/http/errors"
)

// ListProducts abstracts the use case to list products.
type ListProducts interface {
	Execute(params usecases.ListProductsParams) (usecases.ListProductsResult, error)
}

// GetProductDetails abstracts the use case to fetch product details by code.
type GetProductDetails interface {
	Execute(code string) (domain.Product, error)
}

// CatalogHandler exposes catalog endpoints for listing products and fetching details.
type CatalogHandler struct {
	ucListProducts      ListProducts
	ucGetProductDetails GetProductDetails
}

// NewCatalogHandler constructs a CatalogHandler with the required use cases.
func NewCatalogHandler(uc ListProducts, ucProductDetails GetProductDetails) *CatalogHandler {
	return &CatalogHandler{
		ucListProducts:      uc,
		ucGetProductDetails: ucProductDetails,
	}
}

// HandleGet handles GET /catalog for listing products with filters and pagination.
func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	log.Printf("request GET /catalog q=%s", r.URL.RawQuery)
	q := r.URL.Query()

	params := usecases.ListProductsParams{
		OffsetRaw:        q.Get("offset"),
		LimitRaw:         q.Get("limit"),
		Category:         q.Get("category"),
		PriceLessThanRaw: q.Get("priceLessThan"),
	}

	result, err := h.ucListProducts.Execute(params)

	if err != nil {
		if de, ok := err.(domain.DomainError); ok {
			status := mapping.MapDomainErrorToStatus(de)
			log.Printf("error GET /catalog status=%d msg=%s", status, de.Message)
			api.ErrorResponse(w, status, de.Message)
			return
		}

		log.Printf("error GET /catalog: %v", err)
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	products := make([]ListedProduct, len(result.Products))
	for i, p := range result.Products {
		products[i] = FromDomainToListedProduct(p)
	}

	log.Printf("response GET /catalog total=%d", result.Total)
	api.OKResponse(w, ResponseListProducts{
		Total:    result.Total,
		Products: products,
	})
}

// HandleGetByCode handles GET /catalog/{code} to retrieve a product by code.
func (h *CatalogHandler) HandleGetByCode(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	log.Printf("request GET /catalog/%s", code)

	result, err := h.ucGetProductDetails.Execute(code)

	if err != nil {
		if de, ok := err.(domain.DomainError); ok {
			status := mapping.MapDomainErrorToStatus(de)
			log.Printf("error GET /catalog/%s status=%d msg=%s", code, status, de.Message)
			api.ErrorResponse(w, status, de.Message)
			return
		}

		log.Printf("error GET /catalog/%s: %v", code, err)
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	product := FromDomainToProduct(result)

	log.Printf("response GET /catalog/%s ok", code)
	api.OKResponse(w, ResponseGetByCode{
		Product: product,
	})
}
