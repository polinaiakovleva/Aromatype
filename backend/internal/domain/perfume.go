package domain

type Gender string

const (
	GenderMale   Gender = "мужской"
	GenderFemale Gender = "женский"
	GenderUnisex Gender = "унисекс"
)

func (g Gender) IsValid() bool {
	switch g {
	case GenderMale, GenderFemale, GenderUnisex:
		return true
	default:
		return false
	}
}

type Perfume struct {
	ID          int
	Name        string
	Brand       string
	ImageURL    *string
	Description *string
	Gender      Gender
	Price       int
	Accords     []string
	NotesTop    []string
	NotesMiddle []string
	NotesBase   []string
}
