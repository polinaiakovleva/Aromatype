package http

import "aromatype/internal/domain"

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func ptrStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func toPerfumeDTO(p domain.Perfume) PerfumeDTO {
	return PerfumeDTO{
		ID:          p.ID,
		Name:        p.Name,
		Brand:       p.Brand,
		ImageURL:    derefStr(p.ImageURL),
		Description: derefStr(p.Description),
		Gender:      string(p.Gender),
		Price:       p.Price,
		Accords:     p.Accords,
		NotesTop:    p.NotesTop,
		NotesMiddle: p.NotesMiddle,
		NotesBase:   p.NotesBase,
	}
}

func toPerfumeDTOs(perfumes []domain.Perfume) []PerfumeDTO {
	out := make([]PerfumeDTO, 0, len(perfumes))
	for _, p := range perfumes {
		out = append(out, toPerfumeDTO(p))
	}
	return out
}

func fromPerfumeInputDTO(in PerfumeInputDTO) domain.Perfume {
	return domain.Perfume{
		Name:        in.Name,
		Brand:       in.Brand,
		ImageURL:    ptrStr(in.ImageURL),
		Description: ptrStr(in.Description),
		Gender:      domain.Gender(in.Gender),
		Price:       in.Price,
		Accords:     in.Accords,
		NotesTop:    in.NotesTop,
		NotesMiddle: in.NotesMiddle,
		NotesBase:   in.NotesBase,
	}
}

func toSurveyResponseDTO(profile domain.Profile) SurveyResponseDTO {
	recs := make([]RecommendationDTO, 0, len(profile.Recommendations))
	for _, r := range profile.Recommendations {
		recs = append(recs, RecommendationDTO{
			Perfume: toPerfumeDTO(r.Perfume),
			Reason:  r.Reason,
		})
	}
	return SurveyResponseDTO{
		Profile:         profile.Description,
		Recommendations: recs,
	}
}

func toCartResponseDTO(items []domain.CartItem) CartResponseDTO {
	out := make([]CartItemDTO, 0, len(items))
	for _, it := range items {
		out = append(out, CartItemDTO{Perfume: toPerfumeDTO(it.Perfume), Quantity: it.Quantity})
	}
	return CartResponseDTO{Items: out}
}
