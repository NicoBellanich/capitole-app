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

func (r *ProductsRepository) FindPaginatedAndFiltered(params domain.ProductQueryParams) ([]domain.Product, int, error) {

	// Base query
	query := r.db.Model(&models.Product{}).
		Preload("Variants").
		Preload("Category")

	// ---- FILTERS ----

	// Filter by category code
	if params.Category != nil {
		// When using Joins("Category"), GORM aliases the joined table as "Category" (quoted)
		// Postgres requires quoted alias to preserve case, so reference it as "Category"."code" here.
		query = query.Joins("Category").Where("\"Category\".\"code\" = ?", *params.Category)
	}

	// Filter by price < X
	if params.PriceLessThan != nil {
		query = query.Where("products.price < ?", params.PriceLessThan)
	}

	// ---- TOTAL COUNT (without pagination) ----

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// ---- PAGINATION ----

	query = query.
		Offset(params.Offset).
		Limit(params.Limit)

	// ---- EXECUTE ----
	var ormProducts []models.Product
	if err := query.Find(&ormProducts).Error; err != nil {
		return nil, 0, err
	}

	// ---- MAP TO DOMAIN ----
	products := make([]domain.Product, len(ormProducts))
	for i, p := range ormProducts {
		products[i] = p.ToDomain()
	}

	return products, int(total), nil
}

func (r *ProductsRepository) FindByCode(code string) (*domain.Product, error) {
	var ormProduct models.Product

	err := r.db.
		Model(&models.Product{}).
		Preload("Variants").
		Preload("Category").
		Where("code = ?", code).
		First(&ormProduct).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.NewProductNotFound(code)
		}
		return nil, err
	}

	domainProduct := ormProduct.ToDomain()
	return &domainProduct, nil
}
