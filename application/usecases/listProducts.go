package usecases

import (
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/domain"
	"github.com/shopspring/decimal"
)

// ListProducts lists products with optional pagination and filters.
type ListProducts struct {
	repository domain.ProductRepository
}

// NewListProducts constructs a ListProducts use case with the given repository.
func NewListProducts(productRepository domain.ProductRepository) *ListProducts {
	return &ListProducts{
		repository: productRepository,
	}
}

// ListProductsParams holds raw request parameter strings for pagination and filters.
type ListProductsParams struct {
	OffsetRaw        string
	LimitRaw         string
	Category         string
	PriceLessThanRaw string
}

// CalculateOffset parses OffsetRaw into a non-negative integer. Defaults to 0.
// Returns domain.ErrInvalidPagination on invalid value.
func (lpp *ListProductsParams) CalculateOffset() (int, error) {
	if lpp.OffsetRaw == "" {
		return 0, nil
	}

	offset, err := strconv.Atoi(lpp.OffsetRaw)
	if err != nil || offset < 0 {
		return 0, domain.ErrInvalidPagination
	}

	return offset, nil
}

// CalculateLimit parses LimitRaw into an integer within [1,100]. Defaults to 10.
// Returns domain.ErrInvalidPagination on invalid value.
func (lpp *ListProductsParams) CalculateLimit() (int, error) {
	limit := 10

	if lpp.LimitRaw == "" {
		return limit, nil
	}

	limit, err := strconv.Atoi(lpp.LimitRaw)
	if err != nil {
		return 0, domain.ErrInvalidPagination
	}
	if limit < 1 {
		limit = 1
	}
	if limit > 100 {
		limit = 100
	}
	return limit, nil
}

// GetPriceLessThan parses PriceLessThanRaw into a decimal, if present.
// Returns domain.ErrInvalidPriceLessThan on invalid value.
func (lpp *ListProductsParams) GetPriceLessThan() (*decimal.Decimal, error) {
	var priceLessThan *decimal.Decimal
	if lpp.PriceLessThanRaw != "" {
		val, err := decimal.NewFromString(lpp.PriceLessThanRaw)
		if err != nil {
			return &decimal.Decimal{}, domain.ErrInvalidPriceLessThan
		}
		priceLessThan = &val
	}

	return priceLessThan, nil
}

// ListProductsResult contains the matched products and the total count.
type ListProductsResult struct {
	Products []domain.Product
	Total    int
}

// NewListProductsResult constructs a ListProductsResult.
func NewListProductsResult(products []domain.Product, total int) ListProductsResult {
	return ListProductsResult{
		Products: products,
		Total:    total,
	}
}

// Execute validates parameters, queries the repository, and returns products and total.
func (uc *ListProducts) Execute(params ListProductsParams) (ListProductsResult, error) {

	offset, err := params.CalculateOffset()
	if err != nil {
		return ListProductsResult{}, err
	}

	limit, err := params.CalculateLimit()
	if err != nil {
		return ListProductsResult{}, err
	}

	var category *string
	if params.Category != "" {
		category = &params.Category
	}

	priceLessThan, err := params.GetPriceLessThan()
	if err != nil {
		return ListProductsResult{}, err
	}

	query := domain.ProductQueryParams{
		Offset:        offset,
		Limit:         limit,
		Category:      category,
		PriceLessThan: priceLessThan,
	}

	products, total, err := uc.repository.FindPaginatedAndFiltered(query)
	if err != nil {
		return ListProductsResult{}, err
	}

	return NewListProductsResult(products, total), nil
}
