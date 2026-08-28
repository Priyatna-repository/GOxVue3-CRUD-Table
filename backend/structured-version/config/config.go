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
}

// Struct ini "membungkus" semua konfigurasi jadi 1 objek yang jelas bentuknya,
// ketimbang manggil os.Getenv("DB_HOST") berserakan di banyak file.

func Load() Config {
	if err := godotenv.Load(); err != nil {
		log.Println("tidak menemukan file .env, pakai environment variable sistem")
	}

	return Config{
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
	}
}
