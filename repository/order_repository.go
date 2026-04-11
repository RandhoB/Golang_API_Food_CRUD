package repository

import (
	"context"

	"github.com/RandhoB/Golang_API_Food_CRUD/domain"
	"gorm.io/gorm"
)

// orderRepository mengimplementasikan domain.OrderRepository menggunakan GORM.
type orderRepository struct {
	db *gorm.DB
}

// NewOrderRepository menginisialisasi repository order.
func NewOrderRepository(db *gorm.DB) domain.OrderRepository {
	return &orderRepository{db}
}

// Create menyimpan data pesanan baru ke database.
func (r *orderRepository) Create(ctx context.Context, order *domain.Order) error {
	return r.db.WithContext(ctx).Create(order).Error
}

// GetByID mengambil detail satu pesanan berdasarkan ID-nya.
func (r *orderRepository) GetByID(ctx context.Context, id uint) (*domain.Order, error) {
	var order domain.Order
	err := r.db.WithContext(ctx).First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// GetByUserID mengambil seluruh daftar pesanan milik satu pengguna tertentu.
func (r *orderRepository) GetByUserID(ctx context.Context, userID uint, limit, offset int) ([]domain.Order, error) {
	var orders []domain.Order
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Limit(limit).Offset(offset).Find(&orders).Error
	return orders, err
}

// UpdateStatus memperbarui kolom 'status' pada data pesanan (misal: 'pending', 'completed', 'cancelled').
func (r *orderRepository) UpdateStatus(ctx context.Context, id uint, status string) error {
	return r.db.WithContext(ctx).Model(&domain.Order{}).Where("id = ?", id).Update("status", status).Error
}
