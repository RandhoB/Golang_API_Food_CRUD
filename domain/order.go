package domain

import "context"

// Order merepresentasikan entitas pesanan yang dibuat oleh pengguna.
type Order struct {
	ID         uint    `json:"id" gorm:"primaryKey" example:"101"`
	UserID     uint    `json:"user_id" example:"1"`
	FoodID     uint    `json:"food_id" example:"10"`
	Quantity   int     `json:"quantity" example:"2"`
	TotalPrice float64 `json:"total_price" example:"150000.0"`
	Status     string  `json:"status" example:"pending"` // Status: pending, paid, delivered, canceled
}

// OrderRepository adalah kontrak untuk menyimpan dan mengambil data pesanan dari database.
type OrderRepository interface {
	// Create menyimpan data pesanan baru ke database.
	Create(ctx context.Context, order *Order) error
	// GetByID mencari pesanan berdasarkan ID uniknya.
	GetByID(ctx context.Context, id uint) (*Order, error)
	// GetByUserID mengambil semua riwayat pesanan milik user tertentu dengan pagination.
	GetByUserID(ctx context.Context, userID uint, limit, offset int) ([]Order, error)
	// UpdateStatus mengubah status pesanan (misalnya dari 'pending' ke 'completed').
	UpdateStatus(ctx context.Context, id uint, status string) error
}

// OrderUsecase adalah kontrak logika bisnis untuk proses pemesanan makanan.
type OrderUsecase interface {
	// Create menangani proses pembuatan pesanan baru, menghitung total harga secara otomatis.
	Create(ctx context.Context, userID uint, foodID uint, quantity int) (*Order, error)
	// GetByUserID mengembalikan histori pesanan dari pengguna yang sedang aktif dengan pagination.
	GetByUserID(ctx context.Context, userID uint, limit, offset int) ([]Order, error)
	// UpdateStatus memproses perubahan status sebuah pesanan.
	UpdateStatus(ctx context.Context, id uint, status string) error
}
