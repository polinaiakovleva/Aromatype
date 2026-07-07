package usecase

import (
	"context"

	"aromatype/internal/domain"
)

type PerfumeRepository interface {
	GetAll(ctx context.Context) ([]domain.Perfume, error)
	GetPage(ctx context.Context, limit, offset int) ([]domain.Perfume, int, error)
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
	Get(ctx context.Context, telegramID int64) ([]domain.Perfume, error)
	Add(ctx context.Context, telegramID int64, perfumeID int) error
	Remove(ctx context.Context, telegramID int64, perfumeID int) error
}

type Recommender interface {
	Recommend(ctx context.Context, survey domain.SurveyInput, candidates []domain.Perfume) (domain.Profile, error)
}

type AuthVerifier interface {
	Verify(initData string) (int64, error)
}

type OrderRepository interface {
	Create(ctx context.Context, telegramID int64, items []domain.OrderItemInput, currency, phone, email, deliveryAddress string) (domain.Order, error)
	GetByID(ctx context.Context, id int) (domain.Order, error)
	GetByIDForUser(ctx context.Context, id int, telegramID int64) (domain.Order, error)
	GetByUser(ctx context.Context, telegramID int64) ([]domain.Order, error)
	GetByProviderRef(ctx context.Context, providerRef string) (domain.Order, error)
	UpdateStatus(ctx context.Context, id int, status domain.OrderStatus, providerRef string) error
	AttachPayment(ctx context.Context, id int, provider, providerRef string) error
	Cancel(ctx context.Context, id int, telegramID int64) error
}

// PaymentProvider abstracts the external payment gateway (YooKassa in production).
type PaymentProvider interface {
	// CreatePayment starts a redirect-flow payment and returns the confirmation URL
	// the user must be sent to, plus the provider's own payment ID (providerRef).
	CreatePayment(ctx context.Context, amountCents int64, currency, description, returnURL string, metadata map[string]string) (confirmationURL string, providerRef string, err error)
	// GetPayment re-fetches the authoritative payment status from the provider —
	// used to verify webhook notifications instead of trusting their body.
	GetPayment(ctx context.Context, providerRef string) (status string, metadata map[string]string, err error)
}

// AromaExplainer generates a human-readable explanation and fragrance families for
// a classified aroma type. Implemented by the LLM client.
type AromaExplainer interface {
	ExplainAromaType(ctx context.Context, aromaType string, topFactors []string) (domain.AromaExplanation, error)
}

// UserRepository persists user-level data (aroma type profile, etc.).
type UserRepository interface {
	SaveAromaType(ctx context.Context, telegramID int64, result domain.AromaTypeResult) error
	// GetAromaType returns (result, true, nil) if the user has a stored result,
	// or (zero, false, nil) if the user has never completed the survey.
	GetAromaType(ctx context.Context, telegramID int64) (domain.AromaTypeResult, bool, error)
}
