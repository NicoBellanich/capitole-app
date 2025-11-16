package domain

type DomainError struct {
	Code    string
	Message string
}

func (e DomainError) Error() string { return e.Message }

var ErrInvalidPagination = DomainError{
	Code:    "INVALID_PAGINATION",
	Message: "limit or offset out of range",
}

var ErrInvalidPriceLessThan = DomainError{
	Code:    "INVALID_PRICE_LESS_THAN",
	Message: "invalid price to filter",
}

var ErrProductNotFound = DomainError{
	Code: "PRODUCT_NOT_FOUND",
	Message: "invalid code to find product",
}
