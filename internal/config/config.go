package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	DatabaseURL    string
	LLMAPIKey      string
	AllowedOrigins []string
}

// Load reads environment variables, using a local .env file if one exists.
func Load() Config {
	_ = godotenv.Load()
	return Config{
		Port:           get("PORT", "8080"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		LLMAPIKey:      os.Getenv("LLM_API_KEY"),
		AllowedOrigins: strings.Split(get("ALLOWED_ORIGINS", "http://localhost:5173"), ","),
	}
}

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
