package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	// Aplikasi
	AppPort string

	// Database
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	// JWT
	JWTSecret      string
	JWTExpireHours int

	// Akun admin awal (dipakai oleh database.SeedAdmin)
	AdminEmail    string
	AdminPassword string
}

func Load() *Config {
	// Baca file .env. Kalau tidak ada (misalnya di server/Docker),
	// aplikasi tetap jalan memakai environment variable sistem.
	if err := godotenv.Load(); err != nil {
		log.Println(".env tidak ditemukan, memakai environment variable sistem")
	}

	expireHours, err := strconv.Atoi(os.Getenv("JWT_EXPIRE_HOURS"))
	if err != nil || expireHours <= 0 {
		expireHours = 24
	}

	return &Config{
		AppPort: getEnv("APP_PORT", "3000"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),

		JWTSecret:      os.Getenv("JWT_SECRET"),
		JWTExpireHours: expireHours,

		AdminEmail:    os.Getenv("ADMIN_EMAIL"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
	}
}

// getEnv mengembalikan nilai environment variable, atau fallback kalau kosong.
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}