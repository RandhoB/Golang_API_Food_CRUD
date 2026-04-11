package repository

import (
	"context"

	"github.com/RandhoB/Golang_API_Food_CRUD/domain"
	"gorm.io/gorm"
)

// foodRepository mengimplementasikan domain.FoodRepository menggunakan GORM.
type foodRepository struct {
	db *gorm.DB
}

// NewFoodRepository menginisialisasi repository food.
func NewFoodRepository(db *gorm.DB) domain.FoodRepository {
	return &foodRepository{db}
}

// Create menambahkan data makanan baru ke database.
func (r *foodRepository) Create(ctx context.Context, food *domain.Food) error {
	return r.db.WithContext(ctx).Create(food).Error
}

func (r *foodRepository) GetAll(ctx context.Context, limit, offset int) ([]domain.Food, error) {
	var foods []domain.Food
	err := r.db.WithContext(ctx).Limit(limit).Offset(offset).Find(&foods).Error
	return foods, err
}

func (r *foodRepository) GetByID(ctx context.Context, id uint) (*domain.Food, error) {
	var food domain.Food
	err := r.db.WithContext(ctx).First(&food, id).Error
	if err != nil {
		return nil, err
	}
	return &food, nil
}

func (r *foodRepository) Update(ctx context.Context, food *domain.Food) error {
	return r.db.WithContext(ctx).Save(food).Error
}

func (r *foodRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&domain.Food{}, id).Error
}
