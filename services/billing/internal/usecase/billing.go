package usecase

import (
	"context"
	"errors"

	"github.com/ledgerflow/billing/internal/domain"
)

type BillingRepository interface {
	CreatePlan(ctx context.Context, p domain.Plan) (domain.Plan, error)
	ListPlans(ctx context.Context) ([]domain.Plan, error)
	CreateSubscription(ctx context.Context, s domain.Subscription) (domain.Subscription, error)
	ListSubscriptions(ctx context.Context) ([]domain.Subscription, error)
	GetSubscriptionWithPlan(ctx context.Context, subID string) (domain.Subscription, domain.Plan, error)
	InsertInvoice(ctx context.Context, inv domain.Invoice) (domain.Invoice, error)
	UpdateInvoiceStatus(ctx context.Context, invoiceID, status string) error
	ListInvoices(ctx context.Context) ([]domain.Invoice, error)
	HasActiveInvoiceForSubscription(ctx context.Context, subID string) (bool, error)
	GetInvoiceWithAccount(ctx context.Context, invoiceID string) (domain.Invoice, string, error)
}

type LedgerClient interface {
	PostTransaction(ctx context.Context, reference, description string, entries []domain.PostingEntry) error
}

// EventSink receives billing lifecycle events
type EventSink interface {
	OnInvoiceIssued(ctx context.Context, invoiceID string, amount int64, currency string)
}

type BillingUsecase struct {
	repo             BillingRepository
	ledger           LedgerClient
	revenueAccountID string
	cashAccountID    string
	events           EventSink
}

func NewBillingUsecase(repo BillingRepository, ledger LedgerClient, revenueAccountID, cashAccountID string, sinks ...EventSink) *BillingUsecase {
	uc := &BillingUsecase{
		repo:             repo,
		ledger:           ledger,
		revenueAccountID: revenueAccountID,
		cashAccountID:    cashAccountID,
	}
	if len(sinks) > 0 {
		uc.events = sinks[0]
	}
	return uc
}

func (u *BillingUsecase) CreatePlan(ctx context.Context, name, currency, interval string, amount int64) (domain.Plan, error) {
	if name == "" || amount <= 0 || (interval != "monthly" && interval != "yearly") {
		return domain.Plan{}, domain.ErrInvalidInput
	}
	if currency == "" {
		currency = "USD"
	}
	return u.repo.CreatePlan(ctx, domain.Plan{Name: name, Amount: amount, Currency: currency, Interval: interval})
}

func (u *BillingUsecase) ListPlans(ctx context.Context) ([]domain.Plan, error) {
	return u.repo.ListPlans(ctx)
}

func (u *BillingUsecase) CreateSubscription(ctx context.Context, accountID, planID string) (domain.Subscription, error) {
	if accountID == "" || planID == "" {
		return domain.Subscription{}, domain.ErrInvalidInput
	}
	return u.repo.CreateSubscription(ctx, domain.Subscription{AccountID: accountID, PlanID: planID, Status: "active"})
}

func (u *BillingUsecase) ListSubscriptions(ctx context.Context) ([]domain.Subscription, error) {
	return u.repo.ListSubscriptions(ctx)
}

func (u *BillingUsecase) ListInvoices(ctx context.Context) ([]domain.Invoice, error) {
	return u.repo.ListInvoices(ctx)
}

func (u *BillingUsecase) GenerateInvoice(ctx context.Context, subID string) (domain.Invoice, error) {
	if subID == "" {
		return domain.Invoice{}, errors.New("subscription_id required")
	}
	if u.revenueAccountID == "" {
		return domain.Invoice{}, errors.New("REVENUE_ACCOUNT_ID not configured")
	}

	hasActive, err := u.repo.HasActiveInvoiceForSubscription(ctx, subID)
	if err != nil {
		return domain.Invoice{}, err
	}
	if hasActive {
		return domain.Invoice{}, domain.ErrDuplicateInvoice
	}

	sub, plan, err := u.repo.GetSubscriptionWithPlan(ctx, subID)
	if err != nil {
		return domain.Invoice{}, err
	}

	inv, err := u.repo.InsertInvoice(ctx, domain.Invoice{
		SubscriptionID: sub.ID,
		Amount:         plan.Amount,
		Currency:       plan.Currency,
		Status:         "pending",
	})
	if err != nil {
		return domain.Invoice{}, err
	}

	entries := []domain.PostingEntry{
		{AccountID: sub.AccountID, Direction: "debit", Amount: plan.Amount},
		{AccountID: u.revenueAccountID, Direction: "credit", Amount: plan.Amount},
	}
	if err := u.ledger.PostTransaction(ctx, "inv_"+inv.ID, "Invoice "+inv.ID+" for subscription "+sub.ID, entries); err != nil {
		return domain.Invoice{}, err
	}

	if err := u.repo.UpdateInvoiceStatus(ctx, inv.ID, "issued"); err != nil {
		return domain.Invoice{}, err
	}
	inv.Status = "issued"
	if u.events != nil {
		u.events.OnInvoiceIssued(ctx, inv.ID, inv.Amount, inv.Currency)
	}
	return inv, nil
}

func (u *BillingUsecase) PayInvoice(ctx context.Context, invoiceID string) (domain.Invoice, error) {
	if invoiceID == "" {
		return domain.Invoice{}, errors.New("invoice_id required")
	}
	if u.cashAccountID == "" {
		return domain.Invoice{}, errors.New("CASH_ACCOUNT_ID not configured")
	}

	inv, accountID, err := u.repo.GetInvoiceWithAccount(ctx, invoiceID)
	if err != nil {
		return domain.Invoice{}, err
	}
	if inv.Status == "paid" {
		return domain.Invoice{}, domain.ErrInvoiceAlreadyPaid
	}

	entries := []domain.PostingEntry{
		{AccountID: u.cashAccountID, Direction: "debit", Amount: inv.Amount},
		{AccountID: accountID, Direction: "credit", Amount: inv.Amount},
	}
	if err := u.ledger.PostTransaction(ctx, "pay_"+inv.ID, "Payment for invoice "+inv.ID, entries); err != nil {
		return domain.Invoice{}, err
	}

	if err := u.repo.UpdateInvoiceStatus(ctx, inv.ID, "paid"); err != nil {
		return domain.Invoice{}, err
	}
	inv.Status = "paid"
	return inv, nil
}
