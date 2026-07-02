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
		"items": []map[string]any{
			{"perfume_id": pid, "quantity": 2, "amount_cents": 19800},
		},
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

func TestCreateOrder_MultipleItems_OneOrder(t *testing.T) {
	pid1 := seedPerfume(t, testPool)
	pid2 := seedPerfume(t, testPool)
	token := validJWT(40004)

	body := map[string]any{
		"items": []map[string]any{
			{"perfume_id": pid1, "quantity": 1, "amount_cents": 9900},
			{"perfume_id": pid2, "quantity": 1, "amount_cents": 9900},
		},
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

	getResp := getJSON(t, "/api/web/orders", token)
	defer getResp.Body.Close()
	var list struct {
		Orders []struct {
			ID    float64          `json:"id"`
			Items []map[string]any `json:"items"`
		} `json:"orders"`
	}
	if err := json.NewDecoder(getResp.Body).Decode(&list); err != nil {
		t.Fatalf("decode orders: %v", err)
	}
	orderID := out["order_id"].(float64)
	found := false
	for _, o := range list.Orders {
		if o.ID == orderID {
			found = true
			if len(o.Items) != 2 {
				t.Fatalf("expected 2 items in one order, got %d", len(o.Items))
			}
		}
	}
	if !found {
		t.Fatalf("created order %v not found in list", orderID)
	}
}

func TestCreateOrder_ZeroAmount(t *testing.T) {
	pid := seedPerfume(t, testPool)
	token := validJWT(40002)

	body := map[string]any{
		"items": []map[string]any{
			{"perfume_id": pid, "quantity": 1, "amount_cents": 0},
		},
		"currency":         "RUB",
		"phone":            "+79991234567",
		"email":            "test@example.com",
		"delivery_address": "Москва, ул. Тестовая, д. 1",
	}
	resp := postJSON(t, "/api/web/orders", token, body)
	defer resp.Body.Close()
	if resp.StatusCode < 400 {
		t.Fatalf("expected 4xx, got %d", resp.StatusCode)
	}
}

func TestCreateOrder_NoAuth(t *testing.T) {
	body := map[string]any{
		"items": []map[string]any{
			{"perfume_id": 1, "quantity": 1, "amount_cents": 9900},
		},
		"currency": "RUB",
	}
	resp := postJSON(t, "/api/web/orders", "", body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}
