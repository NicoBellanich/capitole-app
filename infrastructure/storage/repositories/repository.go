package repositories

import (
	"github.com/mytheresa/go-hiring-challenge/domain"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/storage/models"
	"gorm.io/gorm"
)

// implements domain.ProductRepository
type ProductsRepository struct {
	db *gorm.DB
}

func NewProductsRepository(db *gorm.DB) *ProductsRepository {
	return &ProductsRepository{
		db: db,
	}
}

func (r *ProductsRepository) GetAll() ([]domain.Product, error) {
	var productsORM []models.Product
	if err := r.db.Preload("Variants").Preload("Category").Find(&productsORM).Error; err != nil {
		return nil, err
	}

	// map to domain
	products := make([]domain.Product, len(productsORM))
	for i, m := range productsORM {
		products[i] = m.ToDomain()
	}

	return products, nil
}
