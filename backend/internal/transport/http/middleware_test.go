package http

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"aromatype/internal/domain"
)

type mockVerifier struct {
	id  int64
	err error
}

func (m *mockVerifier) Verify(_ string) (int64, error) {
	return m.id, m.err
}

func newEngine() *gin.Engine {
	r := gin.New()
	return r
}

func TestCORS_DefaultOrigin(t *testing.T) {
	r := newEngine()
	r.Use(CORS(""))
	r.GET("/ping", func(c *gin.Context) { c.Status(200) })

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	r.ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
		t.Errorf("expected localhost:3000 allowed, got %s", w.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestCORS_Vite(t *testing.T) {
	r := newEngine()
	r.Use(CORS(""))
	r.GET("/ping", func(c *gin.Context) { c.Status(200) })

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	r.ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Errorf("expected localhost:5173 allowed, got %s", w.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestCORS_WebOrigin(t *testing.T) {
	r := newEngine()
	r.Use(CORS("https://aromatype.ru"))
	r.GET("/ping", func(c *gin.Context) { c.Status(200) })

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("Origin", "https://aromatype.ru")
	r.ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Allow-Origin") != "https://aromatype.ru" {
		t.Errorf("expected webOrigin allowed, got %s", w.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestCORS_Options_Returns204(t *testing.T) {
	r := newEngine()
	r.Use(CORS(""))
	r.OPTIONS("/ping", func(c *gin.Context) { c.Status(200) })

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodOptions, "/ping", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected 204, got %d", w.Code)
	}
}

func TestTelegramAuth_Valid(t *testing.T) {
	r := newEngine()
	r.Use(TelegramAuth(&mockVerifier{id: 99}))
	r.GET("/protected", func(c *gin.Context) {
		c.JSON(200, gin.H{"id": telegramID(c)})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("X-Telegram-Init-Data", "valid-data")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestTelegramAuth_Invalid(t *testing.T) {
	r := newEngine()
	r.Use(TelegramAuth(&mockVerifier{err: errors.New("bad")}))
	r.GET("/protected", func(c *gin.Context) { c.Status(200) })

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/protected", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestAdminAuth_Valid(t *testing.T) {
	r := newEngine()
	r.Use(AdminAuth("secret"))
	r.GET("/admin", func(c *gin.Context) { c.Status(200) })

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/admin", nil)
	req.Header.Set("Authorization", "Bearer secret")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestAdminAuth_WrongToken(t *testing.T) {
	r := newEngine()
	r.Use(AdminAuth("secret"))
	r.GET("/admin", func(c *gin.Context) { c.Status(200) })

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/admin", nil)
	req.Header.Set("Authorization", "Bearer wrong")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestAdminAuth_EmptySecret(t *testing.T) {
	r := newEngine()
	r.Use(AdminAuth(""))
	r.GET("/admin", func(c *gin.Context) { c.Status(200) })

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/admin", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503, got %d", w.Code)
	}
}

func TestRespondError_NotFound(t *testing.T) {
	r := newEngine()
	r.GET("/test", func(c *gin.Context) {
		respondError(c, domain.ErrPerfumeNotFound)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestRespondError_BadRequest(t *testing.T) {
	r := newEngine()
	r.GET("/test", func(c *gin.Context) {
		respondError(c, domain.ErrIncompleteSurvey)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestRespondError_Unauthorized(t *testing.T) {
	r := newEngine()
	r.GET("/test", func(c *gin.Context) {
		respondError(c, domain.ErrUnauthorized)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestRespondError_Internal(t *testing.T) {
	r := newEngine()
	r.GET("/test", func(c *gin.Context) {
		respondError(c, errors.New("unexpected"))
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}

func TestRespondError_NotInCart(t *testing.T) {
	r := newEngine()
	r.GET("/test", func(c *gin.Context) {
		respondError(c, domain.ErrNotInCart)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestRespondError_NotInFavorites(t *testing.T) {
	r := newEngine()
	r.GET("/test", func(c *gin.Context) {
		respondError(c, domain.ErrNotInFavorites)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestRespondError_InvalidGender(t *testing.T) {
	r := newEngine()
	r.GET("/test", func(c *gin.Context) {
		respondError(c, domain.ErrInvalidGender)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestTelegramID_FallbackToWebID(t *testing.T) {
	r := newEngine()
	r.GET("/test", func(c *gin.Context) {
		c.Set(ctxWebTelegramID, int64(777))
		id := telegramID(c)
		c.JSON(http.StatusOK, gin.H{"id": id})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}
