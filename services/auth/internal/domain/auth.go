package domain

import "errors"

// Domain errors for auth lifecycle
var (
	ErrInvalidInput = errors.New("invalid input")
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("invalid or inactive api key")
)

// Tenant represents an organization/account owner
type Tenant struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// APIKey metadata; raw key is returned only on creation
type APIKey struct {
	ID        string `json:"id"`
	TenantID  string `json:"tenant_id"`
	Prefix    string `json:"prefix"`
	RawKey    string `json:"raw_key,omitempty"`
	Active    bool   `json:"active"`
}
