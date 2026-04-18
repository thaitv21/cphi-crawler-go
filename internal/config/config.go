package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"

	"cphi-crawler/internal/database"
)

type Config struct {
	LogLevel    string
	BaseURL     string
	OutputDir   string
	Concurrent  int
	CphiCookies string
	DB          database.Config
}

func Load() (*Config, error) {
	_ = godotenv.Load() // load .env if present, ignore if missing

	cfg := &Config{
		LogLevel:    getEnv("LOG_LEVEL", "info"),
		BaseURL:     getEnv("BASE_URL", ""),
		OutputDir:   getEnv("OUTPUT_DIR", "./output"),
		Concurrent:  5,
		CphiCookies: getEnv("CPHI_COOKIES", ""),
		DB: database.Config{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", ""),
			DBName:   getEnv("DB_NAME", "cphi_crawler"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
