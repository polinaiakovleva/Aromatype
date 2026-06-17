package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"aromatype/internal/domain"
)

type FavoriteRepository struct {
	pool *pgxpool.Pool
}

func NewFavoriteRepository(pool *pgxpool.Pool) *FavoriteRepository {
	return &FavoriteRepository{pool: pool}
}


func (r *FavoriteRepository) Get(ctx context.Context, telegramID int64) ([]int, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT perfume_id
		FROM favorites
		WHERE user_id = (SELECT id FROM users WHERE telegram_id = $1)
		ORDER BY perfume_id`,
		telegramID,
	)
	if err != nil {
		return nil, fmt.Errorf("Get favorites: %w", err)
	}
	defer rows.Close()

	ids := make([]int, 0)
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("Get favorites scan: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Get favorites rows: %w", err)
	}
	return ids, nil
}

func (r *FavoriteRepository) Add(ctx context.Context, telegramID int64, perfumeID int) error {
	userID, err := upsertUser(ctx, r.pool, telegramID)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO favorites (user_id, perfume_id)
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING`,
		userID, perfumeID,
	)
	if err != nil {
		return fmt.Errorf("Add favorite: %w", err)
	}
	return nil
}

func (r *FavoriteRepository) Remove(ctx context.Context, telegramID int64, perfumeID int) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM favorites
		WHERE user_id = (SELECT id FROM users WHERE telegram_id = $1)
		AND perfume_id = $2`,
		telegramID, perfumeID,
	)
	if err != nil {
		return fmt.Errorf("Remove favorite: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotInFavorites
	}
	return nil
}
