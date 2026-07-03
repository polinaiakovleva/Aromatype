package usecase

import (
	"strings"

	"aromatype/internal/domain"
)

// englishFamilyStems maps English family names (returned by the LLM) to 5-rune
// Cyrillic prefix stems that appear in Russian perfume accord adjectives.
// runePrefix is defined in recommendation_service.go (same package).
var englishFamilyStems = map[string][]string{
	"floral":   {"цвето"},
	"woody":    {"древе", "дерев"},
	"oriental": {"восто", "пряны"},
	"aquatic":  {"водны", "морск"},
	"citrus":   {"цитру"},
	"musky":    {"муску"},
	"leather":  {"кожан"},
	"gourmand": {"гурма", "сладк"},
}

// familyTargets expands English family names into the Cyrillic stems used to
// match perfume accords.
func familyTargets(families []string) []string {
	targets := make([]string, 0, len(families)*2)
	for _, f := range families {
		if stems, ok := englishFamilyStems[strings.ToLower(f)]; ok {
			targets = append(targets, stems...)
		}
	}
	return targets
}

// matchesFamilies reports whether any of the perfume's accords match one of
// the given stems (see familyTargets).
func matchesFamilies(p domain.Perfume, targets []string) bool {
	for _, accord := range p.Accords {
		stem := runePrefix(strings.ToLower(accord), 5)
		for _, t := range targets {
			if stem == t {
				return true
			}
		}
	}
	return false
}

// MatchPerfumesByFamilies returns up to limit perfumes whose accords overlap
// with at least one of the requested English family names.
func MatchPerfumesByFamilies(all []domain.Perfume, families []string, limit int) []domain.Perfume {
	if len(families) == 0 || limit <= 0 {
		return nil
	}
	targets := familyTargets(families)
	if len(targets) == 0 {
		return nil
	}

	var matched []domain.Perfume
	for _, p := range all {
		if matchesFamilies(p, targets) {
			matched = append(matched, p)
			if len(matched) >= limit {
				break
			}
		}
	}
	return matched
}

// MatchingPerfumeIDs returns the IDs of every perfume (uncapped, unlike
// MatchPerfumesByFamilies) whose accords overlap the given families. Used to
// mark "matches your aroma type" across the full catalog rather than just the
// top recommendation slice.
func MatchingPerfumeIDs(all []domain.Perfume, families []string) []int {
	targets := familyTargets(families)
	if len(targets) == 0 {
		return nil
	}
	var ids []int
	for _, p := range all {
		if matchesFamilies(p, targets) {
			ids = append(ids, p.ID)
		}
	}
	return ids
}

// FilterByGender keeps perfumes matching the given gender or unisex.
// A zero-value gender (unset/unrecognized survey answer) returns all
// perfumes unfiltered — same "no data, don't over-filter" behavior as
// filterCandidates in recommendation_service.go.
func FilterByGender(all []domain.Perfume, gender domain.Gender) []domain.Perfume {
	if gender == "" {
		return all
	}
	var out []domain.Perfume
	for _, p := range all {
		if p.Gender == gender || p.Gender == domain.GenderUnisex {
			out = append(out, p)
		}
	}
	return out
}
