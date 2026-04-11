package usecase

import (
	"context"

	"github.com/RandhoB/Golang_API_Food_CRUD/domain"
)

// foodUsecase mengimplementasikan logika bisnis untuk pengelolaan makanan.
type foodUsecase struct {
	foodRepo domain.FoodRepository
}

// NewFoodUsecase menginisialisasi usecase food.
func NewFoodUsecase(foodRepo domain.FoodRepository) domain.FoodUsecase {
	return &foodUsecase{foodRepo}
}

func (u *foodUsecase) Create(ctx context.Context, food *domain.Food) error {
	return u.foodRepo.Create(ctx, food)
}

func (u *foodUsecase) GetAll(ctx context.Context, limit, offset int) ([]domain.Food, error) {
	return u.foodRepo.GetAll(ctx, limit, offset)
}

func (u *foodUsecase) GetByID(ctx context.Context, id uint) (*domain.Food, error) {
	return u.foodRepo.GetByID(ctx, id)
}

func (u *foodUsecase) Update(ctx context.Context, food *domain.Food) error {
	return u.foodRepo.Update(ctx, food)
}

func (u *foodUsecase) Delete(ctx context.Context, id uint) error {
	return u.foodRepo.Delete(ctx, id)
}
