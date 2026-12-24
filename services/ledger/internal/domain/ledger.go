package domain

import "errors"

// Domain-level business errors
var (
	ErrUnbalanced       = errors.New("unbalanced transaction: debit != credit")
	ErrInvalidAmount    = errors.New("amount must be > 0")
	ErrInvalidDirection = errors.New("direction must be debit or credit")
	ErrDuplicateRef     = errors.New("duplicate reference")
	ErrNotFound         = errors.New("not found")
	ErrAlreadyReversed  = errors.New("transaction already reversed")
)

// Account represents a ledger account with its current balance
type Account struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Currency string `json:"currency"`
	Balance  int64  `json:"balance"`
}

// Entry represents a single debit or credit line inside a transaction
type Entry struct {
	AccountID string `json:"account_id"`
	Direction string `json:"direction"`
	Amount    int64  `json:"amount"`
}

// Transaction is a balanced set of ledger entries
type Transaction struct {
	ID          string  `json:"id"`
	Reference   string  `json:"reference"`
	Description string  `json:"description"`
	Entries     []Entry `json:"entries"`
}

// LedgerEntry is a flattened entry returned for account statements
type LedgerEntry struct {
	EntryID       string `json:"entry_id"`
	TransactionID string `json:"transaction_id"`
	Reference     string `json:"reference"`
	AccountID     string `json:"account_id"`
	Direction     string `json:"direction"`
	Amount        int64  `json:"amount"`
	CreatedAt     string `json:"created_at"`
}

// Validate checks double-entry invariant: total debit must equal total credit
func (t Transaction) Validate() error {
	if len(t.Entries) < 2 {
		return ErrUnbalanced
	}
	var debit, credit int64
	for _, e := range t.Entries {
		if e.Amount <= 0 {
			return ErrInvalidAmount
		}
		switch e.Direction {
		case "debit":
			debit += e.Amount
		case "credit":
			credit += e.Amount
		default:
			return ErrInvalidDirection
		}
	}
	if debit != credit {
		return ErrUnbalanced
	}
	return nil
}
