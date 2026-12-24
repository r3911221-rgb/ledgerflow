package domain

import "errors"

// Domain errors
var (
	ErrNotFound        = errors.New("not found")
	ErrInvalidInput    = errors.New("invalid input")
	ErrPlanNotFound    = errors.New("plan not found")
	ErrSubNotFound     = errors.New("subscription not found")
)

// Plan defines a billing plan
type Plan struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
	Interval string `json:"interval"`
}

// Subscription links an account to a plan
type Subscription struct {
	ID        string `json:"id"`
	AccountID string `json:"account_id"`
	PlanID    string `json:"plan_id"`
	Status    string `json:"status"`
}

// Invoice represents a billed amount for a subscription
type Invoice struct {
	ID             string `json:"id"`
	SubscriptionID string `json:"subscription_id"`
	Amount         int64  `json:"amount"`
	Currency       string `json:"currency"`
	Status         string `json:"status"`
}

// PostingEntry is a single ledger entry input sent to Ledger service
type PostingEntry struct {
	AccountID string `json:"account_id"`
	Direction string `json:"direction"`
	Amount    int64  `json:"amount"`
}

// Additional domain errors for invoice lifecycle
var (
	ErrInvoiceNotFound     = errors.New("invoice not found")
	ErrInvoiceAlreadyPaid  = errors.New("invoice already paid")
	ErrDuplicateInvoice    = errors.New("active invoice already exists for subscription")
)
