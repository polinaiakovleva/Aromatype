package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestListPerfumes(t *testing.T) {
	resp := getJSON(t, "/api/v1/perfumes?limit=10", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if _, ok := body["total"]; !ok {
		t.Fatal("expected 'total' field in paginated response")
	}
}

func TestGetPerfume(t *testing.T) {
	id := seedPerfume(t, testPool)

	resp := getJSON(t, fmt.Sprintf("/api/v1/perfumes/%d", id), "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["name"] != "Integration Perfume" {
		t.Fatalf("unexpected name: %v", body["name"])
	}
}

func TestGetPerfume_NotFound(t *testing.T) {
	resp := getJSON(t, "/api/v1/perfumes/99999", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if _, ok := body["detail"]; !ok {
		t.Fatal("expected 'detail' in error response")
	}
}
