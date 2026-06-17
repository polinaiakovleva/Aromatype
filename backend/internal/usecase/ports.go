package usecase

import (
	"context"

	"aromatype/internal/domain"
)

type PerfumeRepository interface {
	GetAll(ctx context.Context) ([]domain.Perfume, error)
	GetByID(ctx context.Context, id int) (domain.Perfume, error)
	Create(ctx context.Context, p domain.Perfume) (int, error)
	Delete(ctx context.Context, id int) error
}

type CartRepository interface {
	Get(ctx context.Context, telegramID int64) ([]domain.CartItem, error)
	Add(ctx context.Context, telegramID int64, perfumeID int) error
	Increment(ctx context.Context, telegramID int64, perfumeID int) error
	Decrement(ctx context.Context, telegramID int64, perfumeID int) error
	Remove(ctx context.Context, telegramID int64, perfumeID int) error
}

type FavoriteRepository interface {
	Get(ctx context.Context, telegramID int64) ([]int, error)
	Add(ctx context.Context, telegramID int64, perfumeID int) error
	Remove(ctx context.Context, telegramID int64, perfumeID int) error
}

type Recommender interface {
	Recommend(ctx context.Context, survey domain.SurveyInput, candidates []domain.Perfume) (domain.Profile, error)
}

type AuthVerifier interface {
	Verify(initData string) (int64, error)
}
