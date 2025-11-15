package catalog

import (
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/domain"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/http/api"
)

// inbound port
type GetAllProducts interface {
	Execute() ([]domain.Product, error)
}

type CatalogHandler struct {
	ucGetAllProducts GetAllProducts
}

func NewCatalogHandler(uc GetAllProducts) *CatalogHandler {
	return &CatalogHandler{
		ucGetAllProducts: uc,
	}
}

func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	res, err := h.ucGetAllProducts.Execute()
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	products := []Product{}
	for _, p := range res {
		products = append(products, FromDomainToDTO(p))
	}

	api.OKResponse(w, Response{
		Products: products,
	})
}
