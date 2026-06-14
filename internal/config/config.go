package config

import (
	"fmt"
	"os"
)


type Config struct {
	Port string

	// PostgreSQL
	DatabaseURL string

	TelegramBotToken string

	LLMAPIKey  string
	LLMBaseURL string
	LLMModel   string

	// Админ-доступ
	AdminSecret string
}

func Load() *Config {
	cfg := &Config{
		Port:             getenv("PORT", "8080"),
		DatabaseURL:      buildDatabaseURL(),
		TelegramBotToken: os.Getenv("TELEGRAM_BOT_TOKEN"),
		LLMAPIKey:        os.Getenv("LLM_API_KEY"),
		LLMBaseURL:       getenv("LLM_BASE_URL", "https://api.openai.com/v1"),
		LLMModel:         getenv("LLM_MODEL", "gpt-4o-mini"),
		AdminSecret:      os.Getenv("ADMIN_SECRET"),
	}
	return cfg
}

// buildDatabaseURL собирает строку подключения для pgx.
func buildDatabaseURL() string {
	if url := os.Getenv("DATABASE_URL"); url != "" {
		return url
	}

	host := getenv("DB_HOST", "localhost")
	port := getenv("DB_PORT", "5432")
	user := getenv("DB_USER", "postgres")
	password := os.Getenv("DB_PASSWORD")
	name := getenv("DB_NAME", "aromatype")

	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		user, password, host, port, name,
	)
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
