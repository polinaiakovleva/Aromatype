package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestWebAuth_Valid(t *testing.T) {
	fields := validWidgetFields(20001, testBotToken)
	resp := postJSON(t, "/api/web/auth/telegram", "", fields)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	token, ok := body["token"].(string)
	if !ok || token == "" {
		t.Fatal("expected non-empty token in response")
	}
}

func TestWebAuth_TamperedHash(t *testing.T) {
	fields := validWidgetFields(20002, testBotToken)
	fields["hash"] = "deadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
	resp := postJSON(t, "/api/web/auth/telegram", "", fields)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestWebAuth_StaleDate(t *testing.T) {
	staleFields := map[string]string{
		"id":         "20003",
		"first_name": "Test",
		"auth_date":  fmt.Sprintf("%d", time.Now().Unix()-90000),
	}
	staleFields["hash"] = buildHashForFields(staleFields, testBotToken)
	resp := postJSON(t, "/api/web/auth/telegram", "", staleFields)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestWebAuth_MissingHash(t *testing.T) {
	fields := map[string]string{
		"id":         "20004",
		"first_name": "Test",
		"auth_date":  fmt.Sprintf("%d", time.Now().Unix()),
	}
	resp := postJSON(t, "/api/web/auth/telegram", "", fields)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}
