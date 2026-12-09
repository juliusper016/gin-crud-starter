package product

import "time"

type Product struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" binding:"required,max=160" gorm:"size:160;not null;index"`
	Description string    `json:"description" binding:"max=5000" gorm:"type:text"`
	PriceCents  int64     `json:"price_cents" binding:"gte=0" gorm:"not null;check:price_cents >= 0"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateProductInput struct {
	Name        string `json:"name" binding:"required,max=160"`
	Description string `json:"description" binding:"max=5000"`
	PriceCents  int64  `json:"price_cents" binding:"gte=0"`
}

type UpdateProductInput struct {
	Name        string `json:"name" binding:"required,max=160"`
	Description string `json:"description" binding:"max=5000"`
	PriceCents  int64  `json:"price_cents" binding:"gte=0"`
}
