package repository

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/RandhoB/Golang_API_Food_CRUD/config"
	"github.com/RandhoB/Golang_API_Food_CRUD/domain"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostgresDB(cfg *config.Config) *gorm.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Jakarta",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		panic(err)
	}

	// Connection Pooling
	sqlDB, err := db.DB()
	if err != nil {
		slog.Error("Failed to get sql.DB", "error", err)
		panic(err)
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Auto Migration
	err = db.AutoMigrate(&domain.User{}, &domain.Food{}, &domain.Order{})
	if err != nil {
		slog.Error("Failed to migrate database", "error", err)
		panic(err)
	}

	return db
}
