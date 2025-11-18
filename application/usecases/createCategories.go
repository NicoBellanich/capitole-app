package usecases

import (
	"errors"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/domain"
)

// CreateCategoryUseCase handles validation and creation of categories.
type CreateCategoryUseCase struct {
	repo domain.CategoryRepository
}

// NewCreateCategoryUseCase constructs a CreateCategoryUseCase with the given repository.
func NewCreateCategoryUseCase(r domain.CategoryRepository) *CreateCategoryUseCase {
	return &CreateCategoryUseCase{repo: r}
}

// Execute validates and creates a new category.
// Returns domain.ErrNilCategoryCode or domain.ErrNilCategoryName for missing fields,
// and domain.ErrCategoryAlreadyExists if a category with the same code exists.
func (uc *CreateCategoryUseCase) Execute(c *domain.Category) error {

	if c.Code == "" {
		return domain.ErrNilCategoryCode
	}

	if c.Name == "" {
		return domain.ErrNilCategoryName
	}

	// normalization
	c.Code = strings.ToUpper(c.Code)

	found, err := uc.repo.FindByCode(c.Code)

	if err != nil {
		if errors.Is(err, domain.ErrCategoryNotFound) {
			found = nil
		} else {
			return err
		}
	}

	if found != nil {
		return domain.ErrCategoryAlreadyExists
	}

	return uc.repo.Create(c)
}
