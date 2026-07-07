package main

import (
	"aromatype/internal/config"
	"aromatype/internal/infrastructure/auth"
	"aromatype/internal/infrastructure/llm"
	"aromatype/internal/infrastructure/payment"
	"aromatype/internal/infrastructure/postgres"
	"aromatype/internal/infrastructure/telegram"
	transport "aromatype/internal/transport/http"
	"aromatype/internal/usecase"
	"context"
	"log"
	"net/http"
	"time"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Не удалось подключиться к БД: %v", err)
	}
	defer pool.Close()
	log.Println("Подключились к PostgreSQL")

	perfumeRepo := postgres.NewPerfumeRepository(pool)
	cartRepo := postgres.NewCartRepository(pool)
	favoriteRepo := postgres.NewFavoriteRepository(pool)
	orderRepo := postgres.NewOrderRepository(pool)
	aromaUserRepo := postgres.NewAromaTypeRepository(pool)

	verifier := telegram.NewVerifier(cfg.TelegramBotToken)
	recommender := llm.NewClient(cfg.LLMAPIKey, cfg.LLMBaseURL, cfg.LLMModel)

	returnURLBase := cfg.WebOrigin
	if returnURLBase == "" {
		returnURLBase = "http://localhost:5173"
	}

	// PAYMENT_PROVIDER=mock (default) simulates checkout for demo/course purposes.
	// PAYMENT_PROVIDER=yookassa activates the real gateway once the customer has
	// registered a merchant account and set YOOKASSA_SHOP_ID/YOOKASSA_SECRET_KEY.
	var paymentProvider usecase.PaymentProvider = payment.NewMockProvider(returnURLBase)
	if cfg.PaymentProviderType == "yookassa" && cfg.YooKassaShopID != "" && cfg.YooKassaSecretKey != "" {
		paymentProvider = payment.NewYooKassaProvider(cfg.YooKassaShopID, cfg.YooKassaSecretKey)
	}

	catalogService := usecase.NewCatalogService(perfumeRepo)
	recommendationService := usecase.NewRecommendationService(perfumeRepo, recommender)
	cartService := usecase.NewCartService(cartRepo)
	favoriteService := usecase.NewFavoriteService(favoriteRepo)
	orderService := usecase.NewOrderService(orderRepo, paymentProvider, returnURLBase)
	aromaTypeService := usecase.NewAromaTypeService(recommender, aromaUserRepo, perfumeRepo)

	jwtSvc := auth.NewService(cfg.JWTSecret)

	handlers := transport.Handlers{
		Perfume:        transport.NewPerfumeHandler(catalogService),
		Recommendation: transport.NewRecommendationHandler(recommendationService),
		Cart:           transport.NewCartHandler(cartService),
		Favorite:       transport.NewFavoriteHandler(favoriteService),
		Admin:          transport.NewAdminHandler(catalogService),
		AuthVerifier:   verifier,
		AdminSecret:    cfg.AdminSecret,

		WebAuth:   transport.NewWebAuthHandler(cfg.TelegramBotToken, jwtSvc, verifier),
		Order:     transport.NewOrderHandler(orderService),
		AromaType: transport.NewAromaTypeHandler(aromaTypeService),
		JWTSvc:    jwtSvc,
		WebOrigin: cfg.WebOrigin,
	}

	if cfg.TelegramBotToken != "" && cfg.TMABaseURL != "" {
		bot, botErr := telegram.NewBot(cfg.TelegramBotToken, cfg.TMABaseURL)
		if botErr != nil {
			log.Printf("WARNING: Telegram bot не запущен: %v", botErr)
		} else {
			go bot.Start()
		}
	} else {
		log.Println("WARNING: TELEGRAM_BOT_TOKEN или TMA_BASE_URL не заданы — бот не запущен")
	}

	r := transport.NewRouter(handlers)
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 130 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	log.Printf("Сервер запущен на :%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
