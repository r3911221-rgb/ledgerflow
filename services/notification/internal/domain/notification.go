package domain

import "errors"

// Domain errors for notification delivery
var (
	ErrInvalidInput = errors.New("invalid input")
	ErrNotFound     = errors.New("notification not found")
)

// Notification represents a single outbound message
type Notification struct {
	ID        string `json:"id"`
	Channel   string `json:"channel"`
	Recipient string `json:"recipient"`
	Subject   string `json:"subject,omitempty"`
	Body      string `json:"body"`
	Status    string `json:"status"` // sent | failed
	Attempts  int    `json:"attempts"`
	LastError string `json:"last_error,omitempty"`
}
