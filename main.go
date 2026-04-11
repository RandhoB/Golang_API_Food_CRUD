package main

import (
	"log"

	"github.com/RandhoB/Golang_API_Food_CRUD/config"
	delivery "github.com/RandhoB/Golang_API_Food_CRUD/delivery/http"
	"github.com/RandhoB/Golang_API_Food_CRUD/middleware"
	"github.com/RandhoB/Golang_API_Food_CRUD/repository"
	"github.com/RandhoB/Golang_API_Food_CRUD/usecase"
	"github.com/gin-gonic/gin"
)

// main adalah titik awal (entry point) aplikasi.
// Di sini dilakukan proses "Wiring" atau Dependency Injection untuk merakit layer-layer.
func main() {
	// 1. Load konfigurasi dari .env
	cfg := config.LoadConfig()

	// 2. Hubungkan ke Database PostgreSQL
	db := repository.NewPostgresDB(cfg)

	// 3. Inisialisasi Repository (Layer Data)
	userRepo := repository.NewUserRepository(db)
	foodRepo := repository.NewFoodRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	// 4. Inisialisasi Usecase (Layer Bisnis)
	userUsecase := usecase.NewUserUsecase(userRepo, cfg.JWTSecret)
	foodUsecase := usecase.NewFoodUsecase(foodRepo)
	orderUsecase := usecase.NewOrderUsecase(orderRepo, foodRepo)

	// 5. Inisialisasi Router Engine (Gin)
	r := gin.Default()

	// 6. Siapkan Middleware JWT
	authMiddleware := middleware.AuthMiddleware(cfg.JWTSecret)

	// 7. Daftarkan HTTP Handlers (Layer Delivery)
	delivery.NewUserHandler(r, userUsecase)
	delivery.NewFoodHandler(r, foodUsecase, authMiddleware)
	delivery.NewOrderHandler(r, orderUsecase, authMiddleware)

	// 8. Jalankan Server
	log.Printf("Server starting on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
