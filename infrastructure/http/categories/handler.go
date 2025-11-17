package categories

import (
	"encoding/json"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/domain"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/http/api"
)

type UCListCategories interface {
	Execute() ([]domain.Category, error)
}

type UCCreateCategories interface {
	Execute(*domain.Category) error
}

type CategoriesHanlder struct {
	UCListCategories   UCListCategories
	UCCreateCategories UCCreateCategories
}

func NewCategoriesHandler(uclistcategories UCListCategories, uccreatecategories UCCreateCategories) *CategoriesHanlder {
	return &CategoriesHanlder{
		UCListCategories:   uclistcategories,
		UCCreateCategories: uccreatecategories,
	}
}

func (h *CategoriesHanlder) HandleList(w http.ResponseWriter, r *http.Request) {
	cats, err := h.UCListCategories.Execute()
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	api.OKResponse(w, map[string]interface{}{
		"categories": cats,
	})
}

func (h *CategoriesHanlder) HandleCreate(w http.ResponseWriter, r *http.Request) {

	var dto struct {
		Code string `json:"code"`
		Name string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	cat := domain.Category{
		Code: dto.Code,
		Name: dto.Name,
	}

	if err := h.UCCreateCategories.Execute(&cat); err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	api.OKResponse(w, map[string]interface{}{
		"category": cat,
	})
}
