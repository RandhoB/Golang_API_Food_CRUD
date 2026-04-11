package usecase

import (
	"context"

	"github.com/RandhoB/Golang_API_Food_CRUD/domain"
)

// orderUsecase mengorganisir logika pembuatan pesanan (Order).
type orderUsecase struct {
	orderRepo domain.OrderRepository
	foodRepo  domain.FoodRepository
}

// NewOrderUsecase menginisialisasi usecase order dengan repository order dan food.
func NewOrderUsecase(orderRepo domain.OrderRepository, foodRepo domain.FoodRepository) domain.OrderUsecase {
	return &orderUsecase{orderRepo, foodRepo}
}

// Create memproses pesanan baru: mengambil harga makanan, menghitung total, 
// dan menyimpan pesanan dengan status 'pending'.
func (u *orderUsecase) Create(ctx context.Context, userID uint, foodID uint, quantity int) (*domain.Order, error) {
	food, err := u.foodRepo.GetByID(ctx, foodID)
	if err != nil {
		return nil, err
	}

	totalPrice := food.Price * float64(quantity)

	order := &domain.Order{
		UserID:     userID,
		TotalPrice: totalPrice,
		Status:     "pending",
	}

	err = u.orderRepo.Create(ctx, order)
	if err != nil {
		return nil, err
	}

	return order, nil
}

// GetByUserID mengambil daftar pesanan berdasarkan ID pengguna dengan dukungan pagination.
func (u *orderUsecase) GetByUserID(ctx context.Context, userID uint, limit, offset int) ([]domain.Order, error) {
	return u.orderRepo.GetByUserID(ctx, userID, limit, offset)
}

// UpdateStatus memperbarui status pesanan (misalnya: 'completed' atau 'cancelled').
func (u *orderUsecase) UpdateStatus(ctx context.Context, id uint, status string) error {
	return u.orderRepo.UpdateStatus(ctx, id, status)
}
