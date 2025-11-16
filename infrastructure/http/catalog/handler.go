package catalog

import (
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/application/usecases"
	"github.com/mytheresa/go-hiring-challenge/domain"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/http/api"
	mapping "github.com/mytheresa/go-hiring-challenge/infrastructure/http/errors"
)

type ListProducts interface {
	Execute(params usecases.ListProductsParams) (usecases.ListProductsResult, error)
}

type GetProductDetails interface {
	Execute(code string) (domain.Product, error)
}

type CatalogHandler struct {
	ucListProducts      ListProducts
	ucGetProductDetails GetProductDetails
}

func NewCatalogHandler(uc ListProducts, ucProductDetails GetProductDetails) *CatalogHandler {
	return &CatalogHandler{
		ucListProducts:      uc,
		ucGetProductDetails: ucProductDetails,
	}
}

func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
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
			api.ErrorResponse(w, status, de.Message)
			return
		}

		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	products := make([]ListedProduct, len(result.Products))
	for i, p := range result.Products {
		products[i] = FromDomainToListedProduct(p)
	}

	api.OKResponse(w, ResponseListProducts{
		Total:    result.Total,
		Products: products,
	})
}

func (h *CatalogHandler) HandleGetByCode(w http.ResponseWriter, r *http.Request) {

	code := r.PathValue("code")

	result, err := h.ucGetProductDetails.Execute(code)

	if err != nil {

		if de, ok := err.(domain.DomainError); ok {
			status := mapping.MapDomainErrorToStatus(de)
			api.ErrorResponse(w, status, de.Message)
			return
		}

		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	product := FromDomainToProduct(result)

	api.OKResponse(w, ResponseGetByCode{
		Product: product,
	})

}
