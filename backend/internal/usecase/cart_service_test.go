package usecase

import (
	"context"
	"errors"
	"testing"

	"aromatype/internal/domain"
)

type mockCartRepo struct {
	items map[int64]map[int]int
	err   error
}

func newMockCartRepo() *mockCartRepo {
	return &mockCartRepo{items: make(map[int64]map[int]int)}
}

func (m *mockCartRepo) Get(ctx context.Context, telegramID int64) ([]domain.CartItem, error) {
	if m.err != nil {
		return nil, m.err
	}
	var result []domain.CartItem
	for perfumeID, qty := range m.items[telegramID] {
		result = append(result, domain.CartItem{
			Perfume:  domain.Perfume{ID: perfumeID},
			Quantity: qty,
		})
	}
	return result, nil
}

func (m *mockCartRepo) Add(ctx context.Context, telegramID int64, perfumeID int) error {
	if m.err != nil {
		return m.err
	}
	if m.items[telegramID] == nil {
		m.items[telegramID] = make(map[int]int)
	}
	m.items[telegramID][perfumeID]++
	return nil
}

func (m *mockCartRepo) Increment(ctx context.Context, telegramID int64, perfumeID int) error {
	if m.err != nil {
		return m.err
	}
	if m.items[telegramID] == nil {
		m.items[telegramID] = make(map[int]int)
	}
	m.items[telegramID][perfumeID]++
	return nil
}

func (m *mockCartRepo) Decrement(ctx context.Context, telegramID int64, perfumeID int) error {
	if m.err != nil {
		return m.err
	}
	if m.items[telegramID] != nil && m.items[telegramID][perfumeID] > 0 {
		m.items[telegramID][perfumeID]--
	}
	return nil
}

func (m *mockCartRepo) Remove(ctx context.Context, telegramID int64, perfumeID int) error {
	if m.err != nil {
		return m.err
	}
	if m.items[telegramID] != nil {
		delete(m.items[telegramID], perfumeID)
	}
	return nil
}

func TestCart_AddToCart(t *testing.T) {
	repo := newMockCartRepo()
	svc := NewCartService(repo)

	err := svc.AddToCart(context.Background(), 1, 42)
	if err != nil {
		t.Fatalf("AddToCart вернул ошибку: %v", err)
	}
	if repo.items[1][42] != 1 {
		t.Fatalf("ожидали quantity=1, получили %d", repo.items[1][42])
	}
}

func TestCart_GetCart(t *testing.T) {
	repo := newMockCartRepo()
	svc := NewCartService(repo)

	svc.AddToCart(context.Background(), 1, 10)
	svc.AddToCart(context.Background(), 1, 20)

	items, err := svc.GetCart(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetCart вернул ошибку: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("ожидали 2 товара, получили %d", len(items))
	}
}

func TestCart_RemoveFromCart(t *testing.T) {
	repo := newMockCartRepo()
	svc := NewCartService(repo)

	svc.AddToCart(context.Background(), 1, 42)
	err := svc.RemoveFromCart(context.Background(), 1, 42)
	if err != nil {
		t.Fatalf("RemoveFromCart вернул ошибку: %v", err)
	}
	if _, exists := repo.items[1][42]; exists {
		t.Fatal("товар должен был удалиться, но остался")
	}
}

func TestCart_Decrement(t *testing.T) {
	repo := newMockCartRepo()
	svc := NewCartService(repo)

	svc.AddToCart(context.Background(), 1, 42)
	svc.Increment(context.Background(), 1, 42)

	err := svc.Decrement(context.Background(), 1, 42)
	if err != nil {
		t.Fatalf("Decrement вернул ошибку: %v", err)
	}
	if repo.items[1][42] != 1 {
		t.Fatalf("ожидали quantity=1 после Decrement, получили %d", repo.items[1][42])
	}
}

func TestCart_RepoError(t *testing.T) {
	repo := newMockCartRepo()
	repo.err = errors.New("db down")
	svc := NewCartService(repo)

	err := svc.AddToCart(context.Background(), 1, 42)
	if err == nil {
		t.Fatal("ожидали ошибку от репозитория, но её нет")
	}
}
