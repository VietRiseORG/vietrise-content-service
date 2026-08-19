package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config chứa các biến cấu hình cho dịch vụ
type Config struct {
	Port        string
	DatabaseURL string
	RedisURL    string
}

// LoadConfig tải cấu hình từ biến môi trường hoặc file .env
func LoadConfig() *Config {
	_ = godotenv.Load() // Bỏ qua lỗi nếu không có file .env

	port := os.Getenv("PORT")
	if port == "" {
		port = "8002"
	}

	return &Config{
		Port:        port,
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisURL:    os.Getenv("REDIS_URL"),
	}
}
