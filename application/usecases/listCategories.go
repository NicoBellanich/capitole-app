package usecases

import (
	"github.com/mytheresa/go-hiring-challenge/domain"
)

type ListCategoriesUseCase struct {
	repo domain.CategoryRepository
}

func NewListCategoriesUseCase(r domain.CategoryRepository) *ListCategoriesUseCase {
	return &ListCategoriesUseCase{repo: r}
}

func (uc *ListCategoriesUseCase) Execute() ([]domain.Category, error) {
	return uc.repo.FindAll()
}
