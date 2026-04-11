package config

import (
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

// Config menyimpan seluruh variabel konfigurasi aplikasi yang diambil dari environment variables.
type Config struct {
	Port       string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
}

// LoadConfig memuat konfigurasi dari file .env (jika ada) dan mengembalikan objek Config.
func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		slog.Warn("No .env file found, using system environment variables")
	}

	return &Config{
		Port:       getEnv("PORT", "8080"),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "food_api"),
		JWTSecret:  getEnv("JWT_SECRET", "secret"),
	}
}

// getEnv adalah helper untuk mengambil nilai environment variable atau menggunakan nilai default jika tidak ditemukan.
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
