package repository

import (
	"errors"

	"gin-crud-starter/internal/product"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(item *product.Product) error {
	return r.db.Create(item).Error
}

func (r *Repository) List(limit, offset int) ([]product.Product, int64, error) {
	var items []product.Product
	var total int64

	if err := r.db.Model(&product.Product{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.
		Order("id DESC").
		Limit(limit).
		Offset(offset).
		Find(&items).Error

	return items, total, err
}

func (r *Repository) GetByID(id uint) (product.Product, error) {
	var item product.Product

	err := r.db.First(&item, id).Error
	return item, err
}

func (r *Repository) Update(item *product.Product) error {
	result := r.db.
		Model(&product.Product{}).
		Where("id = ?", item.ID).
		Select("Name", "Description", "PriceCents").
		Updates(item)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *Repository) Delete(id uint) error {
	result := r.db.Delete(&product.Product{}, id)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
