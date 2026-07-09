package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"aromatype/internal/domain"
	"aromatype/internal/usecase"
)

type fakeCartRepo struct{ err error }

func (f *fakeCartRepo) Get(_ context.Context, _ int64) ([]domain.CartItem, error) {
	return nil, f.err
}
func (f *fakeCartRepo) Add(_ context.Context, _ int64, _ int) error       { return f.err }
func (f *fakeCartRepo) Increment(_ context.Context, _ int64, _ int) error { return f.err }
func (f *fakeCartRepo) Decrement(_ context.Context, _ int64, _ int) error { return f.err }
func (f *fakeCartRepo) Remove(_ context.Context, _ int64, _ int) error    { return f.err }

type fakeFavoriteRepo struct{ err error }

func (f *fakeFavoriteRepo) Get(_ context.Context, _ int64) ([]domain.Perfume, error) {
	return nil, f.err
}
func (f *fakeFavoriteRepo) Add(_ context.Context, _ int64, _ int) error    { return f.err }
func (f *fakeFavoriteRepo) Remove(_ context.Context, _ int64, _ int) error { return f.err }

type fakeOrderRepo struct {
	order     domain.Order
	createErr error
	getForErr error
}

func (f *fakeOrderRepo) Create(_ context.Context, _ int64, _ []domain.OrderItemInput, _, _, _, _ string) (domain.Order, error) {
	return f.order, f.createErr
}
func (f *fakeOrderRepo) GetByID(_ context.Context, _ int) (domain.Order, error) { return f.order, nil }
func (f *fakeOrderRepo) GetByIDForUser(_ context.Context, _ int, _ int64) (domain.Order, error) {
	return f.order, f.getForErr
}
func (f *fakeOrderRepo) GetByUser(_ context.Context, _ int64) ([]domain.Order, error) {
	return nil, nil
}
func (f *fakeOrderRepo) GetByProviderRef(_ context.Context, _ string) (domain.Order, error) {
	return f.order, nil
}
func (f *fakeOrderRepo) UpdateStatus(_ context.Context, _ int, _ domain.OrderStatus, _ string) error {
	return nil
}
func (f *fakeOrderRepo) AttachPayment(_ context.Context, _ int, _, _ string) error { return nil }
func (f *fakeOrderRepo) Cancel(_ context.Context, _ int, _ int64) error            { return nil }

type fakePayment struct{}

func (fakePayment) CreatePayment(_ context.Context, _ int64, _, _, _ string, _ map[string]string) (string, string, error) {
	return "https://pay.example/1", "ref-1", nil
}
func (fakePayment) GetPayment(_ context.Context, _ string) (string, map[string]string, error) {
	return "succeeded", nil, nil
}

type fakePerfumeRepo struct {
	getErr error
}

func (f *fakePerfumeRepo) GetAll(_ context.Context) ([]domain.Perfume, error) { return nil, nil }
func (f *fakePerfumeRepo) GetPage(_ context.Context, _, _ int) ([]domain.Perfume, int, error) {
	return nil, 0, nil
}
func (f *fakePerfumeRepo) GetByID(_ context.Context, _ int) (domain.Perfume, error) {
	return domain.Perfume{}, f.getErr
}
func (f *fakePerfumeRepo) Create(_ context.Context, _ domain.Perfume) (int, error) { return 0, nil }
func (f *fakePerfumeRepo) Delete(_ context.Context, _ int) error                   { return nil }

func setupHandlersRouter(perfumeRepo *fakePerfumeRepo) *gin.Engine {
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(ctxTelegramID, int64(555))
		c.Next()
	})

	orderRepo := &fakeOrderRepo{order: domain.Order{
		ID:          1,
		Status:      domain.OrderStatusPending,
		AmountCents: 1000,
		Currency:    "RUB",
	}}
	oh := NewOrderHandler(usecase.NewOrderService(orderRepo, fakePayment{}, "http://localhost:5173"))
	r.POST("/orders", oh.CreateOrder)
	r.GET("/orders", oh.GetOrders)
	r.DELETE("/orders/:id", oh.CancelOrder)
	r.POST("/orders/:id/pay", oh.Pay)
	r.POST("/payments/webhook", oh.Webhook)

	ch := NewCartHandler(usecase.NewCartService(&fakeCartRepo{}))
	r.GET("/cart", ch.Get)
	r.POST("/cart", ch.Add)
	r.POST("/cart/:id/increment", ch.Increment)
	r.POST("/cart/:id/decrement", ch.Decrement)
	r.DELETE("/cart/:id", ch.Remove)

	fh := NewFavoriteHandler(usecase.NewFavoriteService(&fakeFavoriteRepo{}))
	r.GET("/favorites", fh.Get)
	r.POST("/favorites", fh.Add)
	r.DELETE("/favorites/:id", fh.Remove)

	if perfumeRepo == nil {
		perfumeRepo = &fakePerfumeRepo{}
	}
	ph := NewPerfumeHandler(usecase.NewCatalogService(perfumeRepo))
	r.GET("/perfumes", ph.List)
	r.GET("/perfumes/:id", ph.Get)

	return r
}

func do(t *testing.T, r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	var rdr *strings.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	} else {
		rdr = strings.NewReader("")
	}
	req, _ := http.NewRequest(method, path, rdr)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	r.ServeHTTP(w, req)
	return w
}

func TestCartHandlers(t *testing.T) {
	r := setupHandlersRouter(nil)
	cases := []struct {
		name, method, path, body string
		want                     int
	}{
		{"get", http.MethodGet, "/cart", "", http.StatusOK},
		{"add valid", http.MethodPost, "/cart", `{"perfume_id":7}`, http.StatusCreated},
		{"add bad json", http.MethodPost, "/cart", `{`, http.StatusBadRequest},
		{"add zero id", http.MethodPost, "/cart", `{"perfume_id":0}`, http.StatusBadRequest},
		{"increment valid", http.MethodPost, "/cart/7/increment", "", http.StatusNoContent},
		{"increment bad id", http.MethodPost, "/cart/abc/increment", "", http.StatusBadRequest},
		{"decrement valid", http.MethodPost, "/cart/7/decrement", "", http.StatusNoContent},
		{"decrement bad id", http.MethodPost, "/cart/abc/decrement", "", http.StatusBadRequest},
		{"remove valid", http.MethodDelete, "/cart/7", "", http.StatusNoContent},
		{"remove bad id", http.MethodDelete, "/cart/abc", "", http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := do(t, r, tc.method, tc.path, tc.body)
			if w.Code != tc.want {
				t.Fatalf("want %d, got %d: %s", tc.want, w.Code, w.Body.String())
			}
		})
	}
}

func TestFavoriteHandlers(t *testing.T) {
	r := setupHandlersRouter(nil)
	cases := []struct {
		name, method, path, body string
		want                     int
	}{
		{"get", http.MethodGet, "/favorites", "", http.StatusOK},
		{"add valid", http.MethodPost, "/favorites", `{"perfume_id":7}`, http.StatusCreated},
		{"add bad json", http.MethodPost, "/favorites", `{`, http.StatusBadRequest},
		{"add zero id", http.MethodPost, "/favorites", `{"perfume_id":0}`, http.StatusBadRequest},
		{"remove valid", http.MethodDelete, "/favorites/7", "", http.StatusNoContent},
		{"remove bad id", http.MethodDelete, "/favorites/abc", "", http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := do(t, r, tc.method, tc.path, tc.body)
			if w.Code != tc.want {
				t.Fatalf("want %d, got %d: %s", tc.want, w.Code, w.Body.String())
			}
		})
	}
}

func TestOrderHandlers(t *testing.T) {
	r := setupHandlersRouter(nil)
	validBody := `{"items":[{"perfume_id":1,"quantity":2,"amount_cents":500}],"currency":"RUB","phone":"+70000000000","email":"a@b.c","delivery_address":"Somewhere 1"}`
	cases := []struct {
		name, method, path, body string
		want                     int
	}{
		{"create valid", http.MethodPost, "/orders", validBody, http.StatusOK},
		{"create bad json", http.MethodPost, "/orders", `{`, http.StatusBadRequest},
		{"create empty items", http.MethodPost, "/orders", `{"items":[],"currency":"RUB","phone":"1","email":"a","delivery_address":"x"}`, http.StatusBadRequest},
		{"create no currency", http.MethodPost, "/orders", `{"items":[{"perfume_id":1,"quantity":1,"amount_cents":1}],"phone":"1","email":"a","delivery_address":"x"}`, http.StatusBadRequest},
		{"create no phone", http.MethodPost, "/orders", `{"items":[{"perfume_id":1,"quantity":1,"amount_cents":1}],"currency":"RUB","email":"a","delivery_address":"x"}`, http.StatusBadRequest},
		{"create no email", http.MethodPost, "/orders", `{"items":[{"perfume_id":1,"quantity":1,"amount_cents":1}],"currency":"RUB","phone":"1","delivery_address":"x"}`, http.StatusBadRequest},
		{"create no address", http.MethodPost, "/orders", `{"items":[{"perfume_id":1,"quantity":1,"amount_cents":1}],"currency":"RUB","phone":"1","email":"a"}`, http.StatusBadRequest},
		{"get orders", http.MethodGet, "/orders", "", http.StatusOK},
		{"cancel valid", http.MethodDelete, "/orders/1", "", http.StatusOK},
		{"cancel bad id", http.MethodDelete, "/orders/abc", "", http.StatusBadRequest},
		{"pay valid", http.MethodPost, "/orders/1/pay", "", http.StatusOK},
		{"pay bad id", http.MethodPost, "/orders/abc/pay", "", http.StatusBadRequest},
		{"webhook confirm", http.MethodPost, "/payments/webhook", `{"event":"payment.succeeded","object":{"id":"ref-1"}}`, http.StatusOK},
		{"webhook empty body", http.MethodPost, "/payments/webhook", ``, http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := do(t, r, tc.method, tc.path, tc.body)
			if w.Code != tc.want {
				t.Fatalf("want %d, got %d: %s", tc.want, w.Code, w.Body.String())
			}
		})
	}
}

func TestOrderPayNotPending(t *testing.T) {
	orderRepo := &fakeOrderRepo{order: domain.Order{ID: 2, Status: domain.OrderStatusPaid, Currency: "RUB"}}
	oh := NewOrderHandler(usecase.NewOrderService(orderRepo, fakePayment{}, "http://localhost:5173"))
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set(ctxTelegramID, int64(555)); c.Next() })
	r.POST("/orders/:id/pay", oh.Pay)

	w := do(t, r, http.MethodPost, "/orders/2/pay", "")
	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d: %s", w.Code, w.Body.String())
	}
}

func TestPerfumeHandlers(t *testing.T) {
	cases := []struct {
		name, path string
		getErr     error
		want       int
	}{
		{"list", "/perfumes", nil, http.StatusOK},
		{"list paged", "/perfumes?limit=10&offset=0", nil, http.StatusOK},
		{"list bad limit", "/perfumes?limit=abc", nil, http.StatusBadRequest},
		{"get valid", "/perfumes/1", nil, http.StatusOK},
		{"get bad id", "/perfumes/abc", nil, http.StatusBadRequest},
		{"get not found", "/perfumes/1", domain.ErrPerfumeNotFound, http.StatusNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := setupHandlersRouter(&fakePerfumeRepo{getErr: tc.getErr})
			w := do(t, r, http.MethodGet, tc.path, "")
			if w.Code != tc.want {
				t.Fatalf("want %d, got %d: %s", tc.want, w.Code, w.Body.String())
			}
		})
	}
}
