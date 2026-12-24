package domain

import "errors"

// Domain errors
var (
	ErrInvalidInput = errors.New("invalid input")
	ErrNotFound     = errors.New("not found")
)

// ExternalRecord represents a settlement line from a PSP or bank statement
type ExternalRecord struct {
	ExternalID string `json:"external_id"`
	InvoiceID  string `json:"invoice_id"`
	Amount     int64  `json:"amount"`
	Currency   string `json:"currency"`
	Provider   string `json:"provider"`
}

// ReconResult represents the stored reconciliation outcome
type ReconResult struct {
	ID               string `json:"id"`
	ExternalID       string `json:"external_id"`
	InvoiceID        string `json:"invoice_id"`
	Amount           int64  `json:"amount"`
	Currency         string `json:"currency"`
	Provider         string `json:"provider"`
	Status           string `json:"status"` // matched | unmatched
	Reason           string `json:"reason,omitempty"`
	MatchedPaymentID string `json:"matched_payment_id,omitempty"`
}
