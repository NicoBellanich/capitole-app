package models

import (
	"github.com/mytheresa/go-hiring-challenge/domain"
)

type Category struct {
	ID   uint   `gorm:"primaryKey"`
	Code string `gorm:"uniqueIndex;not null"`
	Name string `gorm:"not null"`
}

func (c *Category) TableName() string {
	return "categories"
}

func (c *Category) ToDomain() domain.Category {
	return domain.Category{
		ID:   c.ID,
		Code: c.Code,
		Name: c.Name,
	}
}

func FromDomainCategory(cat *domain.Category) Category {
	return Category{
		ID:   cat.ID,
		Code: cat.Code,
		Name: cat.Name,
	}
}
