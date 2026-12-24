package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/reconciliation/internal/domain"
)

// ReconRepo implements ReconciliationRepository using PostgreSQL
type ReconRepo struct {
	db *pgxpool.Pool
}

func NewReconRepo(db *pgxpool.Pool) *ReconRepo {
	return &ReconRepo{db: db}
}

func (r *ReconRepo) FindSucceededPaymentByInvoice(ctx context.Context, invoiceID string) (string, int64, string, error) {
	var paymentID string
	var amount int64
	var currency string
	err := r.db.QueryRow(ctx, `
		SELECT id, amount, currency
		FROM payment_intents
		WHERE invoice_id = $1 AND status = 'succeeded'
		LIMIT 1`, invoiceID).Scan(&paymentID, &amount, &currency)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", 0, "", nil
		}
		return "", 0, "", err
	}
	return paymentID, amount, currency, nil
}

func (r *ReconRepo) UpsertRecord(ctx context.Context, rec domain.ReconResult) (domain.ReconResult, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO recon_records (external_id, invoice_id, amount, currency, provider, status, reason, matched_payment_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		ON CONFLICT (external_id) DO UPDATE SET
			invoice_id = EXCLUDED.invoice_id,
			amount = EXCLUDED.amount,
			currency = EXCLUDED.currency,
			provider = EXCLUDED.provider,
			status = EXCLUDED.status,
			reason = EXCLUDED.reason,
			matched_payment_id = EXCLUDED.matched_payment_id
		RETURNING id`,
		rec.ExternalID, rec.InvoiceID, rec.Amount, rec.Currency, rec.Provider,
		rec.Status, rec.Reason, rec.MatchedPaymentID,
	).Scan(&rec.ID)
	return rec, err
}

func (r *ReconRepo) ListRecords(ctx context.Context) ([]domain.ReconResult, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, external_id, invoice_id, amount, currency, provider, status,
		       COALESCE(reason,''), COALESCE(matched_payment_id,'')
		FROM recon_records ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.ReconResult{}
	for rows.Next() {
		var x domain.ReconResult
		if err := rows.Scan(&x.ID, &x.ExternalID, &x.InvoiceID, &x.Amount, &x.Currency, &x.Provider, &x.Status, &x.Reason, &x.MatchedPaymentID); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *ReconRepo) ListExceptions(ctx context.Context) ([]domain.ReconResult, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, external_id, invoice_id, amount, currency, provider, status,
		       COALESCE(reason,''), COALESCE(matched_payment_id,'')
		FROM recon_records
		WHERE status = 'unmatched'
		ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.ReconResult{}
	for rows.Next() {
		var x domain.ReconResult
		if err := rows.Scan(&x.ID, &x.ExternalID, &x.InvoiceID, &x.Amount, &x.Currency, &x.Provider, &x.Status, &x.Reason, &x.MatchedPaymentID); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
