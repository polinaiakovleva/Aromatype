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

// --- POST /api/web/aroma-type/survey ---

// TestAromaTypeSurvey_Valid — happy path: POST survey, verify response shape.
func TestAromaTypeSurvey_Valid(t *testing.T) {
	token := validJWT(77001)
	resp := postJSON(t, "/api/web/aroma-type/survey", token, amplifierAnswers)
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
	if exp, ok := out["explanation"].(string); !ok || exp == "" {
		t.Error("explanation missing or empty")
	}
	families, ok := out["families"].([]any)
	if !ok || len(families) != 3 {
		t.Errorf("families=%v, want array of 3", out["families"])
	}
	scores, ok := out["scores"].(map[string]any)
	if !ok {
		t.Fatal("scores field missing")
	}
	if scores["amplifier"] == nil {
		t.Error("scores.amplifier missing")
	}
}

// TestAromaTypeSurvey_NoAuth — 401 without token.
func TestAromaTypeSurvey_NoAuth(t *testing.T) {
	resp := postJSON(t, "/api/web/aroma-type/survey", "", amplifierAnswers)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("status=%d, want 401", resp.StatusCode)
	}
}

// TestAromaTypeSurvey_InvalidToken — 401 with garbage token.
func TestAromaTypeSurvey_InvalidToken(t *testing.T) {
	resp := postJSON(t, "/api/web/aroma-type/survey", "garbage.token.here", amplifierAnswers)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("status=%d, want 401", resp.StatusCode)
	}
}

// TestAromaTypeSurvey_BadBody — 400 on malformed body.
func TestAromaTypeSurvey_BadBody(t *testing.T) {
	token := validJWT(77002)
	resp := postJSON(t, "/api/web/aroma-type/survey", token, "not-a-map")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status=%d, want 400", resp.StatusCode)
	}
}

// TestAromaTypeSurvey_SavedToDB — result is persisted: aroma_type in DB matches response.
func TestAromaTypeSurvey_SavedToDB(t *testing.T) {
	const tgID int64 = 77003
	token := validJWT(tgID)

	resp := postJSON(t, "/api/web/aroma-type/survey", token, amplifierAnswers)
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

// --- GET /api/web/aroma-type ---

// TestAromaTypeGet_BeforeSurvey — has_result=false when user has not taken the survey.
func TestAromaTypeGet_BeforeSurvey(t *testing.T) {
	const tgID int64 = 77010
	token := validJWT(tgID)

	// Ensure no prior result for this user.
	_, _ = testPool.Exec(context.Background(),
		`UPDATE users SET aroma_type = NULL WHERE telegram_id = $1`, tgID)

	resp := getJSON(t, "/api/web/aroma-type", token)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out["has_result"] != false {
		t.Errorf("has_result=%v, want false", out["has_result"])
	}
}

// TestAromaTypeGet_AfterSurvey — has_result=true with data after completing survey.
func TestAromaTypeGet_AfterSurvey(t *testing.T) {
	const tgID int64 = 77011
	token := validJWT(tgID)

	// POST the survey first.
	postResp := postJSON(t, "/api/web/aroma-type/survey", token, amplifierAnswers)
	postResp.Body.Close()
	if postResp.StatusCode != http.StatusOK {
		t.Fatalf("survey POST status=%d", postResp.StatusCode)
	}

	// GET the result.
	resp := getJSON(t, "/api/web/aroma-type", token)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("GET status=%d body=%s", resp.StatusCode, body)
	}

	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out["has_result"] != true {
		t.Errorf("has_result=%v, want true", out["has_result"])
	}
	if out["aroma_type"] != "amplifier" {
		t.Errorf("aroma_type=%q, want amplifier", out["aroma_type"])
	}
	if exp, ok := out["explanation"].(string); !ok || exp == "" {
		t.Error("explanation missing or empty after survey")
	}
	families, ok := out["families"].([]any)
	if !ok || len(families) != 3 {
		t.Errorf("families=%v, want array of 3", out["families"])
	}
}

// TestAromaTypeGet_NoAuth — 401 without token.
func TestAromaTypeGet_NoAuth(t *testing.T) {
	resp := getJSON(t, "/api/web/aroma-type", "")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("status=%d, want 401", resp.StatusCode)
	}
}

// --- Fallback ---

// TestAromaTypeSurvey_Fallback — still returns 200 with non-empty explanation when LLM fails.
func TestAromaTypeSurvey_Fallback(t *testing.T) {
	localSrv := startAromaTestServer(t, &failingExplainer{})
	defer localSrv.Close()

	token := validJWT(77004)
	resp := postJSONTo(t, localSrv.URL+"/api/web/aroma-type/survey", token, amplifierAnswers)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	exp, _ := out["explanation"].(string)
	if exp == "" {
		t.Error("expected non-empty fallback explanation")
	}
}
