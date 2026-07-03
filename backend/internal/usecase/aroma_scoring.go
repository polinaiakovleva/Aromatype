package usecase

import "aromatype/internal/domain"

type AromaScores struct {
	Amplifier   int
	Transformer int
	Refiner     int
	Reactor     int
}

type AromaType string

const (
	TypeAmplifier   AromaType = "amplifier"
	TypeTransformer AromaType = "transformer"
	TypeRefiner     AromaType = "refiner"
	TypeReactor     AromaType = "reactor"
)

// ScoreSurvey classifies aroma type from 8 survey answers without LLM.
// Keys: skin_feel, temperature, fragrance_longevity, skin_reaction,
//
//	hair_color, body_type, sweating, gender
//
// gender does not affect scoring — see GenderFromAnswer — it is only used
// downstream to filter recommended/matching perfumes.
// skin_reaction="yes_reacts" is an unconditional override: Reactor wins regardless
// of all other scores. All axes are still calculated for informational display.
func ScoreSurvey(answers map[string]string) (AromaType, AromaScores) {
	var s AromaScores

	switch answers["skin_feel"] {
	case "oily":
		s.Amplifier += 3
	case "normal":
		s.Transformer += 3
	case "dry":
		s.Refiner += 3
	}

	switch answers["temperature"] {
	case "warm":
		s.Amplifier += 2
	case "average":
		s.Transformer += 2
	case "cool":
		s.Refiner += 2
	}

	switch answers["fragrance_longevity"] {
	case "strong_all_day":
		s.Amplifier += 2
	case "moderate":
		s.Transformer += 2
	case "fades_fast":
		s.Refiner += 2
	}

	if answers["skin_reaction"] == "yes_reacts" {
		s.Reactor += 5
	}

	switch answers["hair_color"] {
	case "red_blonde":
		s.Reactor += 1
	case "dark":
		s.Amplifier += 1
	}

	switch answers["body_type"] {
	case "lean":
		s.Refiner += 2
	case "athletic":
		s.Amplifier += 1
		s.Transformer += 1
	case "heavier":
		s.Amplifier += 2
	}

	if answers["sweating"] == "yes_easily" {
		s.Amplifier += 2
	}

	// Unconditional override: skin sensitivity always results in Reactor type.
	if answers["skin_reaction"] == "yes_reacts" {
		return TypeReactor, s
	}
	return dominant(s), s
}

// GenderFromAnswer translates the aroma-type survey's "gender" answer
// ("male"/"female", the enum values the frontend sends — see
// frontend/src/constants/aroma-type-survey.ts) into the Russian domain.Gender
// value stored on perfumes. Returns "" for missing/unrecognized input, which
// callers treat as "no gender filter".
func GenderFromAnswer(answers map[string]string) domain.Gender {
	switch answers["gender"] {
	case "male":
		return domain.GenderMale
	case "female":
		return domain.GenderFemale
	default:
		return ""
	}
}

// dominant picks the axis with max score; tie-break: Reactor > Amplifier > Transformer > Refiner.
func dominant(s AromaScores) AromaType {
	type candidate struct {
		score    int
		priority int
		t        AromaType
	}
	candidates := []candidate{
		{s.Reactor, 0, TypeReactor},
		{s.Amplifier, 1, TypeAmplifier},
		{s.Transformer, 2, TypeTransformer},
		{s.Refiner, 3, TypeRefiner},
	}
	best := candidates[3]
	for _, c := range candidates {
		if c.score > best.score || (c.score == best.score && c.priority < best.priority) {
			best = c
		}
	}
	return best.t
}
