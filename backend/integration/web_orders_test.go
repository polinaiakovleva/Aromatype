package integration

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestCreateOrder_Valid(t *testing.T) {
	pid := seedPerfume(t, testPool)
	token := validJWT(40001)

	body := map[string]any{
		"perfume_id":       pid,
		"amount_cents":     9900,
		"currency":         "RUB",
		"phone":            "+79991234567",
		"email":            "test@example.com",
		"delivery_address": "Москва, ул. Тестовая, д. 1",
	}
	resp := postJSON(t, "/api/web/orders", token, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out["status"] != "pending" {
		t.Fatalf("expected status=pending, got %v", out["status"])
	}
	orderID, ok := out["order_id"].(float64)
	if !ok || orderID <= 0 {
		t.Fatalf("expected order_id > 0, got %v", out["order_id"])
	}
}

func TestCreateOrder_ZeroAmount(t *testing.T) {
	pid := seedPerfume(t, testPool)
	token := validJWT(40002)

	body := map[string]any{
		"perfume_id":   pid,
		"amount_cents": 0,
		"currency":     "RUB",
	}
	resp := postJSON(t, "/api/web/orders", token, body)
	defer resp.Body.Close()
	if resp.StatusCode < 400 {
		t.Fatalf("expected 4xx, got %d", resp.StatusCode)
	}
}

func TestCreateOrder_NoAuth(t *testing.T) {
	body := map[string]any{
		"perfume_id":   1,
		"amount_cents": 9900,
		"currency":     "RUB",
	}
	resp := postJSON(t, "/api/web/orders", "", body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}
