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
	Code:    "PRODUCT_NOT_FOUND",
	Message: "invalid code to find product",
}

var ErrCategoryNotFound = DomainError{
	Code:    "CATEGORY_NOT_FOUND",
	Message: "category not found",
}

var ErrNilCategoryCode = DomainError{
	Code:    "NIL_CATEGORY_CODE",
	Message: "void value in category code",
}

var ErrNilCategoryName = DomainError{
	Code:    "NIL_CATEGORY_NAME",
	Message: "void value in category name",
}

var ErrCategoryAlreadyExists = DomainError{
	Code:    "CATEGORY_ALREADY_EXISTS",
	Message: "category code already exists",
}
