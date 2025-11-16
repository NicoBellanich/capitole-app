package catalog

import "github.com/mytheresa/go-hiring-challenge/domain"

type Response struct {
	Products []Product `json:"products"`
	Total    int       `json:"total"`
}

type Product struct {
	Code     string  `json:"code"`
	Price    float64 `json:"price"`
	Category string  `json:"category"`
}

func FromDomainToDTO(p domain.Product) Product {
	return Product{
		Code:     p.Code,
		Price:    p.Price.InexactFloat64(),
		Category: p.Category.Code,
	}
}
