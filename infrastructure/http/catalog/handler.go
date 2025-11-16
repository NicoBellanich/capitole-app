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

type CatalogHandler struct {
	ucListProducts ListProducts
}

func NewCatalogHandler(uc ListProducts) *CatalogHandler {
	return &CatalogHandler{
		ucListProducts: uc,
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

	products := make([]Product, len(result.Products))
	for i, p := range result.Products {
		products[i] = FromDomainToDTO(p)
	}

	api.OKResponse(w, Response{
		Total:    result.Total,
		Products: products,
	})
}


