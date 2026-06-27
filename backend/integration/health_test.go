package integration

import (
	"net/http"
	"testing"
)

func TestHealth(t *testing.T) {
	resp := getJSON(t, "/api/v1/health", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}
