package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"aromatype/internal/domain"
)

type AromaTypeRepository struct {
	pool *pgxpool.Pool
}

func NewAromaTypeRepository(pool *pgxpool.Pool) *AromaTypeRepository {
	return &AromaTypeRepository{pool: pool}
}

// GetAromaType returns the stored aroma type result for a user.
// Returns (zero, false, nil) when the user exists but has no completed survey,
// or when the user does not exist yet.
func (r *AromaTypeRepository) GetAromaType(ctx context.Context, telegramID int64) (domain.AromaTypeResult, bool, error) {
	var res domain.AromaTypeResult
	err := r.pool.QueryRow(ctx, `
		SELECT aroma_type, aroma_type_explanation, aroma_type_families, aroma_survey_completed_at
		FROM users
		WHERE telegram_id = $1 AND aroma_type IS NOT NULL`,
		telegramID,
	).Scan(&res.AromaType, &res.Explanation, &res.Families, &res.CompletedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.AromaTypeResult{}, false, nil
		}
		return domain.AromaTypeResult{}, false, fmt.Errorf("GetAromaType: %w", err)
	}
	return res, true, nil
}

// SaveAromaType upserts the user row and writes aroma type profile fields.
func (r *AromaTypeRepository) SaveAromaType(ctx context.Context, telegramID int64, result domain.AromaTypeResult) error {
	userID, err := upsertUser(ctx, r.pool, telegramID)
	if err != nil {
		return err
	}

	completedAt := result.CompletedAt
	if completedAt.IsZero() {
		completedAt = time.Now()
	}

	_, err = r.pool.Exec(ctx, `
		UPDATE users
		SET aroma_type                = $2,
		    aroma_type_explanation    = $3,
		    aroma_type_families       = $4,
		    aroma_survey_completed_at = $5
		WHERE id = $1`,
		userID, result.AromaType, result.Explanation, result.Families, completedAt,
	)
	if err != nil {
		return fmt.Errorf("SaveAromaType: %w", err)
	}
	return nil
}
