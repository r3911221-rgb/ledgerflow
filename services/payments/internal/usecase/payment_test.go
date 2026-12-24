package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ledgerflow/payments/internal/domain"
)

type fakeRepo struct{ intents map[string]domain.PaymentIntent }

func newFakeRepo() *fakeRepo { return &fakeRepo{intents: map[string]domain.PaymentIntent{}} }

func (f *fakeRepo) CreateIntent(ctx context.Context, p domain.PaymentIntent) (domain.PaymentIntent, error) {
	for _, x := range f.intents {
		if x.IdempotencyKey == p.IdempotencyKey {
			return domain.PaymentIntent{}, domain.ErrDuplicateKey
		}
	}
	p.ID = "pay-1"
	f.intents[p.ID] = p
	return p, nil
}
func (f *fakeRepo) GetIntent(ctx context.Context, id string) (domain.PaymentIntent, error) {
	p, ok := f.intents[id]
	if !ok {
		return p, domain.ErrNotFound
	}
	return p, nil
}
func (f *fakeRepo) ListIntents(ctx context.Context) ([]domain.PaymentIntent, error) { return nil, nil }
func (f *fakeRepo) UpdateStatus(ctx context.Context, id, status string) error {
	p := f.intents[id]
	p.Status = status
	f.intents[id] = p
	return nil
}

type fakeBilling struct{ err error }

func (f *fakeBilling) PayInvoice(ctx context.Context, invoiceID string) error { return f.err }

type fakeFraud struct{ decision string }

func (f *fakeFraud) ScoreRisk(ctx context.Context, accountID string, amount int64) (int, string, error) {
	if f.decision == "" {
		return 10, "allow", nil
	}
	return 90, f.decision, nil
}

type fakeEvents struct{ called int }

func (f *fakeEvents) OnPaymentSucceeded(ctx context.Context, invoiceID string, amount int64, currency string) {
	f.called++
}

func TestConfirmIntent_SuccessTriggersEvents(t *testing.T) {
	ev := &fakeEvents{}
	uc := NewPaymentUsecase(newFakeRepo(), &fakeBilling{}, &fakeFraud{}, ev)
	intent, _ := uc.CreateIntent(context.Background(), "inv-1", 1999, "USD", "idem-c1")
	confirmed, err := uc.ConfirmIntent(context.Background(), intent.ID)
	if err != nil || confirmed.Status != "succeeded" {
		t.Fatalf("expected succeeded, got %v / %s", err, confirmed.Status)
	}
	if ev.called != 1 {
		t.Fatalf("expected 1 event trigger, got %d", ev.called)
	}
	_, err = uc.ConfirmIntent(context.Background(), intent.ID)
	if !errors.Is(err, domain.ErrAlreadyConfirmed) {
		t.Fatalf("expected ErrAlreadyConfirmed, got %v", err)
	}
}
