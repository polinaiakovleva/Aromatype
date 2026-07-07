package payment

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestProvider(server *httptest.Server) *YooKassaProvider {
	return &YooKassaProvider{
		shopID:    "test-shop",
		secretKey: "test-secret",
		baseURL:   server.URL,
		http:      server.Client(),
	}
}

func TestYooKassa_CreatePayment(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/payments" || r.Method != http.MethodPost {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Idempotence-Key") == "" {
			t.Fatalf("missing Idempotence-Key header")
		}
		user, pass, ok := r.BasicAuth()
		if !ok || user != "test-shop" || pass != "test-secret" {
			t.Fatalf("missing or wrong basic auth")
		}
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		amount := body["amount"].(map[string]any)
		if amount["value"] != "99.00" {
			t.Fatalf("expected amount 99.00, got %v", amount["value"])
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"id":     "payment-123",
			"status": "pending",
			"confirmation": map[string]any{
				"type":             "redirect",
				"confirmation_url": "https://yookassa.ru/checkout/payment-123",
			},
		})
	}))
	defer server.Close()

	provider := newTestProvider(server)
	url, ref, err := provider.CreatePayment(context.Background(), 9900, "RUB", "Заказ №1", "https://example.com/orders", map[string]string{"order_id": "1"})
	if err != nil {
		t.Fatalf("CreatePayment: %v", err)
	}
	if url != "https://yookassa.ru/checkout/payment-123" {
		t.Fatalf("unexpected confirmation url: %s", url)
	}
	if ref != "payment-123" {
		t.Fatalf("unexpected provider ref: %s", ref)
	}
}

func TestYooKassa_GetPayment(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/payments/payment-123" || r.Method != http.MethodGet {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"id":       "payment-123",
			"status":   "succeeded",
			"metadata": map[string]string{"order_id": "1"},
		})
	}))
	defer server.Close()

	provider := newTestProvider(server)
	status, metadata, err := provider.GetPayment(context.Background(), "payment-123")
	if err != nil {
		t.Fatalf("GetPayment: %v", err)
	}
	if status != "succeeded" {
		t.Fatalf("expected status=succeeded, got %s", status)
	}
	if metadata["order_id"] != "1" {
		t.Fatalf("expected metadata order_id=1, got %v", metadata)
	}
}

func TestYooKassa_ErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"type":"error","description":"invalid credentials"}`))
	}))
	defer server.Close()

	provider := newTestProvider(server)
	if _, _, err := provider.CreatePayment(context.Background(), 9900, "RUB", "x", "https://example.com", nil); err == nil {
		t.Fatal("expected error for 401 response")
	}
}
