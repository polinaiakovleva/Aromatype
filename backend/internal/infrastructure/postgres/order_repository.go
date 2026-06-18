package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"aromatype/internal/domain"
)

type OrderRepository struct {
	pool *pgxpool.Pool
}

func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{pool: pool}
}

// Create resolves telegramID → users.id (upsert), then inserts the order.
func (r *OrderRepository) Create(ctx context.Context, telegramID int64, perfumeID, amountCents int, currency string) (domain.Order, error) {
	userID, err := upsertUser(ctx, r.pool, telegramID)
	if err != nil {
		return domain.Order{}, err
	}
	var o domain.Order
	err = r.pool.QueryRow(ctx, `
		INSERT INTO orders (user_id, perfume_id, amount_cents, currency)
		VALUES ($1, $2, $3, $4)
		RETURNING id, user_id, perfume_id, status, amount_cents, currency, created_at, updated_at`,
		userID, perfumeID, amountCents, currency,
	).Scan(&o.ID, &o.UserID, &o.PerfumeID, &o.Status, &o.AmountCents, &o.Currency, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return domain.Order{}, fmt.Errorf("Create order: %w", err)
	}
	return o, nil
}

func (r *OrderRepository) GetByID(ctx context.Context, id int) (domain.Order, error) {
	var o domain.Order
	var provider, providerRef pgtype.Text
	var perfumeID pgtype.Int4
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, perfume_id, status, amount_cents, currency, provider, provider_ref, created_at, updated_at
		FROM orders WHERE id = $1`, id,
	).Scan(&o.ID, &o.UserID, &perfumeID, &o.Status, &o.AmountCents, &o.Currency, &provider, &providerRef, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return domain.Order{}, fmt.Errorf("GetByID order: %w", err)
	}
	if perfumeID.Valid {
		o.PerfumeID = int(perfumeID.Int32)
	}
	o.Provider = provider.String
	o.ProviderRef = providerRef.String
	return o, nil
}

func (r *OrderRepository) UpdateStatus(ctx context.Context, id int, status domain.OrderStatus, providerRef string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE orders SET status=$1, provider_ref=$2, updated_at=NOW() WHERE id=$3`,
		string(status), providerRef, id,
	)
	return err
}
