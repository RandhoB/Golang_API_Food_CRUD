package domain

import "context"

// Order merepresentasikan entitas pesanan yang dibuat oleh pengguna.
type Order struct {
	ID         uint    `json:"id" gorm:"primaryKey"`
	UserID     uint    `json:"user_id"`
	TotalPrice float64 `json:"total_price"`
	Status     string  `json:"status"` // Status: pending, paid, delivered, canceled
}

// OrderRepository adalah kontrak untuk menyimpan dan mengambil data pesanan dari database.
type OrderRepository interface {
	Create(ctx context.Context, order *Order) error
	GetByID(ctx context.Context, id uint) (*Order, error)
	GetByUserID(ctx context.Context, userID uint, limit, offset int) ([]Order, error)
	UpdateStatus(ctx context.Context, id uint, status string) error
}

// OrderUsecase adalah kontrak logika bisnis untuk proses pemesanan makanan.
type OrderUsecase interface {
	// Create menangani proses pembuatan pesanan baru, menghitung total harga secara otomatis.
	Create(ctx context.Context, userID uint, foodID uint, quantity int) (*Order, error)
	GetByUserID(ctx context.Context, userID uint, limit, offset int) ([]Order, error)
	UpdateStatus(ctx context.Context, id uint, status string) error
}
