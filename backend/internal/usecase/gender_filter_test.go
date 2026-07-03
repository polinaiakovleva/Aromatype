package usecase

import (
	"testing"

	"aromatype/internal/domain"
)

var genderCatalog = []domain.Perfume{
	{ID: 101, Name: "His Wood", Gender: domain.GenderMale, Accords: []string{"древесный"}},
	{ID: 102, Name: "Her Rose", Gender: domain.GenderFemale, Accords: []string{"цветочный"}},
	{ID: 103, Name: "Everyone Citrus", Gender: domain.GenderUnisex, Accords: []string{"цитрусовый"}},
}

func idSet(perfumes []domain.Perfume) map[int]bool {
	out := make(map[int]bool, len(perfumes))
	for _, p := range perfumes {
		out[p.ID] = true
	}
	return out
}

func TestFilterByGender_Male(t *testing.T) {
	ids := idSet(FilterByGender(genderCatalog, domain.GenderMale))
	if !ids[101] || !ids[103] || ids[102] {
		t.Errorf("male should see male+unisex only, got %v", ids)
	}
}

func TestFilterByGender_Female(t *testing.T) {
	ids := idSet(FilterByGender(genderCatalog, domain.GenderFemale))
	if !ids[102] || !ids[103] || ids[101] {
		t.Errorf("female should see female+unisex only, got %v", ids)
	}
}

func TestFilterByGender_UnisexIsVisibleToEveryone(t *testing.T) {
	// The unisex perfume must appear for both a male and a female user.
	if !idSet(FilterByGender(genderCatalog, domain.GenderMale))[103] {
		t.Error("unisex perfume should be visible to male users")
	}
	if !idSet(FilterByGender(genderCatalog, domain.GenderFemale))[103] {
		t.Error("unisex perfume should be visible to female users")
	}
}

func TestFilterByGender_Empty(t *testing.T) {
	result := FilterByGender(genderCatalog, "")
	if len(result) != len(genderCatalog) {
		t.Errorf("empty gender should return all perfumes unfiltered, got %d, want %d", len(result), len(genderCatalog))
	}
}

func TestGenderFromAnswer(t *testing.T) {
	tests := []struct {
		answer string
		want   domain.Gender
	}{
		{"male", domain.GenderMale},
		{"female", domain.GenderFemale},
		{"", ""},
		{"unrecognized", ""},
	}
	for _, tt := range tests {
		got := GenderFromAnswer(map[string]string{"gender": tt.answer})
		if got != tt.want {
			t.Errorf("GenderFromAnswer(%q) = %q, want %q", tt.answer, got, tt.want)
		}
	}
}

func TestMatchingPerfumeIDs(t *testing.T) {
	all := []domain.Perfume{
		{ID: 1, Accords: []string{"цветочный"}},
		{ID: 2, Accords: []string{"древесный"}},
		{ID: 3, Accords: []string{"неизвестный"}},
	}
	ids := MatchingPerfumeIDs(all, []string{"floral", "woody"})
	got := make(map[int]bool)
	for _, id := range ids {
		got[id] = true
	}
	if !got[1] || !got[2] || got[3] {
		t.Errorf("expected matches [1,2], got %v", ids)
	}
}
