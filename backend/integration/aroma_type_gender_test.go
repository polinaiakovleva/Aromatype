package integration

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// seedPerfumeWithGenderAndAccords seeds a perfume with an explicit gender and
// accords and returns its ID — used to test gender-based recommendation
// filtering independently of family matching.
func seedPerfumeWithGenderAndAccords(t *testing.T, p *pgxpool.Pool, gender string, accords []string) int {
	t.Helper()
	var id int
	err := p.QueryRow(context.Background(),
		`INSERT INTO perfumes (name, brand, price, gender, accords, notes_top, notes_middle, notes_base)
		 VALUES ($1,$2,$3,$4,$5,$6,$6,$6) RETURNING id`,
		"Gender Test Perfume", "TestBrand", 5900, gender, accords, []string{},
	).Scan(&id)
	if err != nil {
		t.Fatalf("seedPerfumeWithGenderAndAccords: %v", err)
	}
	return id
}

var maleGenderAnswers = map[string]string{
	"skin_feel":           "oily",
	"temperature":         "warm",
	"fragrance_longevity": "strong_all_day",
	"skin_reaction":       "no_reaction",
	"hair_color":          "dark",
	"body_type":           "heavier",
	"sweating":            "yes_easily",
	"gender":              "male",
}

// TestAromaTypeSurvey_GenderFiltersRecommendations — a male user's recommendations
// must never include a purely female-gendered perfume, even when its accords match
// the classified aroma type's families (stub explainer always returns
// ["woody","citrus","floral"] — see stubAromaExplainer in main_test.go). We only
// assert the negative here: the shared test catalog grows across the whole
// integration run, so with a capped top-5 recommendation list we can't reliably
// assert a *specific* perfume appears — but a gender-mismatched one must never.
func TestAromaTypeSurvey_GenderFiltersRecommendations(t *testing.T) {
	femaleOnlyID := seedPerfumeWithGenderAndAccords(t, testPool, "женский", []string{"древесный"})

	const tgID int64 = 77040
	token := validJWT(tgID)

	resp := postJSON(t, "/api/web/aroma-type/survey", token, maleGenderAnswers)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	var out struct {
		Recommendations []struct {
			Perfume struct {
				ID int `json:"id"`
			} `json:"perfume"`
		} `json:"recommendations"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}

	for _, r := range out.Recommendations {
		if r.Perfume.ID == femaleOnlyID {
			t.Error("female-only perfume must not be recommended to a male user")
		}
	}
}

// TestAromaTypeMatches_GenderFilter — GET /api/web/aroma-type's uncapped
// matching_perfume_ids (the catalog "подходит твоему аромотипу" marker source)
// must include male + unisex perfumes and exclude female-only ones for a male
// user. Uses matching_perfume_ids rather than the capped recommendations list
// so the assertion is deterministic regardless of what else the shared test
// catalog accumulated.
func TestAromaTypeMatches_GenderFilter(t *testing.T) {
	femaleOnlyID := seedPerfumeWithGenderAndAccords(t, testPool, "женский", []string{"древесный"})
	maleOnlyID := seedPerfumeWithGenderAndAccords(t, testPool, "мужской", []string{"древесный"})
	unisexID := seedPerfumeWithGenderAndAccords(t, testPool, "унисекс", []string{"древесный"})

	const tgID int64 = 77041
	token := validJWT(tgID)

	postResp := postJSON(t, "/api/web/aroma-type/survey", token, maleGenderAnswers)
	postResp.Body.Close()
	if postResp.StatusCode != http.StatusOK {
		t.Fatalf("survey POST status=%d", postResp.StatusCode)
	}

	resp := getJSON(t, "/api/web/aroma-type", token)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("GET status=%d body=%s", resp.StatusCode, body)
	}

	var out struct {
		MatchingPerfumeIDs []int `json:"matching_perfume_ids"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}

	seen := make(map[int]bool, len(out.MatchingPerfumeIDs))
	for _, id := range out.MatchingPerfumeIDs {
		seen[id] = true
	}

	if seen[femaleOnlyID] {
		t.Error("female-only perfume must not match a male user's aroma type")
	}
	if !seen[maleOnlyID] {
		t.Error("male perfume should match a male user's aroma type")
	}
	if !seen[unisexID] {
		t.Error("unisex perfume should match a male user's aroma type")
	}
}
