package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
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

func createTestOrder(t *testing.T, token string, amountCents int) int {
	t.Helper()
	pid := seedPerfume(t, testPool)
	body := map[string]any{
		"perfume_id":       pid,
		"amount_cents":     amountCents,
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
	return int(out["order_id"].(float64))
}

func TestPayOrder_Valid(t *testing.T) {
	token := validJWT(40010)
	orderID := createTestOrder(t, token, 9900)

	resp := postJSON(t, fmt.Sprintf("/api/web/orders/%d/pay", orderID), token, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out["confirmation_url"] == "" || out["confirmation_url"] == nil {
		t.Fatalf("expected non-empty confirmation_url, got %v", out["confirmation_url"])
	}
}

func TestPayOrder_NotOwner(t *testing.T) {
	owner := validJWT(40011)
	orderID := createTestOrder(t, owner, 9900)

	intruder := validJWT(40012)
	resp := postJSON(t, fmt.Sprintf("/api/web/orders/%d/pay", orderID), intruder, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestPayOrder_NoAuth(t *testing.T) {
	resp := postJSON(t, "/api/web/orders/1/pay", "", nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestWebhook_ConfirmsPayment(t *testing.T) {
	token := validJWT(40013)
	orderID := createTestOrder(t, token, 9900)

	payResp := postJSON(t, fmt.Sprintf("/api/web/orders/%d/pay", orderID), token, nil)
	var payOut map[string]any
	json.NewDecoder(payResp.Body).Decode(&payOut)
	payResp.Body.Close()
	confirmationURL := payOut["confirmation_url"].(string)
	providerRef := confirmationURL[len("https://fake-yookassa.test/pay/"):]

	testPayment.markSucceeded(providerRef)

	webhookBody, _ := json.Marshal(map[string]any{
		"event":  "payment.succeeded",
		"object": map[string]any{"id": providerRef, "status": "succeeded"},
	})
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/web/payments/webhook", bytes.NewReader(webhookBody))
	req.Header.Set("Content-Type", "application/json")
	webhookResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("webhook request: %v", err)
	}
	webhookResp.Body.Close()
	if webhookResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 from webhook, got %d", webhookResp.StatusCode)
	}

	ordersResp := getJSON(t, "/api/web/orders", token)
	defer ordersResp.Body.Close()
	var ordersOut map[string]any
	json.NewDecoder(ordersResp.Body).Decode(&ordersOut)
	orders := ordersOut["orders"].([]any)
	found := false
	for _, o := range orders {
		om := o.(map[string]any)
		if int(om["id"].(float64)) == orderID {
			found = true
			if om["status"] != "paid" {
				t.Fatalf("expected status=paid, got %v", om["status"])
			}
		}
	}
	if !found {
		t.Fatalf("order %d not found in list", orderID)
	}
}
