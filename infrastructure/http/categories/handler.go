package categories

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/domain"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/http/api"
	mapping "github.com/mytheresa/go-hiring-challenge/infrastructure/http/errors"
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
		if de, ok := err.(domain.DomainError); ok {
			status := mapping.MapDomainErrorToStatus(de)
			log.Printf("error GET /categories status=%d msg=%s", status, de.Message)
			api.ErrorResponse(w, status, de.Message)
			return
		}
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

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&dto); err != nil {
		log.Printf("error POST /categories invalid JSON: %v", err)
		api.ErrorResponse(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	// Basic required fields validation
	code := strings.TrimSpace(dto.Code)
	name := strings.TrimSpace(dto.Name)
	if code == "" || name == "" {
		log.Printf("error POST /categories missing required fields code or name")
		api.ErrorResponse(w, http.StatusBadRequest, "code and name are required")
		return
	}

	log.Printf("request POST /categories code=%s name=%s", code, name)

	cat := domain.Category{
		Code: code,
		Name: name,
	}

	if err := h.UCCreateCategories.Execute(&cat); err != nil {
		if de, ok := err.(domain.DomainError); ok {
			status := mapping.MapDomainErrorToStatus(de)
			log.Printf("error POST /categories status=%d msg=%s", status, de.Message)
			api.ErrorResponse(w, status, de.Message)
			return
		}
		log.Printf("error POST /categories: %v", err)
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	log.Printf("response POST /categories code=%s ok", cat.Code)
	api.OKResponse(w, map[string]interface{}{
		"category": cat,
	})
}
