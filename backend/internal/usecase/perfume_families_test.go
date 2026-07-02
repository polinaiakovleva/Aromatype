package usecase

import (
	"testing"

	"aromatype/internal/domain"
)

var testCatalog = []domain.Perfume{
	{ID: 1, Name: "Rose Garden", Brand: "A", Accords: []string{"цветочный", "мускусный"}},
	{ID: 2, Name: "Dark Wood", Brand: "B", Accords: []string{"древесный", "кожаный"}},
	{ID: 3, Name: "Sea Breeze", Brand: "C", Accords: []string{"водный", "цитрусовый"}},
	{ID: 4, Name: "Spice Route", Brand: "D", Accords: []string{"восточный", "пряный"}},
	{ID: 5, Name: "Citrus Burst", Brand: "E", Accords: []string{"цитрусовый"}},
	{ID: 6, Name: "Gourmand", Brand: "F", Accords: []string{"гурманский", "сладкий"}},
	{ID: 7, Name: "No Match", Brand: "G", Accords: []string{"неизвестный"}},
}

func TestMatchPerfumesByFamilies_Floral(t *testing.T) {
	result := MatchPerfumesByFamilies(testCatalog, []string{"floral"}, 5)
	if len(result) != 1 || result[0].ID != 1 {
		t.Errorf("expected perfume 1 (floral), got %v", result)
	}
}

func TestMatchPerfumesByFamilies_MultiFamily(t *testing.T) {
	result := MatchPerfumesByFamilies(testCatalog, []string{"woody", "citrus"}, 5)
	ids := make(map[int]bool)
	for _, p := range result {
		ids[p.ID] = true
	}
	if !ids[2] {
		t.Error("expected perfume 2 (woody)")
	}
	if !ids[3] {
		t.Error("expected perfume 3 (aquatic/citrus)")
	}
	if !ids[5] {
		t.Error("expected perfume 5 (citrus)")
	}
}

func TestMatchPerfumesByFamilies_Limit(t *testing.T) {
	result := MatchPerfumesByFamilies(testCatalog, []string{"floral", "woody", "aquatic", "oriental", "citrus", "musky"}, 3)
	if len(result) > 3 {
		t.Errorf("limit 3 violated, got %d", len(result))
	}
}

func TestMatchPerfumesByFamilies_NoMatch(t *testing.T) {
	result := MatchPerfumesByFamilies(testCatalog, []string{"floral"}, 5)
	for _, p := range result {
		if p.ID == 7 {
			t.Error("non-matching perfume 7 should not appear")
		}
	}
}

func TestMatchPerfumesByFamilies_EmptyFamilies(t *testing.T) {
	result := MatchPerfumesByFamilies(testCatalog, []string{}, 5)
	if result != nil {
		t.Errorf("expected nil for empty families, got %v", result)
	}
}

func TestMatchPerfumesByFamilies_Oriental(t *testing.T) {
	result := MatchPerfumesByFamilies(testCatalog, []string{"oriental"}, 5)
	if len(result) == 0 {
		t.Error("expected at least one oriental match")
	}
	for _, p := range result {
		if p.ID != 4 {
			t.Errorf("unexpected perfume %d matched oriental", p.ID)
		}
	}
}

func TestMatchPerfumesByFamilies_Musky(t *testing.T) {
	result := MatchPerfumesByFamilies(testCatalog, []string{"musky"}, 5)
	if len(result) != 1 || result[0].ID != 1 {
		t.Errorf("expected perfume 1 (musky accord), got %v", result)
	}
}
