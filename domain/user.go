package domain

import "context"

// User merepresentasikan entitas pengguna dalam sistem.
// Struct ini digunakan baik untuk mapping database (GORM) maupun output JSON.
type User struct {
	ID       uint   `json:"id" gorm:"primaryKey"`
	Name     string `json:"name" binding:"required,max=100"`
	Email    string `json:"email" gorm:"unique" binding:"required,email,max=100"`
	Password string `json:"password" binding:"required,min=6,max=100"` // Password bisa diisi via JSON tapi jangan dikembalikan di response jika memungkinkan
}

// UserRepository mendefinisikan kontrak untuk interaksi data User dengan database.
// Layer Repository harus mengimplementasikan fungsi-fungsi ini.
type UserRepository interface {
	// Create menyimpan data user baru (registrasi) ke database.
	Create(ctx context.Context, user *User) error
	// GetByEmail mencari user berdasarkan alamat email (digunakan saat login).
	GetByEmail(ctx context.Context, email string) (*User, error)
	// GetByID mencari user berdasarkan ID unik.
	GetByID(ctx context.Context, id uint) (*User, error)
}

// UserUsecase mendefinisikan kontrak logika bisnis untuk User.
// Di sinilah proses Login dan Register (termasuk hashing) didefinisikan.
type UserUsecase interface {
	// Register menangani proses pendaftaran akun baru.
	Register(ctx context.Context, user *User) error
	// Login memvalidasi email/password dan mengembalikan token JWT jika sukses.
	Login(ctx context.Context, email, password string) (string, error)
}
