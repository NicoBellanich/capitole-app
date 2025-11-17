package categories

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/domain"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/http/api"
)

// UCListCategories abstracts the use case to list all categories.
type UCListCategories interface {
	Execute() ([]domain.Category, error)
}

// UCCreateCategories abstracts the use case to create a new category.
type UCCreateCategories interface {
	Execute(*domain.Category) error
}

// CategoriesHanlder exposes categories endpoints for listing and creating categories.
type CategoriesHanlder struct {
	UCListCategories   UCListCategories
	UCCreateCategories UCCreateCategories
}

// NewCategoriesHandler constructs a CategoriesHanlder with the required use cases.
func NewCategoriesHandler(uclistcategories UCListCategories, uccreatecategories UCCreateCategories) *CategoriesHanlder {
	return &CategoriesHanlder{
		UCListCategories:   uclistcategories,
		UCCreateCategories: uccreatecategories,
	}
}

// HandleList handles GET /categories for listing all categories.
func (h *CategoriesHanlder) HandleList(w http.ResponseWriter, r *http.Request) {
	log.Printf("request GET /categories")
	cats, err := h.UCListCategories.Execute()
	if err != nil {
		log.Printf("error GET /categories: %v", err)
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	log.Printf("response GET /categories total=%d", len(cats))
	api.OKResponse(w, map[string]interface{}{
		"categories": cats,
	})
}

// HandleCreate handles POST /categories for creating a category.
func (h *CategoriesHanlder) HandleCreate(w http.ResponseWriter, r *http.Request) {
	var dto struct {
		Code string `json:"code"`
		Name string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		log.Printf("error POST /categories invalid JSON: %v", err)
		api.ErrorResponse(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	log.Printf("request POST /categories code=%s name=%s", dto.Code, dto.Name)

	cat := domain.Category{
		Code: dto.Code,
		Name: dto.Name,
	}

	if err := h.UCCreateCategories.Execute(&cat); err != nil {
		log.Printf("error POST /categories: %v", err)
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	log.Printf("response POST /categories code=%s ok", cat.Code)
	api.OKResponse(w, map[string]interface{}{
		"category": cat,
	})
}
