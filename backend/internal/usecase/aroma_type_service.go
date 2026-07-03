package usecase

import (
	"context"
	"encoding/json"
	"log"
	"sort"

	"aromatype/internal/domain"
)

type AromaTypeService struct {
	explainer AromaExplainer
	users     UserRepository
	perfumes  PerfumeRepository
}

func NewAromaTypeService(explainer AromaExplainer, users UserRepository, perfumes PerfumeRepository) *AromaTypeService {
	return &AromaTypeService{explainer: explainer, users: users, perfumes: perfumes}
}

// ClassifyAromaType runs deterministic scoring — no LLM.
func (s *AromaTypeService) ClassifyAromaType(answers map[string]string) (AromaType, AromaScores) {
	return ScoreSurvey(answers)
}

// Analyze classifies the aroma type, generates an LLM explanation, saves to DB.
// LLM failure → 1 retry → fallback explanation (no error returned to caller).
// Returns the classified type, explanation, and up to 5 matching catalogue perfumes.
func (s *AromaTypeService) Analyze(ctx context.Context, telegramID int64, answers map[string]string) (AromaType, domain.AromaExplanation, []domain.Perfume, error) {
	aromaType, _ := ScoreSurvey(answers)
	gender := GenderFromAnswer(answers)
	factors := topFactors(answers, aromaType)

	explanation, err := s.explainWithRetry(ctx, aromaType, factors)
	if err != nil {
		log.Printf("AromaExplainer failed after retry, using fallback: %v", err)
		explanation = fallbackExplanation(aromaType)
	}

	if telegramID != 0 {
		familiesJSON, _ := json.Marshal(explanation.Families)
		if saveErr := s.users.SaveAromaType(ctx, telegramID, domain.AromaTypeResult{
			AromaType:   string(aromaType),
			Explanation: explanation.Explanation,
			Families:    familiesJSON,
			Gender:      string(gender),
		}); saveErr != nil {
			log.Printf("SaveAromaType telegramID=%d: %v", telegramID, saveErr)
		}
	}

	recs, _ := s.filterAndMatch(ctx, explanation.Families, gender)
	return aromaType, explanation, recs, nil
}

// filterAndMatch fetches the catalog, filters it to perfumes matching the
// user's gender (or unisex), and derives both the top-5 recommendation slice
// and the full "matches your aroma type" ID list (used by the catalog marker
// feature) from the same gender-filtered candidate pool.
func (s *AromaTypeService) filterAndMatch(ctx context.Context, families []string, gender domain.Gender) ([]domain.Perfume, []int) {
	if s.perfumes == nil {
		return nil, nil
	}
	all, err := s.perfumes.GetAll(ctx)
	if err != nil {
		log.Printf("filterAndMatch GetAll: %v", err)
		return nil, nil
	}
	candidates := FilterByGender(all, gender)
	recs := MatchPerfumesByFamilies(candidates, families, 5)
	matchingIDs := MatchingPerfumeIDs(candidates, families)
	return recs, matchingIDs
}

func (s *AromaTypeService) explainWithRetry(ctx context.Context, aromaType AromaType, factors []string) (domain.AromaExplanation, error) {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		exp, err := s.explainer.ExplainAromaType(ctx, string(aromaType), factors)
		if err == nil {
			return exp, nil
		}
		log.Printf("AromaExplainer attempt %d: %v", attempt+1, err)
		lastErr = err
	}
	return domain.AromaExplanation{}, lastErr
}

// topFactors returns the top-2 answer labels that contributed most to the winning type.
func topFactors(answers map[string]string, winner AromaType) []string {
	type spec struct {
		key   string
		value string
		label string
		score int
		types []AromaType
	}
	specs := []spec{
		{"skin_feel", "oily", "oily skin", 3, []AromaType{TypeAmplifier}},
		{"skin_feel", "normal", "normal skin", 3, []AromaType{TypeTransformer}},
		{"skin_feel", "dry", "dry skin", 3, []AromaType{TypeRefiner}},
		{"temperature", "warm", "warm body temperature", 2, []AromaType{TypeAmplifier}},
		{"temperature", "average", "average body temperature", 2, []AromaType{TypeTransformer}},
		{"temperature", "cool", "cool body temperature", 2, []AromaType{TypeRefiner}},
		{"fragrance_longevity", "strong_all_day", "fragrances last all day", 2, []AromaType{TypeAmplifier}},
		{"fragrance_longevity", "moderate", "moderate fragrance longevity", 2, []AromaType{TypeTransformer}},
		{"fragrance_longevity", "fades_fast", "fragrances fade quickly", 2, []AromaType{TypeRefiner}},
		{"skin_reaction", "yes_reacts", "skin reacts to fragrances", 5, []AromaType{TypeReactor}},
		{"hair_color", "red_blonde", "red or blonde hair", 1, []AromaType{TypeReactor}},
		{"hair_color", "dark", "dark hair", 1, []AromaType{TypeAmplifier}},
		{"body_type", "lean", "lean build", 2, []AromaType{TypeRefiner}},
		{"body_type", "athletic", "athletic build", 1, []AromaType{TypeAmplifier, TypeTransformer}},
		{"body_type", "heavier", "heavier build", 2, []AromaType{TypeAmplifier}},
		{"sweating", "yes_easily", "sweats easily", 2, []AromaType{TypeAmplifier}},
	}

	type factor struct {
		label string
		score int
	}
	var matched []factor

	for _, s := range specs {
		if answers[s.key] != s.value {
			continue
		}
		for _, t := range s.types {
			if t == winner {
				matched = append(matched, factor{s.label, s.score})
				break
			}
		}
	}

	sort.Slice(matched, func(i, j int) bool { return matched[i].score > matched[j].score })

	out := make([]string, 0, 3)
	for i, f := range matched {
		if i >= 3 {
			break
		}
		out = append(out, f.label)
	}
	if len(out) == 0 {
		out = []string{"overall aroma profile"}
	}
	return out
}

var fallbackExplanations = map[AromaType]domain.AromaExplanation{
	TypeAmplifier: {
		Explanation: "Your skin chemistry naturally amplifies and projects fragrances, making them louder and longer-lasting on you. Rich, intense scents work best.",
		Families:    []string{"oriental", "woody", "musky"},
	},
	TypeTransformer: {
		Explanation: "Your skin subtly transforms fragrances, giving them a unique character. You can wear a wide range of scents and they will adapt beautifully.",
		Families:    []string{"floral", "woody", "citrus"},
	},
	TypeRefiner: {
		Explanation: "Your skin refines and softens fragrances, pulling out their most delicate nuances. Light, refined scents shine on you.",
		Families:    []string{"floral", "aquatic", "citrus"},
	},
	TypeReactor: {
		Explanation: "Your skin reacts distinctly to fragrances, so selecting hypoallergenic and skin-friendly compositions is key. Gentle, clean scents suit you best.",
		Families:    []string{"aquatic", "citrus", "floral"},
	},
}

// GetResult returns the stored aroma type result, up to 5 recommended perfumes,
// and the IDs of every catalogue perfume matching the user's aroma type
// (family + gender) — the latter powers the "подходит твоему аромотипу"
// catalog marker. Returns (result, recs, matchingIDs, true, nil) if found,
// (zero, nil, nil, false, nil) if the user has no result yet.
func (s *AromaTypeService) GetResult(ctx context.Context, telegramID int64) (domain.AromaTypeResult, []domain.Perfume, []int, bool, error) {
	result, found, err := s.users.GetAromaType(ctx, telegramID)
	if err != nil || !found {
		return result, nil, nil, found, err
	}

	var families []string
	_ = json.Unmarshal(result.Families, &families)
	recs, matchingIDs := s.filterAndMatch(ctx, families, domain.Gender(result.Gender))
	return result, recs, matchingIDs, true, nil
}

func fallbackExplanation(t AromaType) domain.AromaExplanation {
	if exp, ok := fallbackExplanations[t]; ok {
		return exp
	}
	return fallbackExplanations[TypeTransformer]
}
