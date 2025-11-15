package domain

// outbound port
type ProductRepository interface {
	GetAll() ([]Product, error)
}
