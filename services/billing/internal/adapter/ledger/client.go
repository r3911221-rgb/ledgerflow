package ledger

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/ledgerflow/billing/internal/domain"
)

// Client calls the Ledger service over HTTP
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

// PostTransaction posts a double-entry transaction to Ledger
func (c *Client) PostTransaction(ctx context.Context, reference, description string, entries []domain.PostingEntry) error {
	payload := map[string]any{
		"reference":   reference,
		"description": description,
		"entries":     entries,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/transactions", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("ledger error %d: %s", resp.StatusCode, string(b))
	}
	return nil
}
