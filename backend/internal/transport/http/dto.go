package http

type PerfumeDTO struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Brand       string   `json:"brand"`
	ImageURL    string   `json:"image_url"`
	Description string   `json:"description"`
	Gender      string   `json:"gender"`
	Price       int      `json:"price"`
	Accords     []string `json:"accords"`
	NotesTop    []string `json:"notes_top"`
	NotesMiddle []string `json:"notes_middle"`
	NotesBase   []string `json:"notes_base"`
}

type PerfumeInputDTO struct {
	Name        string   `json:"name"`
	Brand       string   `json:"brand"`
	ImageURL    string   `json:"image_url"`
	Description string   `json:"description"`
	Gender      string   `json:"gender"`
	Price       int      `json:"price"`
	Accords     []string `json:"accords"`
	NotesTop    []string `json:"notes_top"`
	NotesMiddle []string `json:"notes_middle"`
	NotesBase   []string `json:"notes_base"`
}

type SurveyRequestDTO struct {
	Gender    string   `json:"gender"`
	Occasion  string   `json:"occasion"`
	Season    string   `json:"season"`
	Mood      string   `json:"mood"`
	Intensity string   `json:"intensity"`
	Families  []string `json:"families"`
}

type RecommendationDTO struct {
	Perfume PerfumeDTO `json:"perfume"`
	Reason  string     `json:"reason"`
}

type SurveyResponseDTO struct {
	Profile         string              `json:"profile"`
	Recommendations []RecommendationDTO `json:"recommendations"`
}

type CartItemDTO struct {
	Perfume  PerfumeDTO `json:"perfume"`
	Quantity int        `json:"quantity"`
}

type CartResponseDTO struct {
	Items []CartItemDTO `json:"items"`
}

type PerfumeIDRequestDTO struct {
	PerfumeID int `json:"perfume_id"`
}

type OrderDTO struct {
	ID          int    `json:"id"`
	PerfumeID   int    `json:"perfume_id"`
	Status      string `json:"status"`
	AmountCents int    `json:"amount_cents"`
	Currency    string `json:"currency"`
	CreatedAt   string `json:"created_at"`
}
