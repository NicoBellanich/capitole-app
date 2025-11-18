package mapping

import (
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/domain"
)

// This function is to keep hexagonal architecture principles
// Domain shouldn't know about http existence
// But infrastructure know about Domain Error Codes
func MapDomainErrorToStatus(err domain.DomainError) int {
	switch err.Code {
	case "INVALID_PAGINATION", "INVALID_PRICE_LESS_THAN":
		return http.StatusBadRequest
	case "PRODUCT_NOT_FOUND", "CATEGORY_NOT_FOUND":
		return http.StatusNotFound
	case "CATEGORY_ALREADY_EXISTS":
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
