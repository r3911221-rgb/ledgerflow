package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/tax/internal/domain"
)

// TaxRepo implements TaxRepository using PostgreSQL
type TaxRepo struct {
	db *pgxpool.Pool
}

func NewTaxRepo(db *pgxpool.Pool) *TaxRepo {
	return &TaxRepo{db: db}
}

func (r *TaxRepo) GetRuleByCountry(ctx context.Context, country string) (domain.TaxRule, error) {
	var rule domain.TaxRule
	err := r.db.QueryRow(ctx, `
		SELECT id, country, tax_name, rate_bps
		FROM tax_rules WHERE country = $1`, country).
		Scan(&rule.ID, &rule.Country, &rule.TaxName, &rule.RateBps)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return rule, domain.ErrRuleNotFound
		}
		return rule, err
	}
	return rule, nil
}

func (r *TaxRepo) ListRules(ctx context.Context) ([]domain.TaxRule, error) {
	rows, err := r.db.Query(ctx, `SELECT id, country, tax_name, rate_bps FROM tax_rules ORDER BY country`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.TaxRule{}
	for rows.Next() {
		var rule domain.TaxRule
		if err := rows.Scan(&rule.ID, &rule.Country, &rule.TaxName, &rule.RateBps); err != nil {
			return nil, err
		}
		out = append(out, rule)
	}
	return out, rows.Err()
}

func (r *TaxRepo) UpsertRule(ctx context.Context, rule domain.TaxRule) (domain.TaxRule, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO tax_rules (country, tax_name, rate_bps)
		VALUES ($1,$2,$3)
		ON CONFLICT (country) DO UPDATE SET tax_name = EXCLUDED.tax_name, rate_bps = EXCLUDED.rate_bps
		RETURNING id`,
		rule.Country, rule.TaxName, rule.RateBps,
	).Scan(&rule.ID)
	return rule, err
}
