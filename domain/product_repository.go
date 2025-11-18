package domain

import "github.com/shopspring/decimal"

type ProductQueryParams struct {
	Offset        int
	Limit         int
	Category      *string
	PriceLessThan *decimal.Decimal
}

// outbound port
type ProductRepository interface {
	FindPaginatedAndFiltered(params ProductQueryParams) ([]Product, int, error)
	FindByCode(code string) (*Product, error)
}
