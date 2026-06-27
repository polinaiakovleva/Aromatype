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


func (r *FavoriteRepository) Get(ctx context.Context, telegramID int64) ([]domain.Perfume, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT p.id, p.name, p.brand, p.image_url, p.description, p.gender,
		       p.price, p.accords, p.notes_top, p.notes_middle, p.notes_base
		FROM favorites f
		JOIN perfumes p ON p.id = f.perfume_id
		WHERE f.user_id = (SELECT id FROM users WHERE telegram_id = $1)
		ORDER BY p.id`,
		telegramID,
	)
	if err != nil {
		return nil, fmt.Errorf("Get favorites: %w", err)
	}
	defer rows.Close()

	perfumes := make([]domain.Perfume, 0)
	for rows.Next() {
		var p domain.Perfume
		var gender *string
		if err := rows.Scan(
			&p.ID, &p.Name, &p.Brand, &p.ImageURL, &p.Description, &gender,
			&p.Price, &p.Accords, &p.NotesTop, &p.NotesMiddle, &p.NotesBase,
		); err != nil {
			return nil, fmt.Errorf("Get favorites scan: %w", err)
		}
		if gender != nil {
			p.Gender = domain.Gender(*gender)
		}
		perfumes = append(perfumes, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Get favorites rows: %w", err)
	}
	return perfumes, nil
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
