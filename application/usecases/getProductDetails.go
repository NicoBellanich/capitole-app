package usecases

import "github.com/mytheresa/go-hiring-challenge/domain"

// GetProductDetails retrieves a product by code and prepares its details.
type GetProductDetails struct {
	repository domain.ProductRepository
}

// NewGetProductDetails constructs a GetProductDetails use case with the given repository.
func NewGetProductDetails(productRepository domain.ProductRepository) *GetProductDetails {
	return &GetProductDetails{
		repository: productRepository,
	}
}

// Execute finds a product by code and ensures variant prices inherit the parent price when missing.
func (uc *GetProductDetails) Execute(code string) (domain.Product, error) {
	product, err := uc.repository.FindByCode(code)
	if err != nil {
		return domain.Product{}, err
	}

	uc.adoptParentPrice(product)

	return *product, nil
}

// adoptParentPrice ensures all variants inherit the product's price
// when they do not define their own.
func (uc *GetProductDetails) adoptParentPrice(product *domain.Product) {
	for i := range product.Variants {
		if product.Variants[i].Price.IsZero() {
			product.Variants[i].Price = product.Price
		}
	}
}
