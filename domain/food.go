package domain

import "context"

// Food merepresentasikan entitas makanan atau menu yang tersedia.
type Food struct {
	ID          uint    `json:"id" gorm:"primaryKey" example:"1"`
	Name        string  `json:"name" binding:"required,max=100" example:"Pizza Margherita"`
	Description string  `json:"description" binding:"required,max=255" example:"Klasik Italia dengan saus tomat dan keju mozzarella"`
	Price       float64 `json:"price" binding:"required,gt=0" example:"75000.0"`
}

// FoodRepository adalah kontrak untuk operasi database terkait makanan.
type FoodRepository interface {
	// Create menyimpan data makanan baru ke database.
	Create(ctx context.Context, food *Food) error
	// GetAll mengambil daftar semua makanan dengan dukungan pagination (limit & offset).
	GetAll(ctx context.Context, limit, offset int) ([]Food, error)
	// GetByID mencari satu data makanan berdasarkan ID uniknya.
	GetByID(ctx context.Context, id uint) (*Food, error)
	// Update memperbarui informasi makanan yang sudah ada.
	Update(ctx context.Context, food *Food) error
	// Delete menghapus data makanan dari database berdasarkan ID.
	Delete(ctx context.Context, id uint) error
}

// FoodUsecase adalah kontrak untuk logika bisnis menu makanan.
type FoodUsecase interface {
	// Create melakukan validasi dan pemrosesan sebelum menyimpan makanan baru.
	Create(ctx context.Context, food *Food) error
	// GetAll mengembalikan daftar makanan yang tersedia.
	GetAll(ctx context.Context, limit, offset int) ([]Food, error)
	// GetByID mengambil detail makanan tertentu.
	GetByID(ctx context.Context, id uint) (*Food, error)
	// Update memproses pembaruan data makanan.
	Update(ctx context.Context, food *Food) error
	// Delete memproses penghapusan data makanan.
	Delete(ctx context.Context, id uint) error
}
