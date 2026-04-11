package repository

import (
	"fmt"
	"log"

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
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto Migration
	err = db.AutoMigrate(&domain.User{}, &domain.Food{}, &domain.Order{})
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	return db
}
