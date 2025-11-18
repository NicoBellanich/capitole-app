package repositories

import (
	"github.com/mytheresa/go-hiring-challenge/domain"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/storage/models"
	"gorm.io/gorm"
)

type CategoriesRepository struct {
	db *gorm.DB
}

func NewCategoriesRepository(db *gorm.DB) *CategoriesRepository {
	return &CategoriesRepository{db: db}
}

func (r *CategoriesRepository) FindAll() ([]domain.Category, error) {
	var ormCats []models.Category

	if err := r.db.Order("name ASC").Find(&ormCats).Error; err != nil {
		return nil, err
	}

	result := make([]domain.Category, len(ormCats))
	for i, c := range ormCats {
		result[i] = c.ToDomain()
	}

	return result, nil
}

func (r *CategoriesRepository) Create(cat *domain.Category) error {
	ormCat := models.FromDomainCategory(cat)
	if err := r.db.Create(&ormCat).Error; err != nil {
		return err
	}
	cat.ID = ormCat.ID
	return nil
}

func (r *CategoriesRepository) FindByCode(code string) (*domain.Category, error) {
	var ormCat models.Category

	err := r.db.
		Where("code = ?", code).
		First(&ormCat).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.NewCategoryNotFound(code)
		}
		return nil, err
	}

	domainCat := ormCat.ToDomain()
	return &domainCat, nil
}
