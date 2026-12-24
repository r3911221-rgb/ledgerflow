package events

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Client emits invoice events to webhook and notification services
type Client struct {
	webhookURL string
	notifURL   string
	http       *http.Client
}

func NewClient(webhookURL, notifURL string) *Client {
	return &Client{
		webhookURL: webhookURL,
		notifURL:   notifURL,
		http:       &http.Client{Timeout: 3 * time.Second},
	}
}

func (c *Client) OnInvoiceIssued(ctx context.Context, invoiceID string, amount int64, currency string) {
	whPayload := map[string]any{
		"event_type": "invoice.issued",
		"payload": map[string]any{
			"invoice_id": invoiceID,
			"amount":     amount,
			"currency":   currency,
		},
	}
	if b, err := json.Marshal(whPayload); err == nil {
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.webhookURL+"/events", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		if resp, err := c.http.Do(req); err == nil {
			resp.Body.Close()
		}
	}

	notifPayload := map[string]any{
		"channel":   "email",
		"recipient": "billing@example.com",
		"subject":   "Invoice Issued - " + invoiceID,
		"body":      fmt.Sprintf("Invoice %s for %d %s has been issued.", invoiceID, amount, currency),
	}
	if b, err := json.Marshal(notifPayload); err == nil {
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.notifURL+"/notifications", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		if resp, err := c.http.Do(req); err == nil {
			resp.Body.Close()
		}
	}
}
