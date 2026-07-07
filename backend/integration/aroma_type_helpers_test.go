package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"aromatype/internal/domain"
	"aromatype/internal/infrastructure/auth"
	"aromatype/internal/infrastructure/payment"
	"aromatype/internal/infrastructure/postgres"
	"aromatype/internal/infrastructure/telegram"
	"aromatype/internal/infrastructure/llm"
	transport "aromatype/internal/transport/http"
	"aromatype/internal/usecase"
)

// failingExplainer always returns an error — used to test fallback path.
type failingExplainer struct{}

func (f *failingExplainer) ExplainAromaType(_ context.Context, _ string, _ []string) (domain.AromaExplanation, error) {
	return domain.AromaExplanation{}, fmt.Errorf("LLM unavailable")
}

// startAromaTestServer creates a disposable test server with the given explainer.
func startAromaTestServer(t *testing.T, explainer usecase.AromaExplainer) *httptest.Server {
	t.Helper()
	gin.SetMode(gin.TestMode)

	localJWT := auth.NewService(testJWTSecretStr)

	perfumeRepo := postgres.NewPerfumeRepository(testPool)
	cartRepo := postgres.NewCartRepository(testPool)
	favoriteRepo := postgres.NewFavoriteRepository(testPool)
	orderRepo := postgres.NewOrderRepository(testPool)
	aromaUserRepo := postgres.NewAromaTypeRepository(testPool)

	verifier := telegram.NewVerifier(testBotToken)
	recommender := llm.NewClient("", "http://localhost:1", "gpt-4o-mini")

	handlers := transport.Handlers{
		Perfume:        transport.NewPerfumeHandler(usecase.NewCatalogService(perfumeRepo)),
		Recommendation: transport.NewRecommendationHandler(usecase.NewRecommendationService(perfumeRepo, recommender)),
		Cart:           transport.NewCartHandler(usecase.NewCartService(cartRepo)),
		Favorite:       transport.NewFavoriteHandler(usecase.NewFavoriteService(favoriteRepo)),
		Admin:          transport.NewAdminHandler(usecase.NewCatalogService(perfumeRepo)),
		AromaType:      transport.NewAromaTypeHandler(usecase.NewAromaTypeService(explainer, aromaUserRepo, perfumeRepo)),
		AuthVerifier:   verifier,
		AdminSecret:    testAdminToken,
		WebAuth:        transport.NewWebAuthHandler(testBotToken, localJWT, verifier),
		Order:          transport.NewOrderHandler(usecase.NewOrderService(orderRepo, payment.NewStubProvider(), "http://localhost:5173")),
		JWTSvc:         localJWT,
		WebOrigin:      "",
	}

	return httptest.NewServer(transport.NewRouter(handlers))
}

// postJSONTo is like postJSON but sends to an explicit URL (not the global srv).
func postJSONTo(t *testing.T, url, token string, body any) *http.Response {
	t.Helper()
	data, _ := json.Marshal(body)
	req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	return resp
}
