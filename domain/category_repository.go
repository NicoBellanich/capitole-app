package domain

type CategoryRepository interface {
	FindAll() ([]Category, error)
	Create(category *Category) error
	FindByCode(code string) (*Category, error)
}
