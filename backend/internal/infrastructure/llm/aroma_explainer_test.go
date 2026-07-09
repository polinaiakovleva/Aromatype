package llm

import "testing"

// Regression coverage for the "explanation came back in English" bug: the
// prompt/model were never actually broken (verified live against OpenRouter),
// but nothing rejected an English response if the model ever drifted, and
// the hardcoded fallback used when the LLM call fails was English-only —
// completely indistinguishable from a real regression to anyone looking at
// the rendered result.

func TestParseExplanation_RejectsLatinCharacters(t *testing.T) {
	raw := `{"explanation": "Your skin chemistry naturally amplifies fragrances.", "families": ["oriental", "woody", "musky"]}`
	if _, err := parseExplanation(raw); err == nil {
		t.Fatal("expected error for English explanation, got nil")
	}
}

func TestParseExplanation_RejectsMixedLatinCyrillic(t *testing.T) {
	raw := `{"explanation": "Ваш аромотип amplifier идеально подходит для насыщенных ароматов.", "families": ["oriental", "woody", "musky"]}`
	if _, err := parseExplanation(raw); err == nil {
		t.Fatal("expected error for mixed Latin/Cyrillic explanation, got nil")
	}
}

func TestParseExplanation_AcceptsPureRussian(t *testing.T) {
	raw := `{"explanation": "Ваша кожа усиливает ароматы, делая их более яркими и стойкими.", "families": ["oriental", "woody", "musky"]}`
	out, err := parseExplanation(raw)
	if err != nil {
		t.Fatalf("expected valid Russian explanation to pass, got: %v", err)
	}
	if out.Explanation == "" {
		t.Fatal("expected non-empty explanation")
	}
}

func TestParseExplanation_FamiliesFieldStaysEnglish(t *testing.T) {
	// families is documented as English keys only (floral/woody/etc) — the
	// Latin-character check must apply to explanation, not families.
	raw := `{"explanation": "Ваша кожа усиливает ароматы.", "families": ["oriental", "woody", "musky"]}`
	out, err := parseExplanation(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, f := range out.Families {
		if !allowedFamilies[f] {
			t.Fatalf("unexpected family %q", f)
		}
	}
}

func TestContainsLatinLetters(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"Ваша кожа усиливает ароматы.", false},
		{"Ваш аромотип — Усилитель.", false},
		{"floral", true},
		{"Ваш amplifier тип.", true},
		{"", false},
		{"123 — !?", false},
	}
	for _, c := range cases {
		if got := containsLatinLetters(c.in); got != c.want {
			t.Errorf("containsLatinLetters(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
