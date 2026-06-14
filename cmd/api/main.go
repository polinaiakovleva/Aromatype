package main

import (
	"context"
	"log"

	"aromatype/internal/config"
	"aromatype/internal/infrastructure/llm"
	"aromatype/internal/infrastructure/postgres"
	"aromatype/internal/infrastructure/telegram"
	transport "aromatype/internal/transport/http"
	"aromatype/internal/usecase"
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

	verifier := telegram.NewVerifier(cfg.TelegramBotToken)
	recommender := llm.NewClient(cfg.LLMAPIKey, cfg.LLMBaseURL, cfg.LLMModel)

	catalogService := usecase.NewCatalogService(perfumeRepo)
	recommendationService := usecase.NewRecommendationService(perfumeRepo, recommender)
	cartService := usecase.NewCartService(cartRepo)
	favoriteService := usecase.NewFavoriteService(favoriteRepo)

	handlers := transport.Handlers{
		Perfume:        transport.NewPerfumeHandler(catalogService),
		Recommendation: transport.NewRecommendationHandler(recommendationService),
		Cart:           transport.NewCartHandler(cartService),
		Favorite:       transport.NewFavoriteHandler(favoriteService),
		Admin:          transport.NewAdminHandler(catalogService),
		AuthVerifier:   verifier,
		AdminSecret:    cfg.AdminSecret,
	}


	r := transport.NewRouter(handlers)
	log.Printf("Сервер запущен на :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
