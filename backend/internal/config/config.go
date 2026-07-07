package config

import (
	"fmt"
	"log"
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

	JWTSecret  string
	WebOrigin  string
	TMABaseURL string // Mini App base URL; defaults to WebOrigin if unset

	PaymentProviderType string // "mock" (default) or "yookassa"
	YooKassaShopID      string
	YooKassaSecretKey   string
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
		JWTSecret:        os.Getenv("JWT_SECRET"),
		WebOrigin:        os.Getenv("WEB_ORIGIN"),
		TMABaseURL:       getenv("TMA_BASE_URL", os.Getenv("WEB_ORIGIN")),

		PaymentProviderType: getenv("PAYMENT_PROVIDER", "mock"),
		YooKassaShopID:      os.Getenv("YOOKASSA_SHOP_ID"),
		YooKassaSecretKey:   os.Getenv("YOOKASSA_SECRET_KEY"),
	}
	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET не задан")
	}
	if cfg.WebOrigin == "" {
		log.Println("WARNING: WEB_ORIGIN не задан, CORS будет разрешён только для localhost")
	}
	if cfg.PaymentProviderType == "yookassa" && (cfg.YooKassaShopID == "" || cfg.YooKassaSecretKey == "") {
		log.Println("WARNING: PAYMENT_PROVIDER=yookassa, но YOOKASSA_SHOP_ID/YOOKASSA_SECRET_KEY не заданы — используется mock-провайдер")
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
	name := os.Getenv("DB_NAME")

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
