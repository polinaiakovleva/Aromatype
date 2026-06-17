package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func upsertUser(ctx context.Context, pool *pgxpool.Pool, telegramID int64) (int, error) {
	var userID int
	err := pool.QueryRow(ctx, `
		INSERT INTO users (telegram_id) VALUES ($1)
		ON CONFLICT (telegram_id) DO UPDATE SET telegram_id = EXCLUDED.telegram_id
		RETURNING id`,
		telegramID,
	).Scan(&userID)
	if err != nil {
		return 0, fmt.Errorf("upsertUser: %w", err)
	}
	return userID, nil
}
