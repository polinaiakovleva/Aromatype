package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"aromatype/internal/domain"
)

type CartRepository struct {
	pool *pgxpool.Pool
}

func NewCartRepository(pool *pgxpool.Pool) *CartRepository {
	return &CartRepository{pool: pool}
}


func (r *CartRepository) Get(ctx context.Context, telegramID int64) ([]domain.CartItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT p.id, p.name, p.brand, p.image_url, p.description, p.gender,
		       p.price, p.accords, p.notes_top, p.notes_middle, p.notes_base,
		       ci.quantity
		FROM cart_items ci
		JOIN perfumes p ON p.id = ci.perfume_id
		WHERE ci.user_id = (SELECT id FROM users WHERE telegram_id = $1)
		ORDER BY p.id`,
		telegramID,
	)
	if err != nil {
		return nil, fmt.Errorf("Get cart: %w", err)
	}
	defer rows.Close()

	items := make([]domain.CartItem, 0)
	for rows.Next() {
		var item domain.CartItem
		var gender *string
		if err := rows.Scan(
			&item.Perfume.ID, &item.Perfume.Name, &item.Perfume.Brand,
			&item.Perfume.ImageURL, &item.Perfume.Description, &gender,
			&item.Perfume.Price, &item.Perfume.Accords, &item.Perfume.NotesTop,
			&item.Perfume.NotesMiddle, &item.Perfume.NotesBase,
			&item.Quantity,
		); err != nil {
			return nil, fmt.Errorf("Get cart scan: %w", err)
		}
		if gender != nil {
			item.Perfume.Gender = domain.Gender(*gender)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Get cart rows: %w", err)
	}
	return items, nil
}

func (r *CartRepository) Add(ctx context.Context, telegramID int64, perfumeID int) error {
	userID, err := upsertUser(ctx, r.pool, telegramID)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO cart_items (user_id, perfume_id, quantity)
		VALUES ($1, $2, 1)
		ON CONFLICT (user_id, perfume_id)
		DO UPDATE SET quantity = cart_items.quantity + 1`,
		userID, perfumeID,
	)
	if err != nil {
		return fmt.Errorf("Add cart: %w", err)
	}
	return nil
}

func (r *CartRepository) Increment(ctx context.Context, telegramID int64, perfumeID int) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE cart_items
		SET quantity = quantity + 1
		WHERE user_id = (SELECT id FROM users WHERE telegram_id = $1)
		AND perfume_id = $2`,
		telegramID, perfumeID,
	)
	if err != nil {
		return fmt.Errorf("Increment cart: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotInCart
	}
	return nil
}

func (r *CartRepository) Decrement(ctx context.Context, telegramID int64, perfumeID int) error {
	tag, err := r.pool.Exec(ctx, `
		WITH updated AS (
			UPDATE cart_items
			SET quantity = quantity - 1
			WHERE user_id = (SELECT id FROM users WHERE telegram_id = $1)
			AND perfume_id = $2
			RETURNING user_id, perfume_id, quantity
		)
		DELETE FROM cart_items
		WHERE (user_id, perfume_id) IN (
			SELECT user_id, perfume_id FROM updated WHERE quantity <= 0
		)`,
		telegramID, perfumeID,
	)
	if err != nil {
		return fmt.Errorf("Decrement cart: %w", err)
	}
	_ = tag
	return nil
}

func (r *CartRepository) Remove(ctx context.Context, telegramID int64, perfumeID int) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM cart_items
		WHERE user_id = (SELECT id FROM users WHERE telegram_id = $1)
		AND perfume_id = $2`,
		telegramID, perfumeID,
	)
	if err != nil {
		return fmt.Errorf("Remove cart: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotInCart
	}
	return nil
}
