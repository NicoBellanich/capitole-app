package usecases

import (
	"strings"

	"github.com/mytheresa/go-hiring-challenge/domain"
)

type CreateCategoryUseCase struct {
	repo domain.CategoryRepository
}

func NewCreateCategoryUseCase(r domain.CategoryRepository) *CreateCategoryUseCase {
	return &CreateCategoryUseCase{repo: r}
}

func (uc *CreateCategoryUseCase) Execute(c *domain.Category) error {

	if c.Code == "" {
		return domain.ErrNilCategoryCode
	}

	if c.Name == "" {
		return domain.ErrNilCategoryName
	}

	// normalization
	c.Code = strings.ToUpper(c.Code)

	existing, _ := uc.repo.FindByCode(c.Code)
	if existing != nil {
		return domain.ErrCategoryAlreadyExists
	}

	return uc.repo.Create(c)
}
