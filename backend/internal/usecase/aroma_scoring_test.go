package usecase

import "testing"

func TestScoreSurvey(t *testing.T) {
	tests := []struct {
		name       string
		answers    map[string]string
		wantType   AromaType
		wantScores AromaScores
	}{
		{
			name: "amplifier — all amplifier signals",
			answers: map[string]string{
				"skin_feel":           "oily",           // Amp+3
				"temperature":         "warm",           // Amp+2
				"fragrance_longevity": "strong_all_day", // Amp+2
				"skin_reaction":       "no_reaction",
				"hair_color":          "dark",       // Amp+1
				"body_type":           "heavier",    // Amp+2
				"sweating":            "yes_easily", // Amp+2
				"gender":              "male",
			},
			wantType:   TypeAmplifier,
			wantScores: AromaScores{Amplifier: 12},
		},
		{
			name: "transformer — all transformer signals",
			answers: map[string]string{
				"skin_feel":           "normal",   // Trans+3
				"temperature":         "average",  // Trans+2
				"fragrance_longevity": "moderate", // Trans+2
				"skin_reaction":       "no_reaction",
				"hair_color":          "other",
				"body_type":           "athletic", // Amp+1, Trans+1
				"sweating":            "no",
				"gender":              "male",
			},
			wantType:   TypeTransformer,
			wantScores: AromaScores{Amplifier: 1, Transformer: 8},
		},
		{
			name: "refiner — all refiner signals",
			answers: map[string]string{
				"skin_feel":           "dry",        // Ref+3
				"temperature":         "cool",       // Ref+2
				"fragrance_longevity": "fades_fast", // Ref+2
				"skin_reaction":       "no_cosmetics",
				"hair_color":          "other",
				"body_type":           "lean", // Ref+2
				"sweating":            "no",
				"gender":              "male",
			},
			wantType:   TypeRefiner,
			wantScores: AromaScores{Refiner: 9},
		},
		{
			name: "reactor — reaction signal dominates empty baseline",
			answers: map[string]string{
				"skin_feel":           "",
				"temperature":         "",
				"fragrance_longevity": "",
				"skin_reaction":       "yes_reacts", // Reactor+5
				"hair_color":          "red_blonde", // Reactor+1
				"body_type":           "",
				"sweating":            "",
				"gender":              "male",
			},
			wantType:   TypeReactor,
			wantScores: AromaScores{Reactor: 6},
		},
		{
			name: "reactor score beats amplifier score",
			answers: map[string]string{
				"skin_feel":           "oily", // Amp+3
				"temperature":         "",
				"fragrance_longevity": "",
				"skin_reaction":       "yes_reacts", // Reactor+5
				"hair_color":          "red_blonde", // Reactor+1
				"body_type":           "",
				"sweating":            "",
				"gender":              "male",
			},
			// Reactor=6 > Amplifier=3
			wantType:   TypeReactor,
			wantScores: AromaScores{Amplifier: 3, Reactor: 6},
		},
		{
			name: "tie Amplifier=Transformer — Amplifier wins by priority",
			answers: map[string]string{
				"skin_feel":           "normal", // Trans+3
				"temperature":         "warm",   // Amp+2
				"fragrance_longevity": "",
				"skin_reaction":       "no_reaction",
				"hair_color":          "dark",     // Amp+1
				"body_type":           "athletic", // Amp+1, Trans+1
				"sweating":            "",
				"gender":              "male",
			},
			// Amp=4, Trans=4 → tie → Amplifier wins
			wantType:   TypeAmplifier,
			wantScores: AromaScores{Amplifier: 4, Transformer: 4},
		},
		{
			name:       "all-zero scores — Reactor wins by priority",
			answers:    map[string]string{},
			wantType:   TypeReactor,
			wantScores: AromaScores{},
		},
		{
			name: "reactor override — wins despite amplifier dominating on points",
			answers: map[string]string{
				"skin_feel":           "oily",           // Amp+3
				"temperature":         "warm",           // Amp+2
				"fragrance_longevity": "strong_all_day", // Amp+2
				"skin_reaction":       "yes_reacts",     // Reactor+5 + unconditional override
				"hair_color":          "dark",           // Amp+1
				"body_type":           "heavier",        // Amp+2
				"sweating":            "yes_easily",     // Amp+2
				"gender":              "female",
			},
			// Amplifier=12, Reactor=5 on raw points — but override forces Reactor
			wantType:   TypeReactor,
			wantScores: AromaScores{Amplifier: 12, Reactor: 5},
		},
		{
			name: "real frontend payload (labels mapped to values) — amplifier",
			answers: map[string]string{
				"skin_feel":           "oily",
				"temperature":         "warm",
				"fragrance_longevity": "strong_all_day",
				"skin_reaction":       "no_reaction",
				"hair_color":          "dark",
				"body_type":           "athletic",
				"sweating":            "yes_easily",
				"gender":              "male",
			},
			wantType:   TypeAmplifier,
			wantScores: AromaScores{Amplifier: 11, Transformer: 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotType, gotScores := ScoreSurvey(tt.answers)
			if gotType != tt.wantType {
				t.Errorf("type = %q, want %q; scores = %+v", gotType, tt.wantType, gotScores)
			}
			if gotScores != tt.wantScores {
				t.Errorf("scores = %+v, want %+v", gotScores, tt.wantScores)
			}
		})
	}
}
