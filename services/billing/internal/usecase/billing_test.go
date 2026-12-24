package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ledgerflow/billing/internal/domain"
)

// fakeBillingRepo is an in-memory mock repository
type fakeBillingRepo struct {
	plans       []domain.Plan
	subs        []domain.Subscription
	invoices    []domain.Invoice
	activeInv   bool
}

func (f *fakeBillingRepo) CreatePlan(ctx context.Context, p domain.Plan) (domain.Plan, error) {
	p.ID = "plan-1"
	f.plans = append(f.plans, p)
	return p, nil
}
func (f *fakeBillingRepo) ListPlans(ctx context.Context) ([]domain.Plan, error) { return f.plans, nil }
func (f *fakeBillingRepo) CreateSubscription(ctx context.Context, s domain.Subscription) (domain.Subscription, error) {
	s.ID = "sub-1"
	f.subs = append(f.subs, s)
	return s, nil
}
func (f *fakeBillingRepo) ListSubscriptions(ctx context.Context) ([]domain.Subscription, error) { return f.subs, nil }
func (f *fakeBillingRepo) GetSubscriptionWithPlan(ctx context.Context, subID string) (domain.Subscription, domain.Plan, error) {
	return domain.Subscription{ID: subID, AccountID: "acc-1"}, domain.Plan{ID: "plan-1", Amount: 1999, Currency: "USD"}, nil
}
func (f *fakeBillingRepo) InsertInvoice(ctx context.Context, inv domain.Invoice) (domain.Invoice, error) {
	inv.ID = "inv-1"
	f.invoices = append(f.invoices, inv)
	return inv, nil
}
func (f *fakeBillingRepo) UpdateInvoiceStatus(ctx context.Context, invoiceID, status string) error { return nil }
func (f *fakeBillingRepo) ListInvoices(ctx context.Context) ([]domain.Invoice, error) { return f.invoices, nil }
func (f *fakeBillingRepo) HasActiveInvoiceForSubscription(ctx context.Context, subID string) (bool, error) {
	return f.activeInv, nil
}
func (f *fakeBillingRepo) GetInvoiceWithAccount(ctx context.Context, invoiceID string) (domain.Invoice, string, error) {
	return domain.Invoice{ID: invoiceID, Amount: 1999, Currency: "USD", Status: "issued"}, "acc-1", nil
}

type fakeLedger struct {
	calls int
}

func (f *fakeLedger) PostTransaction(ctx context.Context, reference, description string, entries []domain.PostingEntry) error {
	f.calls++
	return nil
}

func TestCreatePlan_Invalid(t *testing.T) {
	uc := NewBillingUsecase(&fakeBillingRepo{}, &fakeLedger{}, "rev-1", "cash-1")
	_, err := uc.CreatePlan(context.Background(), "Bad", "USD", "weekly", 100)
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestGenerateInvoice_Duplicate(t *testing.T) {
	repo := &fakeBillingRepo{activeInv: true}
	uc := NewBillingUsecase(repo, &fakeLedger{}, "rev-1", "cash-1")
	_, err := uc.GenerateInvoice(context.Background(), "sub-1")
	if !errors.Is(err, domain.ErrDuplicateInvoice) {
		t.Fatalf("expected ErrDuplicateInvoice, got %v", err)
	}
}

func TestPayInvoice_Success(t *testing.T) {
	ledger := &fakeLedger{}
	uc := NewBillingUsecase(&fakeBillingRepo{}, ledger, "rev-1", "cash-1")
	inv, err := uc.PayInvoice(context.Background(), "inv-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if inv.Status != "paid" || ledger.calls != 1 {
		t.Fatalf("expected paid and 1 ledger call, got %s / %d", inv.Status, ledger.calls)
	}
}
