package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/dunning/internal/domain"
)

// DunningRepo implements DunningRepository using PostgreSQL
type DunningRepo struct {
	db *pgxpool.Pool
}

func NewDunningRepo(db *pgxpool.Pool) *DunningRepo {
	return &DunningRepo{db: db}
}

func (r *DunningRepo) CreateCase(ctx context.Context, c domain.DunningCase) (domain.DunningCase, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO dunning_cases (invoice_id, attempts, max_attempts, status, last_error)
		VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		c.InvoiceID, c.Attempts, c.MaxAttempts, c.Status, c.LastError,
	).Scan(&c.ID)
	return c, err
}

func (r *DunningRepo) GetCase(ctx context.Context, id string) (domain.DunningCase, error) {
	var c domain.DunningCase
	err := r.db.QueryRow(ctx, `
		SELECT id, invoice_id, attempts, max_attempts, status, COALESCE(last_error,'')
		FROM dunning_cases WHERE id = $1`, id).
		Scan(&c.ID, &c.InvoiceID, &c.Attempts, &c.MaxAttempts, &c.Status, &c.LastError)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c, domain.ErrNotFound
		}
		return c, err
	}
	return c, nil
}

func (r *DunningRepo) ListCases(ctx context.Context) ([]domain.DunningCase, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, invoice_id, attempts, max_attempts, status, COALESCE(last_error,'')
		FROM dunning_cases ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.DunningCase{}
	for rows.Next() {
		var c domain.DunningCase
		if err := rows.Scan(&c.ID, &c.InvoiceID, &c.Attempts, &c.MaxAttempts, &c.Status, &c.LastError); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *DunningRepo) UpdateCase(ctx context.Context, c domain.DunningCase) error {
	_, err := r.db.Exec(ctx, `
		UPDATE dunning_cases
		SET attempts=$1, status=$2, last_error=$3, updated_at=now()
		WHERE id=$4`,
		c.Attempts, c.Status, c.LastError, c.ID,
	)
	return err
}
