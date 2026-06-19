package usecase

import (
	"context"

	"aromatype/internal/domain"
)

type FavoriteService struct {
	favorites FavoriteRepository
}

func NewFavoriteService(favorites FavoriteRepository) *FavoriteService {
	return &FavoriteService{favorites: favorites}
}

func (s *FavoriteService) GetFavorites(ctx context.Context, telegramID int64) ([]domain.Perfume, error) {
	return s.favorites.Get(ctx, telegramID)
}

func (s *FavoriteService) AddFavorite(ctx context.Context, telegramID int64, perfumeID int) error {
	return s.favorites.Add(ctx, telegramID, perfumeID)
}

func (s *FavoriteService) RemoveFavorite(ctx context.Context, telegramID int64, perfumeID int) error {
	return s.favorites.Remove(ctx, telegramID, perfumeID)
}
