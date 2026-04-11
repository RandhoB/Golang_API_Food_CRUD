package domain

import "context"

// Food merepresentasikan entitas makanan atau menu yang tersedia.
type Food struct {
	ID          uint    `json:"id" gorm:"primaryKey"`
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description" binding:"required"`
	Price       float64 `json:"price" binding:"required,gt=0"`
}

// FoodRepository adalah kontrak untuk operasi database terkait makanan.
type FoodRepository interface {
	Create(ctx context.Context, food *Food) error
	GetAll(ctx context.Context, limit, offset int) ([]Food, error)
	GetByID(ctx context.Context, id uint) (*Food, error)
	Update(ctx context.Context, food *Food) error
	Delete(ctx context.Context, id uint) error
}

// FoodUsecase adalah kontrak untuk logika bisnis menu makanan.
type FoodUsecase interface {
	Create(ctx context.Context, food *Food) error
	GetAll(ctx context.Context, limit, offset int) ([]Food, error)
	GetByID(ctx context.Context, id uint) (*Food, error)
	Update(ctx context.Context, food *Food) error
	Delete(ctx context.Context, id uint) error
}
