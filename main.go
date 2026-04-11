package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/RandhoB/Golang_API_Food_CRUD/config"
	delivery "github.com/RandhoB/Golang_API_Food_CRUD/delivery/http"
	_ "github.com/RandhoB/Golang_API_Food_CRUD/docs"
	"github.com/RandhoB/Golang_API_Food_CRUD/middleware"
	"github.com/RandhoB/Golang_API_Food_CRUD/repository"
	"github.com/RandhoB/Golang_API_Food_CRUD/usecase"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           Food Ordering API
// @version         1.0
// @description     API Server untuk aplikasi pemesanan makanan dengan Clean Architecture.
// @host            localhost:8080
// @BasePath        /

// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization

// main adalah titik awal (entry point) aplikasi.
func main() {
	// 0. Inisialisasi Structured Logging (JSON) untuk monitoring yang lebih baik di production.
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// 1. Memuat konfigurasi aplikasi dari file .env.
	cfg := config.LoadConfig()

	// 2. Membuka koneksi ke Database PostgreSQL dan menjalankan auto-migration.
	db := repository.NewPostgresDB(cfg)

	// 3. Inisialisasi Repository (Layer Data/Akses Database).
	userRepo := repository.NewUserRepository(db)
	foodRepo := repository.NewFoodRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	// 4. Inisialisasi Usecase (Layer Bisnis/Logic Aplikasi).
	userUsecase := usecase.NewUserUsecase(userRepo, cfg.JWTSecret)
	foodUsecase := usecase.NewFoodUsecase(foodRepo)
	orderUsecase := usecase.NewOrderUsecase(orderRepo, foodRepo)

	// 5. Inisialisasi Router Engine (Gin) untuk menangani request HTTP.
	r := gin.Default()

	// 6. Siapkan Middleware JWT untuk memproteksi endpoint privat.
	authMiddleware := middleware.AuthMiddleware(cfg.JWTSecret)

	// Swagger documentation route
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 7. Mendaftarkan Route dan Handler ke Router Gin (Layer Delivery).
	delivery.NewUserHandler(r, userUsecase)
	delivery.NewFoodHandler(r, foodUsecase, authMiddleware)
	delivery.NewOrderHandler(r, orderUsecase, authMiddleware)

	// 8. Konfigurasi HTTP Server untuk mendukung Graceful Shutdown.
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	// Menjalankan server dalam goroutine agar proses utama tidak terblokir.
	go func() {
		slog.Info("Server starting", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server listen error", "error", err)
			os.Exit(1)
		}
	}()

	// Menunggu sinyal interupsi (SIGINT/SIGTERM) untuk mematikan server secara halus.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("Shutting down server...")

	// Memberikan waktu maksimal 5 detik untuk menyelesaikan request yang sedang berjalan sebelum benar-benar mati.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
	}

	slog.Info("Server exiting")
}
