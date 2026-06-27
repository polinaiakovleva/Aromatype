package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestFavorites_NoAuth(t *testing.T) {
	resp := getJSON(t, "/api/web/favorites", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestFavorites_AddRemoveRoundtrip(t *testing.T) {
	pid := seedPerfume(t, testPool)
	token := validJWT(50001)

	// POST — add favorite
	addResp := postJSON(t, "/api/web/favorites", token, map[string]int{"perfume_id": pid})
	addResp.Body.Close()
	if addResp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/web/favorites: expected 201, got %d", addResp.StatusCode)
	}

	// GET — item should appear
	getResp1 := getJSON(t, "/api/web/favorites", token)
	defer getResp1.Body.Close()
	if getResp1.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/web/favorites: expected 200, got %d", getResp1.StatusCode)
	}
	var list1 []map[string]any
	if err := json.NewDecoder(getResp1.Body).Decode(&list1); err != nil {
		t.Fatalf("decode list1: %v", err)
	}
	found := false
	for _, item := range list1 {
		if int(item["id"].(float64)) == pid {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("perfume %d not in favorites after add", pid)
	}

	// DELETE
	delResp := deleteReq(t, fmt.Sprintf("/api/web/favorites/%d", pid), token)
	delResp.Body.Close()
	if delResp.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE /api/web/favorites/%d: expected 204, got %d", pid, delResp.StatusCode)
	}

	// GET — item should be gone
	getResp2 := getJSON(t, "/api/web/favorites", token)
	defer getResp2.Body.Close()
	var list2 []map[string]any
	if err := json.NewDecoder(getResp2.Body).Decode(&list2); err != nil {
		t.Fatalf("decode list2: %v", err)
	}
	for _, item := range list2 {
		if int(item["id"].(float64)) == pid {
			t.Fatalf("perfume %d still in favorites after remove", pid)
		}
	}
}
