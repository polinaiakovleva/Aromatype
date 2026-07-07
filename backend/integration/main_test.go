package integration

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"aromatype/internal/domain"
	"aromatype/internal/infrastructure/auth"
	"aromatype/internal/infrastructure/llm"
	"aromatype/internal/infrastructure/postgres"
	"aromatype/internal/infrastructure/telegram"
	transport "aromatype/internal/transport/http"
	"aromatype/internal/usecase"
)

var (
	srv              *httptest.Server
	testPool         *pgxpool.Pool
	jwtSvc           *auth.Service
	testPayment      *fakePaymentProvider
	testBotToken     string
	testAdminToken   string
	testJWTSecretStr string
)

func TestMain(m *testing.M) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		fmt.Println("TEST_DATABASE_URL not set — skipping integration tests")
		os.Exit(0)
	}

	gin.SetMode(gin.TestMode)

	var err error
	testPool, err = pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatalf("pool: %v", err)
	}

	applyMigrations(testPool)
	srv = startTestServer(testPool)

	code := m.Run()
	srv.Close()
	testPool.Close()
	os.Exit(code)
}

func applyMigrations(p *pgxpool.Pool) {
	entries, err := os.ReadDir("../migrations")
	if err != nil {
		log.Fatalf("read migrations dir: %v", err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		data, err := os.ReadFile("../migrations/" + name)
		if err != nil {
			log.Fatalf("read migration %s: %v", name, err)
		}
		if _, err := p.Exec(context.Background(), string(data)); err != nil {
			log.Fatalf("apply migration %s: %v", name, err)
		}
	}
}

func startTestServer(p *pgxpool.Pool) *httptest.Server {
	testJWTSecretStr = os.Getenv("JWT_SECRET")
	if testJWTSecretStr == "" {
		testJWTSecretStr = "test-secret-32-chars-xxxxxxxxxxxxxxx"
	}
	testBotToken = os.Getenv("TELEGRAM_BOT_TOKEN")
	if testBotToken == "" {
		testBotToken = "0:test"
	}
	testAdminToken = os.Getenv("ADMIN_TOKEN")
	if testAdminToken == "" {
		testAdminToken = "test-admin-token"
	}

	jwtSvc = auth.NewService(testJWTSecretStr)

	perfumeRepo := postgres.NewPerfumeRepository(p)
	cartRepo := postgres.NewCartRepository(p)
	favoriteRepo := postgres.NewFavoriteRepository(p)
	orderRepo := postgres.NewOrderRepository(p)
	aromaUserRepo := postgres.NewAromaTypeRepository(p)

	verifier := telegram.NewVerifier(testBotToken)
	recommender := llm.NewClient("", "http://localhost:1", "gpt-4o-mini")

	catalogService := usecase.NewCatalogService(perfumeRepo)
	recommendationService := usecase.NewRecommendationService(perfumeRepo, recommender)
	cartService := usecase.NewCartService(cartRepo)
	favoriteService := usecase.NewFavoriteService(favoriteRepo)
	testPayment = newFakePaymentProvider()
	orderService := usecase.NewOrderService(orderRepo, testPayment, "http://localhost:5173")
	aromaTypeService := usecase.NewAromaTypeService(&stubAromaExplainer{}, aromaUserRepo, perfumeRepo)

	handlers := transport.Handlers{
		Perfume:        transport.NewPerfumeHandler(catalogService),
		Recommendation: transport.NewRecommendationHandler(recommendationService),
		Cart:           transport.NewCartHandler(cartService),
		Favorite:       transport.NewFavoriteHandler(favoriteService),
		Admin:          transport.NewAdminHandler(catalogService),
		AromaType:      transport.NewAromaTypeHandler(aromaTypeService),
		AuthVerifier:   verifier,
		AdminSecret:    testAdminToken,
		WebAuth:        transport.NewWebAuthHandler(testBotToken, jwtSvc, verifier),
		Order:          transport.NewOrderHandler(orderService),
		JWTSvc:         jwtSvc,
		WebOrigin:      "",
	}

	return httptest.NewServer(transport.NewRouter(handlers))
}

// stubAromaExplainer is a test double that returns a fixed valid explanation.
type stubAromaExplainer struct{}

func (s *stubAromaExplainer) ExplainAromaType(_ context.Context, aromaType string, _ []string) (domain.AromaExplanation, error) {
	return domain.AromaExplanation{
		Explanation: "Test explanation for " + aromaType + ".",
		Families:    []string{"woody", "citrus", "floral"},
	}, nil
}

// --- Fixture helpers ---

func seedPerfume(t *testing.T, p *pgxpool.Pool) int {
	t.Helper()
	var id int
	err := p.QueryRow(context.Background(),
		`INSERT INTO perfumes (name, brand, price, gender, accords, notes_top, notes_middle, notes_base)
		 VALUES ($1, $2, $3, $4, $5, $5, $5, $5) RETURNING id`,
		"Integration Perfume", "Test Brand", 9900, "унисекс", []string{},
	).Scan(&id)
	if err != nil {
		t.Fatalf("seedPerfume: %v", err)
	}
	return id
}

func validJWT(telegramID int64) string {
	token, err := jwtSvc.Issue(telegramID)
	if err != nil {
		panic(fmt.Sprintf("validJWT: %v", err))
	}
	return token
}

func validWidgetFields(telegramID int64, botToken string) map[string]string {
	fields := map[string]string{
		"id":         fmt.Sprintf("%d", telegramID),
		"first_name": "Test",
		"auth_date":  fmt.Sprintf("%d", time.Now().Unix()),
	}
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+fields[k])
	}
	dataCheckString := strings.Join(parts, "\n")

	h := sha256.New()
	h.Write([]byte(botToken))
	secretKey := h.Sum(nil)

	mac := hmac.New(sha256.New, secretKey)
	mac.Write([]byte(dataCheckString))
	fields["hash"] = hex.EncodeToString(mac.Sum(nil))
	return fields
}

func buildHashForFields(fields map[string]string, botToken string) string {
	keys := make([]string, 0, len(fields))
	for k := range fields {
		if k != "hash" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+fields[k])
	}
	dataCheckString := strings.Join(parts, "\n")
	h := sha256.New()
	h.Write([]byte(botToken))
	secretKey := h.Sum(nil)
	mac := hmac.New(sha256.New, secretKey)
	mac.Write([]byte(dataCheckString))
	return hex.EncodeToString(mac.Sum(nil))
}

// --- HTTP helpers ---

func getJSON(t *testing.T, path, token string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, srv.URL+path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	return resp
}

func postJSON(t *testing.T, path, token string, body any) *http.Response {
	t.Helper()
	data, _ := json.Marshal(body)
	req, _ := http.NewRequest(http.MethodPost, srv.URL+path, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	return resp
}

func deleteReq(t *testing.T, path, token string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodDelete, srv.URL+path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("DELETE %s: %v", path, err)
	}
	return resp
}
