package usecases

import (
	"github.com/mytheresa/go-hiring-challenge/domain"
)

// ListCategoriesUseCase lists all categories from the repository.
type ListCategoriesUseCase struct {
	repo domain.CategoryRepository
}

// NewListCategoriesUseCase constructs a ListCategoriesUseCase with the given repository.
func NewListCategoriesUseCase(r domain.CategoryRepository) *ListCategoriesUseCase {
	return &ListCategoriesUseCase{repo: r}
}

// Execute returns all categories stored in the repository.
func (uc *ListCategoriesUseCase) Execute() ([]domain.Category, error) {
	return uc.repo.FindAll()
}
