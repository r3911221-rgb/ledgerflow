package billing

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client calls Billing service over HTTP
type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 5 * time.Second},
	}
}

// PayInvoice triggers invoice settlement in Billing service
func (c *Client) PayInvoice(ctx context.Context, invoiceID string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/invoices/"+invoiceID+"/pay", nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("billing error %d: %s", resp.StatusCode, string(b))
	}
	return nil
}
