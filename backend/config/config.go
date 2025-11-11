package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
	ServerPort string
	UploadDir  string
	PushPlusToken string // PushPlus Token（可选，如果设置了则使用全局token）
}

var AppConfig *Config

func LoadConfig() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using environment variables")
	}

	AppConfig = &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "videos"),
		DBPassword: getEnv("DB_PASSWORD", "Wei012140@"),
		DBName:     getEnv("DB_NAME", "videos"),
		JWTSecret:  getEnv("JWT_SECRET", "your-secret-key-change-this-in-production"),
		ServerPort: getEnv("SERVER_PORT", "8080"),
		UploadDir:  getEnv("UPLOAD_DIR", "./uploads"),
		PushPlusToken: getEnv("PUSHPLUS_TOKEN", ""), // 从环境变量读取，默认为空
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

