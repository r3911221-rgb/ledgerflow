package domain

import "errors"

// Domain errors for payment lifecycle
var (
	ErrInvalidInput     = errors.New("invalid input")
	ErrNotFound         = errors.New("payment not found")
	ErrDuplicateKey     = errors.New("duplicate idempotency key")
	ErrAlreadyConfirmed = errors.New("payment already confirmed")
	ErrBillingRejected  = errors.New("billing rejected payment")
)

// PaymentIntent represents a payment attempt routed to a PSP
type PaymentIntent struct {
	ID             string `json:"id"`
	InvoiceID      string `json:"invoice_id"`
	Amount         int64  `json:"amount"`
	Currency       string `json:"currency"`
	Provider       string `json:"provider"`
	Status         string `json:"status"` // pending | succeeded | failed
	IdempotencyKey string `json:"idempotency_key"`
}
