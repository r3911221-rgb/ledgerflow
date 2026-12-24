package domain

import "errors"

// Domain errors for dunning lifecycle
var (
	ErrInvalidInput = errors.New("invalid input")
	ErrNotFound     = errors.New("dunning case not found")
	ErrNotActive    = errors.New("dunning case is not active")
)

// DunningCase tracks retry attempts for an unpaid invoice
type DunningCase struct {
	ID          string `json:"id"`
	InvoiceID   string `json:"invoice_id"`
	Attempts    int    `json:"attempts"`
	MaxAttempts int    `json:"max_attempts"`
	Status      string `json:"status"`
	LastError   string `json:"last_error,omitempty"`
}
