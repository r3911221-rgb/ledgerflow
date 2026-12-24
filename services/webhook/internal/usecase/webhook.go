package usecase

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/ledgerflow/webhook/internal/domain"
)

// WebhookRepository storage contract
type WebhookRepository interface {
	CreateEndpoint(ctx context.Context, e domain.Endpoint) (domain.Endpoint, error)
	ListEndpoints(ctx context.Context) ([]domain.Endpoint, error)
	ListActiveEndpoints(ctx context.Context) ([]domain.Endpoint, error)
	CreateDelivery(ctx context.Context, d domain.Delivery) (domain.Delivery, error)
	UpdateDelivery(ctx context.Context, d domain.Delivery) error
	ListDeliveries(ctx context.Context) ([]domain.Delivery, error)
}

// WebhookUsecase contains webhook delivery logic
type WebhookUsecase struct {
	repo   WebhookRepository
	client *http.Client
}

func NewWebhookUsecase(repo WebhookRepository) *WebhookUsecase {
	return &WebhookUsecase{
		repo:   repo,
		client: &http.Client{Timeout: 5 * time.Second},
	}
}

func (u *WebhookUsecase) CreateEndpoint(ctx context.Context, url, secret string) (domain.Endpoint, error) {
	if url == "" || secret == "" {
		return domain.Endpoint{}, domain.ErrInvalidInput
	}
	return u.repo.CreateEndpoint(ctx, domain.Endpoint{URL: url, Secret: secret, Active: true})
}

func (u *WebhookUsecase) ListEndpoints(ctx context.Context) ([]domain.Endpoint, error) {
	return u.repo.ListEndpoints(ctx)
}

func (u *WebhookUsecase) ListDeliveries(ctx context.Context) ([]domain.Delivery, error) {
	return u.repo.ListDeliveries(ctx)
}

// TriggerEvent delivers an event to all active endpoints with HMAC signature and retries
func (u *WebhookUsecase) TriggerEvent(ctx context.Context, eventType string, payload json.RawMessage) ([]domain.Delivery, error) {
	if eventType == "" || len(payload) == 0 {
		return nil, domain.ErrInvalidInput
	}

	endpoints, err := u.repo.ListActiveEndpoints(ctx)
	if err != nil {
		return nil, err
	}
	if len(endpoints) == 0 {
		return []domain.Delivery{}, nil
	}

	out := make([]domain.Delivery, 0, len(endpoints))
	for _, ep := range endpoints {
		d, err := u.repo.CreateDelivery(ctx, domain.Delivery{
			EndpointID: ep.ID,
			EventType:  eventType,
			Payload:    payload,
			Status:     "pending",
		})
		if err != nil {
			return nil, err
		}

		// Attempt up to 3 deliveries with short backoff
		var lastErr string
		var lastCode int
		delivered := false
		for attempt := 1; attempt <= 3; attempt++ {
			code, err := u.send(ctx, ep, eventType, payload, d.ID)
			d.Attempts = attempt
			lastCode = code
			if err == nil && code >= 200 && code < 300 {
				delivered = true
				d.Status = "delivered"
				d.ResponseCode = code
				d.LastError = ""
				break
			}
			if err != nil {
				lastErr = err.Error()
			} else {
				lastErr = fmt.Sprintf("http status %d", code)
			}
			d.LastError = lastErr
			time.Sleep(200 * time.Millisecond)
		}
		if !delivered {
			d.Status = "failed"
			d.ResponseCode = lastCode
			d.LastError = lastErr
		}

		if err := u.repo.UpdateDelivery(ctx, d); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func (u *WebhookUsecase) send(ctx context.Context, ep domain.Endpoint, eventType string, payload json.RawMessage, deliveryID string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ep.URL, bytes.NewReader(payload))
	if err != nil {
		return 0, err
	}

	sig := signPayload(ep.Secret, payload)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-LedgerFlow-Event", eventType)
	req.Header.Set("X-LedgerFlow-Delivery", deliveryID)
	req.Header.Set("X-LedgerFlow-Signature", "sha256="+sig)

	resp, err := u.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
}

func signPayload(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// Ensure errors import used
var _ = errors.New
