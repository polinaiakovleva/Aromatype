package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"aromatype/internal/domain"
)

type PerfumeRepository struct {
	pool *pgxpool.Pool
}

func NewPerfumeRepository(pool *pgxpool.Pool) *PerfumeRepository {
	return &PerfumeRepository{pool: pool}
}

const perfumeColumns = `
	id, name, brand, image_url, description, gender, price,
	accords, notes_top, notes_middle, notes_base`

func scanPerfume(row pgx.Row) (domain.Perfume, error) {
	var p domain.Perfume
	var gender *string
	err := row.Scan(
		&p.ID, &p.Name, &p.Brand, &p.ImageURL, &p.Description, &gender, &p.Price,
		&p.Accords, &p.NotesTop, &p.NotesMiddle, &p.NotesBase,
	)
	if err != nil {
		return domain.Perfume{}, err
	}
	if gender != nil {
		p.Gender = domain.Gender(*gender)
	}
	return p, nil
}

func (r *PerfumeRepository) GetAll(ctx context.Context) ([]domain.Perfume, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+perfumeColumns+` FROM perfumes ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("GetAll: %w", err)
	}
	defer rows.Close()

	perfumes := make([]domain.Perfume, 0)
	for rows.Next() {
		p, err := scanPerfume(rows)
		if err != nil {
			return nil, fmt.Errorf("GetAll scan: %w", err)
		}
		perfumes = append(perfumes, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetAll rows: %w", err)
	}
	return perfumes, nil
}

func (r *PerfumeRepository) GetPage(ctx context.Context, limit, offset int) ([]domain.Perfume, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM perfumes`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("GetPage count: %w", err)
	}
	rows, err := r.pool.Query(ctx,
		`SELECT `+perfumeColumns+` FROM perfumes ORDER BY id LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("GetPage: %w", err)
	}
	defer rows.Close()
	perfumes := make([]domain.Perfume, 0, limit)
	for rows.Next() {
		p, err := scanPerfume(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("GetPage scan: %w", err)
		}
		perfumes = append(perfumes, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("GetPage rows: %w", err)
	}
	return perfumes, total, nil
}

func (r *PerfumeRepository) GetByID(ctx context.Context, id int) (domain.Perfume, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+perfumeColumns+` FROM perfumes WHERE id = $1`, id)
	p, err := scanPerfume(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Perfume{}, domain.ErrPerfumeNotFound
		}
		return domain.Perfume{}, fmt.Errorf("GetByID: %w", err)
	}
	return p, nil
}


func (r *PerfumeRepository) Create(ctx context.Context, p domain.Perfume) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO perfumes
			(name, brand, image_url, description, gender, price,
			 accords, notes_top, notes_middle, notes_base)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id`,
		p.Name, p.Brand, p.ImageURL, p.Description, string(p.Gender), p.Price,
		p.Accords, p.NotesTop, p.NotesMiddle, p.NotesBase,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("Create: %w", err)
	}
	return id, nil
}

func (r *PerfumeRepository) Delete(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM perfumes WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("Delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrPerfumeNotFound
	}
	return nil
}
