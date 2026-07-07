package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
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

func (r *OrderRepository) Create(ctx context.Context, telegramID int64, items []domain.OrderItemInput, currency, phone, email, deliveryAddress string) (domain.Order, error) {
	userID, err := upsertUser(ctx, r.pool, telegramID)
	if err != nil {
		return domain.Order{}, err
	}

	totalCents := 0
	for _, it := range items {
		totalCents += it.AmountCents
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Order{}, fmt.Errorf("Create order: begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var o domain.Order
	err = tx.QueryRow(ctx, `
		INSERT INTO orders (user_id, amount_cents, currency, phone, email, delivery_address)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, user_id, status, amount_cents, currency, phone, email, delivery_address, created_at, updated_at`,
		userID, totalCents, currency, phone, email, deliveryAddress,
	).Scan(&o.ID, &o.UserID, &o.Status, &o.AmountCents, &o.Currency, &o.Phone, &o.Email, &o.DeliveryAddress, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return domain.Order{}, fmt.Errorf("Create order: %w", err)
	}

	o.Items = make([]domain.OrderItem, 0, len(items))
	for _, it := range items {
		var oi domain.OrderItem
		err = tx.QueryRow(ctx, `
			INSERT INTO order_items (order_id, perfume_id, quantity, amount_cents)
			VALUES ($1, $2, $3, $4)
			RETURNING id, order_id, perfume_id, quantity, amount_cents`,
			o.ID, it.PerfumeID, it.Quantity, it.AmountCents,
		).Scan(&oi.ID, &oi.OrderID, &oi.PerfumeID, &oi.Quantity, &oi.AmountCents)
		if err != nil {
			return domain.Order{}, fmt.Errorf("Create order item: %w", err)
		}
		o.Items = append(o.Items, oi)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Order{}, fmt.Errorf("Create order: commit: %w", err)
	}
	return o, nil
}

func scanOrderRow(row pgx.Row) (domain.Order, error) {
	var o domain.Order
	var provider, providerRef, phone, email, deliveryAddress pgtype.Text
	err := row.Scan(
		&o.ID, &o.UserID, &o.Status, &o.AmountCents, &o.Currency,
		&provider, &providerRef, &phone, &email, &deliveryAddress,
		&o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return domain.Order{}, err
	}
	o.Provider = provider.String
	o.ProviderRef = providerRef.String
	o.Phone = phone.String
	o.Email = email.String
	o.DeliveryAddress = deliveryAddress.String
	return o, nil
}

func (r *OrderRepository) itemsByOrderID(ctx context.Context, orderID int) ([]domain.OrderItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT oi.id, oi.order_id, oi.perfume_id, oi.quantity, oi.amount_cents,
		       COALESCE(p.name, ''), COALESCE(p.brand, '')
		FROM order_items oi
		LEFT JOIN perfumes p ON p.id = oi.perfume_id
		WHERE oi.order_id = $1
		ORDER BY oi.id`, orderID)
	if err != nil {
		return nil, fmt.Errorf("itemsByOrderID: %w", err)
	}
	defer rows.Close()

	items := make([]domain.OrderItem, 0)
	for rows.Next() {
		var oi domain.OrderItem
		var perfumeID pgtype.Int4
		if err := rows.Scan(&oi.ID, &oi.OrderID, &perfumeID, &oi.Quantity, &oi.AmountCents, &oi.PerfumeName, &oi.PerfumeBrand); err != nil {
			return nil, fmt.Errorf("itemsByOrderID scan: %w", err)
		}
		if perfumeID.Valid {
			oi.PerfumeID = int(perfumeID.Int32)
		}
		items = append(items, oi)
	}
	return items, rows.Err()
}

func (r *OrderRepository) GetByID(ctx context.Context, id int) (domain.Order, error) {
	o, err := scanOrderRow(r.pool.QueryRow(ctx, `
		SELECT id, user_id, status, amount_cents, currency, provider, provider_ref, phone, email, delivery_address, created_at, updated_at
		FROM orders WHERE id = $1`, id,
	))
	if err != nil {
		return domain.Order{}, fmt.Errorf("GetByID order: %w", err)
	}
	items, err := r.itemsByOrderID(ctx, id)
	if err != nil {
		return domain.Order{}, err
	}
	o.Items = items
	return o, nil
}

func (r *OrderRepository) GetByIDForUser(ctx context.Context, id int, telegramID int64) (domain.Order, error) {
	o, err := scanOrderRow(r.pool.QueryRow(ctx, `
		SELECT id, user_id, status, amount_cents, currency, provider, provider_ref, phone, email, delivery_address, created_at, updated_at
		FROM orders
		WHERE id = $1 AND user_id = (SELECT id FROM users WHERE telegram_id = $2)`,
		id, telegramID,
	))
	if err != nil {
		return domain.Order{}, domain.ErrOrderNotFound
	}
	return o, nil
}

func (r *OrderRepository) GetByProviderRef(ctx context.Context, providerRef string) (domain.Order, error) {
	o, err := scanOrderRow(r.pool.QueryRow(ctx, `
		SELECT id, user_id, status, amount_cents, currency, provider, provider_ref, phone, email, delivery_address, created_at, updated_at
		FROM orders WHERE provider_ref = $1`, providerRef,
	))
	if err != nil {
		return domain.Order{}, domain.ErrOrderNotFound
	}
	return o, nil
}

func (r *OrderRepository) AttachPayment(ctx context.Context, id int, provider, providerRef string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE orders SET provider=$1, provider_ref=$2, updated_at=NOW() WHERE id=$3`,
		provider, providerRef, id,
	)
	return err
}

func (r *OrderRepository) GetByUser(ctx context.Context, telegramID int64) ([]domain.Order, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, status, amount_cents, currency, provider, provider_ref, phone, email, delivery_address, created_at, updated_at
		FROM orders
		WHERE user_id = (SELECT id FROM users WHERE telegram_id = $1)
		ORDER BY created_at DESC`,
		telegramID,
	)
	if err != nil {
		return nil, fmt.Errorf("GetByUser orders: %w", err)
	}

	orders := make([]domain.Order, 0)
	orderIDs := make([]int, 0)
	for rows.Next() {
		o, err := scanOrderRow(rows)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("GetByUser orders scan: %w", err)
		}
		orders = append(orders, o)
		orderIDs = append(orderIDs, o.ID)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(orders) == 0 {
		return orders, nil
	}

	itemRows, err := r.pool.Query(ctx, `
		SELECT oi.id, oi.order_id, oi.perfume_id, oi.quantity, oi.amount_cents,
		       COALESCE(p.name, ''), COALESCE(p.brand, '')
		FROM order_items oi
		LEFT JOIN perfumes p ON p.id = oi.perfume_id
		WHERE oi.order_id = ANY($1)
		ORDER BY oi.id`, orderIDs)
	if err != nil {
		return nil, fmt.Errorf("GetByUser order items: %w", err)
	}
	defer itemRows.Close()

	itemsByOrder := make(map[int][]domain.OrderItem, len(orderIDs))
	for itemRows.Next() {
		var oi domain.OrderItem
		var perfumeID pgtype.Int4
		if err := itemRows.Scan(&oi.ID, &oi.OrderID, &perfumeID, &oi.Quantity, &oi.AmountCents, &oi.PerfumeName, &oi.PerfumeBrand); err != nil {
			return nil, fmt.Errorf("GetByUser order items scan: %w", err)
		}
		if perfumeID.Valid {
			oi.PerfumeID = int(perfumeID.Int32)
		}
		itemsByOrder[oi.OrderID] = append(itemsByOrder[oi.OrderID], oi)
	}
	if err := itemRows.Err(); err != nil {
		return nil, err
	}
	for i := range orders {
		orders[i].Items = itemsByOrder[orders[i].ID]
	}
	return orders, nil
}

func (r *OrderRepository) UpdateStatus(ctx context.Context, id int, status domain.OrderStatus, providerRef string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE orders SET status=$1, provider_ref=$2, updated_at=NOW() WHERE id=$3`,
		string(status), providerRef, id,
	)
	return err
}

func (r *OrderRepository) Cancel(ctx context.Context, id int, telegramID int64) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE orders SET status='cancelled', updated_at=NOW()
		WHERE id=$1
		  AND status='pending'
		  AND user_id=(SELECT id FROM users WHERE telegram_id=$2)`,
		id, telegramID,
	)
	if err != nil {
		return fmt.Errorf("Cancel order: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrOrderNotFound
	}
	return nil
}
