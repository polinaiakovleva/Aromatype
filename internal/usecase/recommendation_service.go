package usecase

import (
	"context"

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

	candidates, err := s.perfumes.GetAll(ctx)
	if err != nil {
		return domain.Profile{}, err
	}

	return s.recommender.Recommend(ctx, survey, candidates)
}
