package domain

import "errors"

// Domain errors for metering
var (
	ErrInvalidInput = errors.New("invalid input")
)

// UsageEvent represents a single metered usage record
type UsageEvent struct {
	EventID    string `json:"event_id"`
	AccountID  string `json:"account_id"`
	Metric     string `json:"metric"`
	Quantity   int64  `json:"quantity"`
	OccurredAt string `json:"occurred_at,omitempty"`
}

// UsageSummary is aggregated usage for an account and metric
type UsageSummary struct {
	AccountID    string `json:"account_id"`
	Metric       string `json:"metric"`
	TotalQuantity int64 `json:"total_quantity"`
	EventCount   int    `json:"event_count"`
}
