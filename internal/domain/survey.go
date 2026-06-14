package domain

type SurveyInput struct {
	Lifestyle string
	Mood      string
	Occasion  string
	Season    string
	Intensity string
}

func (s SurveyInput) Validate() error {
	if s.Lifestyle == "" || s.Mood == "" || s.Occasion == "" ||
		s.Season == "" || s.Intensity == "" {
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
