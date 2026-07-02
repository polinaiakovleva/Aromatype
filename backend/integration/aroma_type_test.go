package integration

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// seedPerfumeWithAccords seeds a perfume with the given accords and returns its ID.
func seedPerfumeWithAccords(t *testing.T, p *pgxpool.Pool, accords []string) int {
	t.Helper()
	var id int
	err := p.QueryRow(context.Background(),
		`INSERT INTO perfumes (name, brand, price, gender, accords, notes_top, notes_middle, notes_base)
		 VALUES ($1,$2,$3,$4,$5,$6,$6,$6) RETURNING id`,
		"Aroma Test Perfume", "TestBrand", 5900, "унисекс", accords, []string{},
	).Scan(&id)
	if err != nil {
		t.Fatalf("seedPerfumeWithAccords: %v", err)
	}
	return id
}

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

// --- Recommendations ---

// TestAromaTypeSurvey_Recommendations — POST survey with a seeded matching perfume returns non-empty recommendations.
// stubAromaExplainer returns families=["woody","citrus","floral"]; we seed a perfume with "цветочный" accord.
func TestAromaTypeSurvey_Recommendations(t *testing.T) {
	seedPerfumeWithAccords(t, testPool, []string{"цветочный"})

	const tgID int64 = 77020
	token := validJWT(tgID)

	resp := postJSON(t, "/api/web/aroma-type/survey", token, amplifierAnswers)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}

	recs, ok := out["recommendations"].([]any)
	if !ok {
		t.Fatal("recommendations field missing or not array")
	}
	if len(recs) == 0 {
		t.Error("expected at least 1 recommendation after seeding matching perfume")
	}
	// Verify shape of first recommendation
	first, ok := recs[0].(map[string]any)
	if !ok {
		t.Fatal("recommendation[0] is not an object")
	}
	if _, hasPerfume := first["perfume"]; !hasPerfume {
		t.Error("recommendation missing perfume field")
	}
	if _, hasReason := first["reason"]; !hasReason {
		t.Error("recommendation missing reason field")
	}
}

// --- Retake / UPSERT ---

// TestAromaTypeSurvey_Retake — calling survey twice for the same user overwrites the stored result.
func TestAromaTypeSurvey_Retake(t *testing.T) {
	const tgID int64 = 77030
	token := validJWT(tgID)

	// First call: amplifier answers → aroma_type="amplifier"
	r1 := postJSON(t, "/api/web/aroma-type/survey", token, amplifierAnswers)
	r1.Body.Close()
	if r1.StatusCode != http.StatusOK {
		t.Fatalf("first POST status=%d", r1.StatusCode)
	}

	// Second call: reactor answers (skin_reaction=yes_reacts forces reactor override)
	reactorAnswers := map[string]string{
		"skin_feel":           "normal",
		"temperature":         "average",
		"fragrance_longevity": "moderate",
		"skin_reaction":       "yes_reacts",
		"hair_color":          "dark",
		"body_type":           "athletic",
		"sweating":            "no",
	}
	r2 := postJSON(t, "/api/web/aroma-type/survey", token, reactorAnswers)
	r2.Body.Close()
	if r2.StatusCode != http.StatusOK {
		t.Fatalf("second POST status=%d", r2.StatusCode)
	}

	// GET should return the LATEST result ("reactor"), not the first ("amplifier")
	resp := getJSON(t, "/api/web/aroma-type", token)
	defer resp.Body.Close()

	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode GET: %v", err)
	}
	if out["aroma_type"] != "reactor" {
		t.Errorf("after retake: aroma_type=%q, want reactor", out["aroma_type"])
	}

	// Verify exactly one row in users for this telegram_id
	var count int
	err := testPool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM users WHERE telegram_id = $1`, tgID,
	).Scan(&count)
	if err != nil {
		t.Fatalf("count query: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 user row after retake, got %d", count)
	}
}
