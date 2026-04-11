package repository

import (
	"context"

	"github.com/RandhoB/Golang_API_Food_CRUD/domain"
	"gorm.io/gorm"
)

// userRepository adalah implementasi nyata dari domain.UserRepository menggunakan GORM.
type userRepository struct {
	db *gorm.DB
}

// NewUserRepository menginisialisasi repository user dengan database yang diberikan.
func NewUserRepository(db *gorm.DB) domain.UserRepository {
	return &userRepository{db}
}

// Create menyimpan user baru ke database PostgreSQL.
// Create menyimpan data user baru ke dalam tabel 'users' (registrasi).
func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// GetByEmail mencari data user berdasarkan kolom email (digunakan untuk login).
func (r *userRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetByID mencari data user berdasarkan ID uniknya.
func (r *userRepository) GetByID(ctx context.Context, id uint) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
