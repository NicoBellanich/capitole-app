package catalog

import "github.com/mytheresa/go-hiring-challenge/domain"

type Response struct {
	Products []Product `json:"products"`
}

type Product struct {
	Code  string  `json:"code"`
	Price float64 `json:"price"`
}

func FromDomainToDTO(p domain.Product) Product {
	return Product{
		Code:  p.Code,
		Price: p.Price.InexactFloat64(),
	}
}
