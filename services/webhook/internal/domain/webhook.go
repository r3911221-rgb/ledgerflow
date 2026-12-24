package domain

import (
	"encoding/json"
	"errors"
)

// Domain errors
var (
	ErrInvalidInput = errors.New("invalid input")
	ErrNotFound     = errors.New("not found")
)

// Endpoint is a merchant webhook receiver
type Endpoint struct {
	ID     string `json:"id"`
	URL    string `json:"url"`
	Secret string `json:"secret,omitempty"`
	Active bool   `json:"active"`
}

// Delivery records a single delivery attempt batch
type Delivery struct {
	ID           string          `json:"id"`
	EndpointID   string          `json:"endpoint_id"`
	EventType    string          `json:"event_type"`
	Payload      json.RawMessage `json:"payload"`
	Status       string          `json:"status"`
	Attempts     int             `json:"attempts"`
	ResponseCode int             `json:"response_code,omitempty"`
	LastError    string          `json:"last_error,omitempty"`
}
