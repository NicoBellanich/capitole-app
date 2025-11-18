package domain

import "fmt"

type DomainError struct {
	Code    string
	Message string
}

func (e DomainError) Error() string { return e.Message }

// Is enables errors.Is(e, target) to match on Code regardless of Message.
func (e DomainError) Is(target error) bool {
	if t, ok := target.(DomainError); ok {
		return e.Code == t.Code
	}
	return false
}

// NewCategoryNotFound returns a CATEGORY_NOT_FOUND error with contextual message.
func NewCategoryNotFound(code string) DomainError {
	return DomainError{
		Code:    ErrCategoryNotFound.Code,
		Message: fmt.Sprintf("category '%s' not found", code),
	}
}

// NewProductNotFound returns a PRODUCT_NOT_FOUND error with contextual message.
func NewProductNotFound(code string) DomainError {
	return DomainError{
		Code:    ErrProductNotFound.Code,
		Message: fmt.Sprintf("product '%s' not found", code),
	}
}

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
