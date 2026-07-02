package integration

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

var amplifierAnswers = map[string]string{
	"skin_feel":           "oily",
	"temperature":         "warm",
	"fragrance_longevity": "strong_all_day",
	"skin_reaction":       "no",
	"hair_color":          "dark",
	"body_type":           "heavier",
	"sweating":            "yes_easily",
}

// TestAromaTypeAnalyze_Valid — happy path via JWT auth (web route).
func TestAromaTypeAnalyze_Valid(t *testing.T) {
	token := validJWT(77001)
	resp := postJSON(t, "/api/web/aroma-type/analyze", token, amplifierAnswers)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if out["aroma_type"] != "amplifier" {
		t.Errorf("aroma_type=%q, want amplifier", out["aroma_type"])
	}
	if _, ok := out["explanation"].(string); !ok {
		t.Error("explanation missing or not string")
	}
	families, ok := out["families"].([]any)
	if !ok || len(families) != 3 {
		t.Errorf("families=%v, want array of 3", out["families"])
	}
	scores, ok := out["scores"].(map[string]any)
	if !ok {
		t.Fatal("scores missing")
	}
	if scores["amplifier"] == nil {
		t.Error("scores.amplifier missing")
	}
}

// TestAromaTypeAnalyze_NoAuth — protected route rejects unauthenticated requests.
func TestAromaTypeAnalyze_NoAuth(t *testing.T) {
	resp := postJSON(t, "/api/web/aroma-type/analyze", "", amplifierAnswers)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("status=%d, want 401", resp.StatusCode)
	}
}

// TestAromaTypeAnalyze_InvalidToken — garbage JWT → 401.
func TestAromaTypeAnalyze_InvalidToken(t *testing.T) {
	resp := postJSON(t, "/api/web/aroma-type/analyze", "garbage.token.here", amplifierAnswers)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("status=%d, want 401", resp.StatusCode)
	}
}

// TestAromaTypeAnalyze_EmptyBody — malformed body → 400.
func TestAromaTypeAnalyze_EmptyBody(t *testing.T) {
	token := validJWT(77002)
	resp := postJSON(t, "/api/web/aroma-type/analyze", token, "not-a-map")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status=%d, want 400", resp.StatusCode)
	}
}

// TestAromaTypeAnalyze_SavedToDB — result is persisted: aroma_type field in DB matches response.
func TestAromaTypeAnalyze_SavedToDB(t *testing.T) {
	const tgID int64 = 77003
	token := validJWT(tgID)

	resp := postJSON(t, "/api/web/aroma-type/analyze", token, amplifierAnswers)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	var out struct {
		AromaType string `json:"aroma_type"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}

	// Read back from DB
	var dbType string
	err := testPool.QueryRow(context.Background(),
		`SELECT aroma_type FROM users WHERE telegram_id = $1`, tgID,
	).Scan(&dbType)
	if err != nil {
		t.Fatalf("DB query: %v", err)
	}
	if dbType != out.AromaType {
		t.Errorf("DB aroma_type=%q, want %q", dbType, out.AromaType)
	}
}

// TestAromaTypeAnalyze_Fallback — verifies the fallback path when LLM fails.
// Creates a local server with a failing explainer to confirm the endpoint still
// returns 200 with a non-empty explanation.
func TestAromaTypeAnalyze_Fallback(t *testing.T) {
	localSrv := startAromaTestServer(t, &failingExplainer{})
	defer localSrv.Close()

	token := validJWT(77004)
	resp := postJSONTo(t, localSrv.URL+"/api/web/aroma-type/analyze", token, amplifierAnswers)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out["explanation"] == "" || out["explanation"] == nil {
		t.Error("expected non-empty fallback explanation")
	}
}
