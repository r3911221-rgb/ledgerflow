package fraud

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{baseURL: baseURL, http: &http.Client{Timeout: 5 * time.Second}}
}

type RiskResult struct {
	Score    int      `json:"score"`
	Decision string   `json:"decision"`
	Reasons  []string `json:"reasons"`
}

func (c *Client) ScoreRisk(ctx context.Context, accountID string, amount int64) (RiskResult, error) {
	payload := map[string]any{"account_id": accountID, "amount": amount}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/risk/score", bytes.NewReader(b))
	if err != nil {
		return RiskResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return RiskResult{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(resp.Body)
		return RiskResult{}, fmt.Errorf("fraud error %d: %s", resp.StatusCode, string(raw))
	}
	var out RiskResult
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return RiskResult{}, err
	}
	return out, nil
}
