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

// MatchPerfumesByFamilies returns up to limit perfumes whose accords overlap
// with at least one of the requested English family names.
func MatchPerfumesByFamilies(all []domain.Perfume, families []string, limit int) []domain.Perfume {
	if len(families) == 0 || limit <= 0 {
		return nil
	}

	targets := make([]string, 0, len(families)*2)
	for _, f := range families {
		if stems, ok := englishFamilyStems[strings.ToLower(f)]; ok {
			targets = append(targets, stems...)
		}
	}
	if len(targets) == 0 {
		return nil
	}

	var matched []domain.Perfume
outer:
	for _, p := range all {
		for _, accord := range p.Accords {
			stem := runePrefix(strings.ToLower(accord), 5)
			for _, t := range targets {
				if stem == t {
					matched = append(matched, p)
					if len(matched) >= limit {
						break outer
					}
					continue outer
				}
			}
		}
	}
	return matched
}
