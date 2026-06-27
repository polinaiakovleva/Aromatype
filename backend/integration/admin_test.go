package integration

import (
	"net/http"
	"testing"
)

func TestAdminCreatePerfume_Valid(t *testing.T) {
	body := map[string]any{
		"name":  "Admin Test Perfume",
		"brand": "Admin Brand",
		"price": 5000,
	}
	resp := postJSON(t, "/admin/perfumes", testAdminToken, body)
	defer resp.Body.Close()
	// postJSON sets Authorization: Bearer testAdminToken
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
}

func TestAdminCreatePerfume_NoAuth(t *testing.T) {
	body := map[string]any{
		"name":  "Unauthorized Perfume",
		"brand": "Brand",
	}
	resp := postJSON(t, "/admin/perfumes", "", body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}
