package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/billing/internal/domain"
)

// BillingRepo implements BillingRepository using PostgreSQL
type BillingRepo struct {
	db *pgxpool.Pool
}

func NewBillingRepo(db *pgxpool.Pool) *BillingRepo {
	return &BillingRepo{db: db}
}

func (r *BillingRepo) CreatePlan(ctx context.Context, p domain.Plan) (domain.Plan, error) {
	err := r.db.QueryRow(ctx,
		`INSERT INTO plans (name, amount, currency, interval) VALUES ($1,$2,$3,$4) RETURNING id`,
		p.Name, p.Amount, p.Currency, p.Interval,
	).Scan(&p.ID)
	return p, err
}

func (r *BillingRepo) ListPlans(ctx context.Context) ([]domain.Plan, error) {
	rows, err := r.db.Query(ctx, `SELECT id, name, amount, currency, interval FROM plans ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Plan{}
	for rows.Next() {
		var p domain.Plan
		if err := rows.Scan(&p.ID, &p.Name, &p.Amount, &p.Currency, &p.Interval); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *BillingRepo) CreateSubscription(ctx context.Context, s domain.Subscription) (domain.Subscription, error) {
	// Verify plan exists
	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM plans WHERE id=$1)`, s.PlanID).Scan(&exists); err != nil {
		return domain.Subscription{}, err
	}
	if !exists {
		return domain.Subscription{}, domain.ErrPlanNotFound
	}

	err := r.db.QueryRow(ctx,
		`INSERT INTO subscriptions (account_id, plan_id, status) VALUES ($1,$2,$3) RETURNING id`,
		s.AccountID, s.PlanID, s.Status,
	).Scan(&s.ID)
	return s, err
}

func (r *BillingRepo) ListSubscriptions(ctx context.Context) ([]domain.Subscription, error) {
	rows, err := r.db.Query(ctx, `SELECT id, account_id, plan_id, status FROM subscriptions ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Subscription{}
	for rows.Next() {
		var s domain.Subscription
		if err := rows.Scan(&s.ID, &s.AccountID, &s.PlanID, &s.Status); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *BillingRepo) ListInvoices(ctx context.Context) ([]domain.Invoice, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, subscription_id, amount, currency, status FROM invoices ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Invoice{}
	for rows.Next() {
		var i domain.Invoice
		if err := rows.Scan(&i.ID, &i.SubscriptionID, &i.Amount, &i.Currency, &i.Status); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

func (r *BillingRepo) GetSubscriptionWithPlan(ctx context.Context, subID string) (domain.Subscription, domain.Plan, error) {
	var s domain.Subscription
	var p domain.Plan
	err := r.db.QueryRow(ctx, `
		SELECT s.id, s.account_id, s.plan_id, s.status, p.id, p.name, p.amount, p.currency, p.interval
		FROM subscriptions s
		JOIN plans p ON p.id = s.plan_id
		WHERE s.id = $1`, subID).
		Scan(&s.ID, &s.AccountID, &s.PlanID, &s.Status, &p.ID, &p.Name, &p.Amount, &p.Currency, &p.Interval)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return s, p, domain.ErrSubNotFound
		}
		return s, p, err
	}
	return s, p, nil
}

func (r *BillingRepo) InsertInvoice(ctx context.Context, inv domain.Invoice) (domain.Invoice, error) {
	err := r.db.QueryRow(ctx,
		`INSERT INTO invoices (subscription_id, amount, currency, status) VALUES ($1,$2,$3,$4) RETURNING id`,
		inv.SubscriptionID, inv.Amount, inv.Currency, inv.Status,
	).Scan(&inv.ID)
	return inv, err
}

func (r *BillingRepo) UpdateInvoiceStatus(ctx context.Context, invoiceID, status string) error {
	_, err := r.db.Exec(ctx, `UPDATE invoices SET status=$1 WHERE id=$2`, status, invoiceID)
	return err
}

func (r *BillingRepo) HasActiveInvoiceForSubscription(ctx context.Context, subID string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM invoices
			WHERE subscription_id = $1 AND status IN ('pending','issued')
		)`, subID).Scan(&exists)
	return exists, err
}

func (r *BillingRepo) GetInvoiceWithAccount(ctx context.Context, invoiceID string) (domain.Invoice, string, error) {
	var inv domain.Invoice
	var accountID string
	err := r.db.QueryRow(ctx, `
		SELECT i.id, i.subscription_id, i.amount, i.currency, i.status, s.account_id
		FROM invoices i
		JOIN subscriptions s ON s.id = i.subscription_id
		WHERE i.id = $1`, invoiceID).
		Scan(&inv.ID, &inv.SubscriptionID, &inv.Amount, &inv.Currency, &inv.Status, &accountID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return inv, "", domain.ErrInvoiceNotFound
		}
		return inv, "", err
	}
	return inv, accountID, nil
}
