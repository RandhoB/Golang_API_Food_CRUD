package usecase

import (
	"context"
	"errors"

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

// Create memproses pembuatan pesanan baru. Langkahnya meliputi:
// 1. Memeriksa apakah makanan (FoodID) yang dipesan benar-benar ada.
// 2. Menghitung Total Price berdasarkan (Jumlah x Harga Makanan).
// 3. Menyimpan data pesanan dengan status awal 'pending'.
func (u *orderUsecase) Create(ctx context.Context, userID uint, foodID uint, quantity int) (*domain.Order, error) {
	food, err := u.foodRepo.GetByID(ctx, foodID)
	if err != nil {
		return nil, errors.New("food not found")
	}

	totalPrice := float64(quantity) * food.Price

	order := &domain.Order{
		UserID:     userID,
		FoodID:     foodID,
		Quantity:   quantity,
		TotalPrice: totalPrice,
		Status:     "pending",
	}

	if err := u.orderRepo.Create(ctx, order); err != nil {
		return nil, err
	}

	return order, nil
}

// GetByUserID mengambil riwayat pesanan milik pengguna tertentu.
func (u *orderUsecase) GetByUserID(ctx context.Context, userID uint, limit, offset int) ([]domain.Order, error) {
	return u.orderRepo.GetByUserID(ctx, userID, limit, offset)
}

// UpdateStatus memproses pembaruan status pesanan.
func (u *orderUsecase) UpdateStatus(ctx context.Context, id uint, status string) error {
	return u.orderRepo.UpdateStatus(ctx, id, status)
}
