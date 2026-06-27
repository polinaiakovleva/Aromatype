package integration

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestWebCart_NoToken(t *testing.T) {
	resp := getJSON(t, "/api/web/cart", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestWebCart_InvalidToken(t *testing.T) {
	resp := getJSON(t, "/api/web/cart", "garbage-token")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestWebCart_ValidToken(t *testing.T) {
	token := validJWT(30001)
	resp := getJSON(t, "/api/web/cart", token)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
}

func TestWebCart_AddAndGet(t *testing.T) {
	pid := seedPerfume(t, testPool)
	token := validJWT(30002)

	addResp := postJSON(t, "/api/web/cart", token, map[string]int{"perfume_id": pid})
	addResp.Body.Close()
	if addResp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/web/cart: expected 201, got %d", addResp.StatusCode)
	}

	getResp := getJSON(t, "/api/web/cart", token)
	defer getResp.Body.Close()
	if getResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/web/cart: expected 200, got %d", getResp.StatusCode)
	}

	var body map[string]any
	if err := json.NewDecoder(getResp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	items, ok := body["items"].([]any)
	if !ok {
		t.Fatal("expected 'items' array in cart response")
	}
	for _, item := range items {
		m := item.(map[string]any)
		perfume := m["perfume"].(map[string]any)
		if int(perfume["id"].(float64)) == pid {
			return
		}
	}
	t.Fatalf("perfume_id %d not found in cart items", pid)
}
