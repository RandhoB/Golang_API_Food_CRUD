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
	"github.com/RandhoB/Golang_API_Food_CRUD/middleware"
	"github.com/RandhoB/Golang_API_Food_CRUD/repository"
	"github.com/RandhoB/Golang_API_Food_CRUD/usecase"
	"github.com/gin-gonic/gin"
)

// main adalah titik awal (entry point) aplikasi.
func main() {
	// 0. Initialize Structured Logging (JSON)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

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

	// 8. Setup HTTP Server for Graceful Shutdown
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	// Run server in a goroutine
	go func() {
		slog.Info("Server starting", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server listen error", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("Shutting down server...")

	// The context is used to inform the server it has 5 seconds to finish
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
	}

	slog.Info("Server exiting")
}
