package usecase

import (
	"context"

	"aromatype/internal/domain"
)

type CartService struct {
	cart CartRepository
}

func NewCartService(cart CartRepository) *CartService {
	return &CartService{cart: cart}
}

func (s *CartService) GetCart(ctx context.Context, telegramID int64) ([]domain.CartItem, error) {
	return s.cart.Get(ctx, telegramID)
}

func (s *CartService) AddToCart(ctx context.Context, telegramID int64, perfumeID int) error {
	return s.cart.Add(ctx, telegramID, perfumeID)
}

func (s *CartService) Increment(ctx context.Context, telegramID int64, perfumeID int) error {
	return s.cart.Increment(ctx, telegramID, perfumeID)
}

func (s *CartService) Decrement(ctx context.Context, telegramID int64, perfumeID int) error {
	return s.cart.Decrement(ctx, telegramID, perfumeID)
}

func (s *CartService) RemoveFromCart(ctx context.Context, telegramID int64, perfumeID int) error {
	return s.cart.Remove(ctx, telegramID, perfumeID)
}
