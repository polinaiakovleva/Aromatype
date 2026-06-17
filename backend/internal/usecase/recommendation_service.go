package usecase

import (
	"context"
	"strings"

	"aromatype/internal/domain"
)

type RecommendationService struct {
	perfumes    PerfumeRepository
	recommender Recommender
}

func NewRecommendationService(perfumes PerfumeRepository, recommender Recommender) *RecommendationService {
	return &RecommendationService{
		perfumes:    perfumes,
		recommender: recommender,
	}
}

func (s *RecommendationService) Recommend(ctx context.Context, survey domain.SurveyInput) (domain.Profile, error) {
	if err := survey.Validate(); err != nil {
		return domain.Profile{}, err
	}

	all, err := s.perfumes.GetAll(ctx)
	if err != nil {
		return domain.Profile{}, err
	}

	candidates := filterCandidates(all, survey)
	return s.recommender.Recommend(ctx, survey, candidates)
}

// filterCandidates reduces the catalog before sending to the LLM.
// Step 1 — gender: keep perfumes whose gender matches the user or is unisex.
// Step 2 — families: if any requested family overlaps an accord by stem, keep the perfume.
// Fallback: if fewer than 15 remain after step 2, return step-1 results instead.
func filterCandidates(all []domain.Perfume, survey domain.SurveyInput) []domain.Perfume {
	// Step 1: filter by gender.
	var byGender []domain.Perfume
	userGender := strings.ToLower(survey.Gender)
	for _, p := range all {
		pg := strings.ToLower(string(p.Gender))
		if pg == "унисекс" || pg == userGender {
			byGender = append(byGender, p)
		}
	}
	if len(byGender) == 0 {
		byGender = all // no gender data — keep all
	}

	// Step 2: filter by family/accord overlap.
	// Survey families use plural/noun form ("Цветочные") while perfume accords use
	// adjective form ("цветочный"). We match by comparing 5-rune stems which are
	// identical across Russian inflections ("цвето" matches both forms).
	if len(survey.Families) == 0 {
		return byGender
	}

	familyStems := make([]string, 0, len(survey.Families))
	for _, f := range survey.Families {
		// Each family may contain several words ("Восточные и пряные") — extract stems
		// of every content word (skip "и").
		for _, word := range strings.Fields(strings.ToLower(f)) {
			if word == "и" {
				continue
			}
			familyStems = append(familyStems, runePrefix(word, 5))
		}
	}

	var byFamily []domain.Perfume
	for _, p := range byGender {
		for _, accord := range p.Accords {
			accordStem := runePrefix(strings.ToLower(accord), 5)
			for _, fs := range familyStems {
				if accordStem == fs {
					byFamily = append(byFamily, p)
					goto nextPerfume
				}
			}
		}
	nextPerfume:
	}

	const minCandidates = 15
	if len(byFamily) < minCandidates {
		return byGender // not enough matches — fall back to gender-only filter
	}
	return byFamily
}

// runePrefix returns the first n runes of s, handling multi-byte (Cyrillic) characters.
func runePrefix(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n])
}
