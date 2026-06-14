package domain

type SurveyInput struct {
	Gender    string
	Occasion  string
	Season    string
	Mood      string
	Intensity string
	Families  []string
}

func (s SurveyInput) Validate() error {
	if s.Gender == "" || s.Occasion == "" || s.Season == "" ||
		s.Mood == "" || s.Intensity == "" || len(s.Families) == 0 {
		return ErrIncompleteSurvey
	}
	return nil
}

// Один рекомендованный аромат с объяснением почему.
type Recommendation struct {
	Perfume Perfume
	Reason  string
}

// Ароматический профиль пользователя вместе с подобранными рекомендациями.
type Profile struct {
	Description     string
	Recommendations []Recommendation
}
