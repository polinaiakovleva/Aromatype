package http

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"aromatype/internal/infrastructure/auth"
	"aromatype/internal/usecase"
)

type noopVerifier struct{}

func (noopVerifier) Verify(_ string) (int64, error) { return 0, nil }

func init() {
	gin.SetMode(gin.TestMode)
}

const testBotToken = "test_bot_token_123"
const testJWTSecret = "test-jwt-secret-that-is-long-enough-32c"

func buildWidgetHash(fields map[string]string, botToken string) string {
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

func setupTestRouter() *gin.Engine {
	jwtSvc := auth.NewService(testJWTSecret)
	webAuthHandler := NewWebAuthHandler(testBotToken, jwtSvc, usecase.AuthVerifier(noopVerifier{}))

	r := gin.New()
	web := r.Group("/api/web")
	web.POST("/auth/telegram", webAuthHandler.Login)

	protected := web.Group("")
	protected.Use(RequireWebAuth(jwtSvc))
	protected.GET("/me", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"telegram_id": webTelegramID(c)})
	})

	return r
}

func validWidgetFields() map[string]string {
	fields := map[string]string{
		"id":         "123456789",
		"first_name": "Test",
		"auth_date":  fmt.Sprintf("%d", time.Now().Unix()),
	}
	fields["hash"] = buildWidgetHash(fields, testBotToken)
	return fields
}

// Test 1: valid widget data → 200 + token
func TestWebAuth_ValidData(t *testing.T) {
	r := setupTestRouter()
	body, _ := json.Marshal(validWidgetFields())

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/web/auth/telegram", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["token"] == nil || resp["token"] == "" {
		t.Fatal("expected non-empty token in response")
	}
}

// Test 2: tampered hash → 401
func TestWebAuth_TamperedHash(t *testing.T) {
	r := setupTestRouter()
	fields := validWidgetFields()
	fields["hash"] = "deadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
	body, _ := json.Marshal(fields)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/web/auth/telegram", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

// Test 3: stale auth_date (> 24h ago) → 401
func TestWebAuth_StaleData(t *testing.T) {
	r := setupTestRouter()
	fields := map[string]string{
		"id":         "123456789",
		"first_name": "Test",
		"auth_date":  fmt.Sprintf("%d", time.Now().Unix()-90000),
	}
	fields["hash"] = buildWidgetHash(fields, testBotToken)
	body, _ := json.Marshal(fields)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/web/auth/telegram", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

// Test 4: protected route with valid JWT → 200, web_telegram_id set
func TestProtected_ValidJWT(t *testing.T) {
	r := setupTestRouter()
	jwtSvc := auth.NewService(testJWTSecret)
	token, err := jwtSvc.Issue(123456789)
	if err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/web/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["telegram_id"] == nil {
		t.Fatal("expected telegram_id in response")
	}
}

// Test 5: protected route with no token → 401
func TestProtected_NoToken(t *testing.T) {
	r := setupTestRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/web/me", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

// Test 6: protected route with expired token → 401
func TestProtected_ExpiredToken(t *testing.T) {
	r := setupTestRouter()

	// Build a token with exp in the past
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "123456789",
		"exp": time.Now().Add(-2 * time.Hour).Unix(),
		"iat": time.Now().Add(-3 * time.Hour).Unix(),
	})
	tokenStr, err := token.SignedString([]byte(testJWTSecret))
	if err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/api/web/me", nil)
	req.Header.Set("Authorization", "Bearer "+tokenStr)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}
