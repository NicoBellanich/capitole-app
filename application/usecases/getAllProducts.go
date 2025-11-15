package usecases

import "github.com/mytheresa/go-hiring-challenge/domain"

type GetAllProducts struct {
	repository domain.ProductRepository
}

func NewGetAllProducts(productRepository domain.ProductRepository) *GetAllProducts {
	return &GetAllProducts{
		repository: productRepository,
	}
}

func (gap *GetAllProducts) Execute() ([]domain.Product, error) {
	return gap.repository.GetAll()
}
