package usecase

import "testing"

// Regression coverage for the "explanation came back in English" bug: the
// fallback used whenever explainWithRetry exhausts its retries was hardcoded
// English, completely indistinguishable from a real LLM response to anyone
// looking at the rendered result. This must stay Russian-only same as every
// real LLM explanation (enforced on that side by containsLatinLetters in
// infrastructure/llm/aroma_explainer.go).

func hasLatinLetters(s string) bool {
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			return true
		}
	}
	return false
}

func TestFallbackExplanations_AreRussianOnly(t *testing.T) {
	for aromaType, exp := range fallbackExplanations {
		if hasLatinLetters(exp.Explanation) {
			t.Errorf("fallbackExplanations[%s].Explanation contains Latin characters: %q", aromaType, exp.Explanation)
		}
		if len(exp.Families) != 3 {
			t.Errorf("fallbackExplanations[%s] has %d families, want 3", aromaType, len(exp.Families))
		}
	}
}

func TestFallbackExplanation_CoversEveryAromaType(t *testing.T) {
	for _, at := range []AromaType{TypeAmplifier, TypeTransformer, TypeRefiner, TypeReactor} {
		exp := fallbackExplanation(at)
		if exp.Explanation == "" {
			t.Errorf("fallbackExplanation(%s) returned empty explanation", at)
		}
		if hasLatinLetters(exp.Explanation) {
			t.Errorf("fallbackExplanation(%s) contains Latin characters: %q", at, exp.Explanation)
		}
	}
}
