package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"aromatype/internal/domain"
)

type AromaTypeRepository struct {
	pool *pgxpool.Pool
}

func NewAromaTypeRepository(pool *pgxpool.Pool) *AromaTypeRepository {
	return &AromaTypeRepository{pool: pool}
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
