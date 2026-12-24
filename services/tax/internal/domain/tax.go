package domain

import "errors"

// Domain errors for tax calculations
var (
	ErrInvalidInput = errors.New("invalid input")
	ErrRuleNotFound = errors.New("tax rule not found for country")
)

// TaxRule defines a country tax rate in basis points (100 bps = 1%)
type TaxRule struct {
	ID       string `json:"id"`
	Country  string `json:"country"`
	TaxName  string `json:"tax_name"`
	RateBps  int    `json:"rate_bps"`
}

// TaxCalculation is the result of computing tax for an amount
type TaxCalculation struct {
	Country     string `json:"country"`
	TaxName     string `json:"tax_name"`
	RateBps     int    `json:"rate_bps"`
	Amount      int64  `json:"amount"`
	TaxAmount   int64  `json:"tax_amount"`
	TotalAmount int64  `json:"total_amount"`
}
