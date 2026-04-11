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
func SetupTestDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to test database")
	}

	// Buat tabel di memori
	db.AutoMigrate(&domain.User{}, &domain.Food{}, &domain.Order{})
	return db
}

// ClearDatabase menghapus semua data dari tabel agar pengetesan konsisten.
func ClearDatabase(db *gorm.DB) {
	db.Exec("DELETE FROM orders")
	db.Exec("DELETE FROM foods")
	db.Exec("DELETE FROM users")
}

// SetupTestRouter merakit seluruh layer aplikasi (Clean Architecture) dengan DB test.
func SetupTestRouter(db *gorm.DB) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()

	// 1. Repository
	userRepo := repository.NewUserRepository(db)
	foodRepo := repository.NewFoodRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	// 2. Usecase
	userUsecase := usecase.NewUserUsecase(userRepo, JWT_SECRET_TEST)
	foodUsecase := usecase.NewFoodUsecase(foodRepo)
	orderUsecase := usecase.NewOrderUsecase(orderRepo, foodRepo)

	// 3. Middleware
	authMiddleware := middleware.AuthMiddleware(JWT_SECRET_TEST)

	// 4. Register Handler
	http.NewUserHandler(r, userUsecase)
	http.NewFoodHandler(r, foodUsecase, authMiddleware)
	http.NewOrderHandler(r, orderUsecase, authMiddleware)

	return r
}
