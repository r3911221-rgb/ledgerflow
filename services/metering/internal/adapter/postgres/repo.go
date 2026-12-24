package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/metering/internal/domain"
)

// MeteringRepo implements MeteringRepository using PostgreSQL
type MeteringRepo struct {
	db *pgxpool.Pool
}

func NewMeteringRepo(db *pgxpool.Pool) *MeteringRepo {
	return &MeteringRepo{db: db}
}

func (r *MeteringRepo) IngestEvents(ctx context.Context, events []domain.UsageEvent) (int, int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback(ctx)

	accepted := 0
	skipped := 0

	for _, e := range events {
		tag, err := tx.Exec(ctx, `
			INSERT INTO usage_events (event_id, account_id, metric, quantity)
			VALUES ($1,$2,$3,$4)
			ON CONFLICT (event_id) DO NOTHING`,
			e.EventID, e.AccountID, e.Metric, e.Quantity,
		)
		if err != nil {
			return 0, 0, err
		}
		if tag.RowsAffected() > 0 {
			accepted++
		} else {
			skipped++
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, 0, err
	}
	return accepted, skipped, nil
}

func (r *MeteringRepo) ListEvents(ctx context.Context, limit, offset int) ([]domain.UsageEvent, error) {
	rows, err := r.db.Query(ctx, `
		SELECT event_id, account_id, metric, quantity, occurred_at::text
		FROM usage_events
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.UsageEvent{}
	for rows.Next() {
		var e domain.UsageEvent
		if err := rows.Scan(&e.EventID, &e.AccountID, &e.Metric, &e.Quantity, &e.OccurredAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *MeteringRepo) GetSummary(ctx context.Context, accountID, metric string) (domain.UsageSummary, error) {
	s := domain.UsageSummary{AccountID: accountID, Metric: metric}
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(quantity),0), COUNT(*)
		FROM usage_events
		WHERE account_id=$1 AND metric=$2`, accountID, metric).
		Scan(&s.TotalQuantity, &s.EventCount)
	return s, err
}
