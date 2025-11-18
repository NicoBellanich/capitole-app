package catalog

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/application/usecases"
	"github.com/mytheresa/go-hiring-challenge/domain"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/cache"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/http/api"
	mapping "github.com/mytheresa/go-hiring-challenge/infrastructure/http/errors"
	"github.com/redis/go-redis/v9"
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
	rdb                 *redis.Client
}

// NewCatalogHandler constructs a CatalogHandler with the required use cases and optional cache client.
func NewCatalogHandler(uc ListProducts, ucProductDetails GetProductDetails, rdb *redis.Client) *CatalogHandler {
	return &CatalogHandler{
		ucListProducts:      uc,
		ucGetProductDetails: ucProductDetails,
		rdb:                 rdb,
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

	// Cache key normalized by known parameters order
	if h.rdb != nil {
		key := "products:list:offset=" + params.OffsetRaw + ":limit=" + params.LimitRaw + ":category=" + params.Category + ":priceLessThan=" + params.PriceLessThanRaw
		if cached, err := h.rdb.Get(cache.Ctx, key).Result(); err == nil {
			var resp ResponseListProducts
			if err := json.Unmarshal([]byte(cached), &resp); err == nil {
				api.OKResponse(w, resp)
				log.Printf("cache hit GET /catalog key=%s", key)
				return
			}
			log.Printf("warn: failed to unmarshal cached list for key=%s: %v", key, err)
		}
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

	resp := ResponseListProducts{
		Total:    result.Total,
		Products: products,
	}

	// Cache the list response if possible
	if h.rdb != nil {
		key := "products:list:offset=" + params.OffsetRaw + ":limit=" + params.LimitRaw + ":category=" + params.Category + ":priceLessThan=" + params.PriceLessThanRaw
		if payload, err := json.Marshal(resp); err == nil {
			if err := h.rdb.Set(cache.Ctx, key, payload, cache.GetTTL()).Err(); err != nil {
				log.Printf("warn: failed to cache list for key=%s: %v", key, err)
			}
		}
	}

	log.Printf("response GET /catalog total=%d", result.Total)
	api.OKResponse(w, resp)
}

// HandleGetByCode handles GET /catalog/{code} to retrieve a product by code.
func (h *CatalogHandler) HandleGetByCode(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	log.Printf("request GET /catalog/%s", code)

	// Try cache first if client is provided
	if h.rdb != nil {
		key := "product:" + code
		if cached, err := h.rdb.Get(cache.Ctx, key).Result(); err == nil {
			var resp ResponseGetByCode
			if err := json.Unmarshal([]byte(cached), &resp); err == nil {
				api.OKResponse(w, resp)
				log.Printf("cache hit GET /catalog/%s", code)
				return
			}
			log.Printf("warn: failed to unmarshal cached product for %s: %v", code, err)
		}
	}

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
	resp := ResponseGetByCode{Product: product}

	// Cache the response if client is provided
	if h.rdb != nil {
		if payload, err := json.Marshal(resp); err == nil {
			key := "product:" + code
			if err := h.rdb.Set(cache.Ctx, key, payload, cache.GetTTL()).Err(); err != nil {
				log.Printf("warn: failed to set cache for %s: %v", key, err)
			}
		}
	}

	log.Printf("response GET /catalog/%s ok", code)
	api.OKResponse(w, resp)
}
