package notifier

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{baseURL: baseURL, http: &http.Client{Timeout: 3 * time.Second}}
}

func (c *Client) SendPaymentReceipt(ctx context.Context, invoiceID string, amount int64, currency string) error {
	payload := map[string]any{
		"channel":   "email",
		"recipient": "customer@example.com",
		"subject":   "Payment Receipt - " + invoiceID,
		"body":      fmt.Sprintf("Payment of %d %s received for invoice %s", amount, currency, invoiceID),
	}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/notifications", bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}
