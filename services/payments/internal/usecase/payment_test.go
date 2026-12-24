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

func TestCreateIntent_Routing(t *testing.T) {
	uc := NewPaymentUsecase(newFakeRepo(), &fakeBilling{}, &fakeFraud{})
	small, _ := uc.CreateIntent(context.Background(), "inv-1", 1000, "USD", "idem-1")
	if small.Provider != "mock_stripe" {
		t.Fatalf("expected mock_stripe, got %s", small.Provider)
	}
	large, _ := uc.CreateIntent(context.Background(), "inv-2", 10000, "USD", "idem-2")
	if large.Provider != "mock_razorpay" {
		t.Fatalf("expected mock_razorpay, got %s", large.Provider)
	}
}

func TestCreateIntent_DuplicateKey(t *testing.T) {
	uc := NewPaymentUsecase(newFakeRepo(), &fakeBilling{}, &fakeFraud{})
	_, _ = uc.CreateIntent(context.Background(), "inv-1", 1000, "USD", "idem-dup")
	_, err := uc.CreateIntent(context.Background(), "inv-2", 1000, "USD", "idem-dup")
	if !errors.Is(err, domain.ErrDuplicateKey) {
		t.Fatalf("expected ErrDuplicateKey, got %v", err)
	}
}

func TestConfirmIntent_FraudBlocked(t *testing.T) {
	uc := NewPaymentUsecase(newFakeRepo(), &fakeBilling{}, &fakeFraud{decision: "block"})
	intent, _ := uc.CreateIntent(context.Background(), "inv-1", 9999, "USD", "idem-b")
	_, err := uc.ConfirmIntent(context.Background(), intent.ID)
	if err == nil {
		t.Fatal("expected fraud block error")
	}
}

func TestConfirmIntent_SuccessAndRepeat(t *testing.T) {
	uc := NewPaymentUsecase(newFakeRepo(), &fakeBilling{}, &fakeFraud{})
	intent, _ := uc.CreateIntent(context.Background(), "inv-1", 1999, "USD", "idem-c1")
	confirmed, err := uc.ConfirmIntent(context.Background(), intent.ID)
	if err != nil || confirmed.Status != "succeeded" {
		t.Fatalf("expected succeeded, got %v / %s", err, confirmed.Status)
	}
	_, err = uc.ConfirmIntent(context.Background(), intent.ID)
	if !errors.Is(err, domain.ErrAlreadyConfirmed) {
		t.Fatalf("expected ErrAlreadyConfirmed, got %v", err)
	}
}
