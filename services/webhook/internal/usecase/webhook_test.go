package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/ledgerflow/webhook/internal/domain"
)

type fakeWHRepo struct{ eps []domain.Endpoint }

func (f *fakeWHRepo) CreateEndpoint(ctx context.Context, e domain.Endpoint) (domain.Endpoint, error) {
	e.ID = "ep-1"; f.eps = append(f.eps, e); return e, nil
}
func (f *fakeWHRepo) ListEndpoints(ctx context.Context) ([]domain.Endpoint, error) { return f.eps, nil }
func (f *fakeWHRepo) ListActiveEndpoints(ctx context.Context) ([]domain.Endpoint, error) { return f.eps, nil }
func (f *fakeWHRepo) CreateDelivery(ctx context.Context, d domain.Delivery) (domain.Delivery, error) {
	d.ID = "del-1"; return d, nil
}
func (f *fakeWHRepo) UpdateDelivery(ctx context.Context, d domain.Delivery) error { return nil }
func (f *fakeWHRepo) ListDeliveries(ctx context.Context) ([]domain.Delivery, error) { return nil, nil }

func TestWebhook_Validation(t *testing.T) {
	uc := NewWebhookUsecase(&fakeWHRepo{})
	_, err := uc.CreateEndpoint(context.Background(), "", "")
	if !errors.Is(err, domain.ErrInvalidInput) { t.Fatalf("expected ErrInvalidInput, got %v", err) }
	_, err = uc.TriggerEvent(context.Background(), "evt", json.RawMessage(`{"a":1}`))
	if err != nil { t.Fatal(err) }
}
