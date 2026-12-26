package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds runtime configuration for Lifetime.
type Config struct {
	Port      string
	DBPath    string
	JWTSecret string
	HotReload bool
}

// Load reads environment variables (with optional .env) and applies safe defaults.
func Load() Config {
	_ = godotenv.Load()

	hotReload := strings.EqualFold(getEnv("HOT_RELOAD", "true"), "true")
	if strings.EqualFold(os.Getenv("APP_ENV"), "production") && os.Getenv("HOT_RELOAD") == "" {
		hotReload = false
	}

	return Config{
		Port:      getEnv("PORT", "3000"),
		DBPath:    getEnv("LIFETIME_DB_PATH", "storage/lifetime.db"),
		JWTSecret: getEnv("JWT_SECRET", "lifetime-dev-secret-change-me"),
		HotReload: hotReload,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
