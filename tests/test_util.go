package test

import (
	"github.com/RandhoB/Golang_API_Food_CRUD/delivery/http"
	"github.com/RandhoB/Golang_API_Food_CRUD/domain"
	"github.com/RandhoB/Golang_API_Food_CRUD/middleware"
	"github.com/RandhoB/Golang_API_Food_CRUD/repository"
	"github.com/RandhoB/Golang_API_Food_CRUD/usecase"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

const JWT_SECRET_TEST = "testsecret"

// SetupTestDB inisialisasi database SQLite in-memory untuk pengujian.
// Menggunakan SQLite memungkinkan pengujian yang cepat, terisolasi, dan tidak mengganggu database asli.
func SetupTestDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to test database")
	}

	// Buat tabel di memori secara otomatis sebelum testing dijalankan.
	db.AutoMigrate(&domain.User{}, &domain.Food{}, &domain.Order{})
	return db
}

// ClearDatabase menghapus semua data dari tabel agar setiap skenario pengetesan berjalan secara konsisten dan independen.
func ClearDatabase(db *gorm.DB) {
	db.Exec("DELETE FROM orders")
	db.Exec("DELETE FROM foods")
	db.Exec("DELETE FROM users")
}

// SetupTestRouter merakit seluruh layer aplikasi (Clean Architecture) dengan DB test untuk keperluan HTTP Testing.
func SetupTestRouter(db *gorm.DB) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()

	// 1. Inisialisasi Repository dengan DB in-memory.
	userRepo := repository.NewUserRepository(db)
	foodRepo := repository.NewFoodRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	// 2. Inisialisasi Usecase.
	userUsecase := usecase.NewUserUsecase(userRepo, JWT_SECRET_TEST)
	foodUsecase := usecase.NewFoodUsecase(foodRepo)
	orderUsecase := usecase.NewOrderUsecase(orderRepo, foodRepo)

	// 3. Inisialisasi Middleware dengan secret key khusus testing.
	authMiddleware := middleware.AuthMiddleware(JWT_SECRET_TEST)

	// 4. Mendaftarkan HTTP Handlers ke Gin Engine.
	http.NewUserHandler(r, userUsecase)
	http.NewFoodHandler(r, foodUsecase, authMiddleware)
	http.NewOrderHandler(r, orderUsecase, authMiddleware)

	return r
}
