package usecase

import (
	"context"
	"testing"
	"time"

	"aromatype/internal/domain"
)

type fakeOrderRepo struct {
	order domain.Order
}

func (f *fakeOrderRepo) Create(ctx context.Context, telegramID int64, items []domain.OrderItemInput, currency, phone, email, deliveryAddress string) (domain.Order, error) {
	return f.order, nil
}
func (f *fakeOrderRepo) GetByID(ctx context.Context, id int) (domain.Order, error) { return f.order, nil }
func (f *fakeOrderRepo) GetByIDForUser(ctx context.Context, id int, telegramID int64) (domain.Order, error) {
	return f.order, nil
}
func (f *fakeOrderRepo) GetByUser(ctx context.Context, telegramID int64) ([]domain.Order, error) {
	return []domain.Order{f.order}, nil
}
func (f *fakeOrderRepo) GetByProviderRef(ctx context.Context, providerRef string) (domain.Order, error) {
	return f.order, nil
}
func (f *fakeOrderRepo) UpdateStatus(ctx context.Context, id int, status domain.OrderStatus, providerRef string) error {
	return nil
}
func (f *fakeOrderRepo) AttachPayment(ctx context.Context, id int, provider, providerRef string) error {
	return nil
}
func (f *fakeOrderRepo) Cancel(ctx context.Context, id int, telegramID int64) error { return nil }

type fakePaymentProvider struct {
	gotReturnURL string
}

func (f *fakePaymentProvider) CreatePayment(ctx context.Context, amountCents int64, currency, description, returnURL string, metadata map[string]string) (string, string, error) {
	f.gotReturnURL = returnURL
	return "https://provider.example.com/pay/123", "ref-123", nil
}
func (f *fakePaymentProvider) GetPayment(ctx context.Context, providerRef string) (string, map[string]string, error) {
	return "succeeded", nil, nil
}

// The browser lands back on this URL via a hard navigation (provider
// redirect or the mock page's own confirmation_url) — never a client-side
// SPA transition — so it must carry ?mode=shop or Telegram's Mini App
// router misroutes to the TMA survey tree on the reload (see App.tsx's
// resolveMode()). Regression test for that exact bug.
func TestOrderService_Pay_ReturnURLCarriesShopModeMarker(t *testing.T) {
	repo := &fakeOrderRepo{order: domain.Order{
		ID: 1, Status: domain.OrderStatusPending, AmountCents: 9900, Currency: "RUB",
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}}
	payment := &fakePaymentProvider{}
	svc := NewOrderService(repo, payment, "https://shop.example.com")

	if _, err := svc.Pay(context.Background(), 555, 1); err != nil {
		t.Fatalf("Pay: %v", err)
	}

	want := "https://shop.example.com/orders?mode=shop"
	if payment.gotReturnURL != want {
		t.Fatalf("returnURL = %q, want %q", payment.gotReturnURL, want)
	}
}
