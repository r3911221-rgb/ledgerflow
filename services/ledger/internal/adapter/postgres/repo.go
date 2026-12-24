package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/ledger/internal/domain"
)

// LedgerRepo implements LedgerRepository using PostgreSQL
type LedgerRepo struct {
	db *pgxpool.Pool
}

func NewLedgerRepo(db *pgxpool.Pool) *LedgerRepo {
	return &LedgerRepo{db: db}
}

func (r *LedgerRepo) CreateAccount(ctx context.Context, a domain.Account) (domain.Account, error) {
	err := r.db.QueryRow(ctx,
		`INSERT INTO accounts (name, type, currency) VALUES ($1,$2,$3) RETURNING id`,
		a.Name, a.Type, a.Currency,
	).Scan(&a.ID)
	if err != nil {
		return domain.Account{}, err
	}
	return a, nil
}

func (r *LedgerRepo) ListAccounts(ctx context.Context) ([]domain.Account, error) {
	rows, err := r.db.Query(ctx,
		`SELECT account_id, name, type, currency, balance FROM account_balances ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.Account{}
	for rows.Next() {
		var a domain.Account
		if err := rows.Scan(&a.ID, &a.Name, &a.Type, &a.Currency, &a.Balance); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *LedgerRepo) GetAccountBalance(ctx context.Context, accountID string) (domain.Account, error) {
	var a domain.Account
	err := r.db.QueryRow(ctx,
		`SELECT account_id, name, type, currency, balance FROM account_balances WHERE account_id = $1`,
		accountID,
	).Scan(&a.ID, &a.Name, &a.Type, &a.Currency, &a.Balance)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Account{}, domain.ErrNotFound
		}
		return domain.Account{}, err
	}
	return a, nil
}

func (r *LedgerRepo) PostTransaction(ctx context.Context, t domain.Transaction) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	var txnID string
	err = tx.QueryRow(ctx,
		`INSERT INTO transactions (reference, description) VALUES ($1,$2) RETURNING id`,
		t.Reference, t.Description,
	).Scan(&txnID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return "", domain.ErrDuplicateRef
		}
		return "", err
	}

	for _, e := range t.Entries {
		_, err = tx.Exec(ctx,
			`INSERT INTO ledger_entries (transaction_id, account_id, direction, amount) VALUES ($1,$2,$3,$4)`,
			txnID, e.AccountID, e.Direction, e.Amount,
		)
		if err != nil {
			return "", err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return txnID, nil
}

func (r *LedgerRepo) ReverseTransaction(ctx context.Context, origID string) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	var origRef string
	err = tx.QueryRow(ctx, `SELECT reference FROM transactions WHERE id = $1`, origID).Scan(&origRef)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", domain.ErrNotFound
		}
		return "", err
	}

	revRef := "rev_" + origID
	var existingID string
	err = tx.QueryRow(ctx, `SELECT id FROM transactions WHERE reference = $1`, revRef).Scan(&existingID)
	if err == nil {
		return "", domain.ErrAlreadyReversed
	}

	var revTxnID string
	err = tx.QueryRow(ctx,
		`INSERT INTO transactions (reference, description) VALUES ($1,$2) RETURNING id`,
		revRef, "Reversal of "+origID,
	).Scan(&revTxnID)
	if err != nil {
		return "", err
	}

	rows, err := tx.Query(ctx,
		`SELECT account_id, direction, amount FROM ledger_entries WHERE transaction_id = $1`, origID)
	if err != nil {
		return "", err
	}

	var entries []domain.Entry
	for rows.Next() {
		var e domain.Entry
		if err := rows.Scan(&e.AccountID, &e.Direction, &e.Amount); err != nil {
			rows.Close()
			return "", err
		}
		entries = append(entries, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", err
	}

	for _, e := range entries {
		opp := "credit"
		if e.Direction == "credit" {
			opp = "debit"
		}
		_, err = tx.Exec(ctx,
			`INSERT INTO ledger_entries (transaction_id, account_id, direction, amount) VALUES ($1,$2,$3,$4)`,
			revTxnID, e.AccountID, opp, e.Amount,
		)
		if err != nil {
			return "", err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return revTxnID, nil
}

func (r *LedgerRepo) ListTransactions(ctx context.Context, limit, offset int) ([]domain.Transaction, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, reference, COALESCE(description,'') FROM transactions ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.Transaction{}
	for rows.Next() {
		var t domain.Transaction
		if err := rows.Scan(&t.ID, &t.Reference, &t.Description); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *LedgerRepo) ListAccountEntries(ctx context.Context, accountID string, limit, offset int) ([]domain.LedgerEntry, error) {
	rows, err := r.db.Query(ctx, `
		SELECT e.id, e.transaction_id, t.reference, e.account_id, e.direction, e.amount, e.created_at::text
		FROM ledger_entries e
		JOIN transactions t ON t.id = e.transaction_id
		WHERE e.account_id = $1
		ORDER BY e.created_at DESC LIMIT $2 OFFSET $3`, accountID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.LedgerEntry{}
	for rows.Next() {
		var le domain.LedgerEntry
		if err := rows.Scan(&le.EntryID, &le.TransactionID, &le.Reference, &le.AccountID, &le.Direction, &le.Amount, &le.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, le)
	}
	return out, rows.Err()
}
