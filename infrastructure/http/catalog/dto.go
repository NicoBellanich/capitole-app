package catalog

import (
	"github.com/mytheresa/go-hiring-challenge/domain"
	"github.com/shopspring/decimal"
)

type ResponseListProducts struct {
	Products []ListedProduct `json:"products"`
	Total    int             `json:"total"`
}

type ListedProduct struct {
	Code     string  `json:"code"`
	Price    float64 `json:"price"`
	Category string  `json:"category"`
}

func FromDomainToListedProduct(p domain.Product) ListedProduct {
	return ListedProduct{
		Code:     p.Code,
		Price:    p.Price.InexactFloat64(),
		Category: p.Category.Code,
	}
}

type ResponseGetByCode struct {
	Product Product `json:"product"`
}

type Product struct {
	Code     string    `json:"code"`
	Price    float64   `json:"price"`
	Category string    `json:"category"`
	Variants []Variant `json:"variants"`
}

type Variant struct {
	ProductID uint            `json:"product_id"`
	Name      string          `json:"name"`
	SKU       string          `json:"sku"`
	Price     decimal.Decimal `json:"price"`
}

func FromDomainToProduct(p domain.Product) Product {

	variants := []Variant{}

	for _, v := range p.Variants {
		variantDto := FromDomainToVariant(v)
		variants = append(variants, variantDto)
	}

	return Product{
		Code:     p.Code,
		Price:    p.Price.InexactFloat64(),
		Category: p.Category.Code,
		Variants: variants,
	}
}

func FromDomainToVariant(v domain.Variant) Variant {
	return Variant{
		ProductID: v.ProductID,
		Name:      v.Name,
		SKU:       v.SKU,
		Price:     v.Price,
	}
}
