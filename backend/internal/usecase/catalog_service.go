package usecase

import (
	"context"

	"aromatype/internal/domain"
)

type CatalogService struct {
	perfumes PerfumeRepository
}

func NewCatalogService(perfumes PerfumeRepository) *CatalogService {
	return &CatalogService{perfumes: perfumes}
}

func (s *CatalogService) ListPerfumes(ctx context.Context) ([]domain.Perfume, error) {
	return s.perfumes.GetAll(ctx)
}

func (s *CatalogService) ListPerfumesPaged(ctx context.Context, limit, offset int) ([]domain.Perfume, int, error) {
	return s.perfumes.GetPage(ctx, limit, offset)
}

func (s *CatalogService) GetPerfume(ctx context.Context, id int) (domain.Perfume, error) {
	return s.perfumes.GetByID(ctx, id)
}

func (s *CatalogService) CreatePerfume(ctx context.Context, p domain.Perfume) (int, error) {
	if p.Gender != "" && !p.Gender.IsValid() {
		return 0, domain.ErrInvalidGender
	}
	return s.perfumes.Create(ctx, p)
}

func (s *CatalogService) ImportPerfumes(ctx context.Context, perfumes []domain.Perfume) ([]int, error) {
	ids := make([]int, 0, len(perfumes))
	for _, p := range perfumes {
		if p.Gender != "" && !p.Gender.IsValid() {
			return ids, domain.ErrInvalidGender
		}
		id, err := s.perfumes.Create(ctx, p)
		if err != nil {
			return ids, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func (s *CatalogService) DeletePerfume(ctx context.Context, id int) error {
	return s.perfumes.Delete(ctx, id)
}
