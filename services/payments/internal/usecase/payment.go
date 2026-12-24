package usecase

import (
	"context"
	"errors"

	"github.com/ledgerflow/payments/internal/domain"
)

// PaymentRepository storage contract
type PaymentRepository interface {
	CreateIntent(ctx context.Context, p domain.PaymentIntent) (domain.PaymentIntent, error)
	GetIntent(ctx context.Context, id string) (domain.PaymentIntent, error)
	ListIntents(ctx context.Context) ([]domain.PaymentIntent, error)
	UpdateStatus(ctx context.Context, id, status string) error
}

// BillingClient port to Billing service
type BillingClient interface {
	PayInvoice(ctx context.Context, invoiceID string) error
}

// PaymentUsecase contains payment orchestration logic
type PaymentUsecase struct {
	repo    PaymentRepository
	billing BillingClient
}

func NewPaymentUsecase(repo PaymentRepository, billing BillingClient) *PaymentUsecase {
	return &PaymentUsecase{repo: repo, billing: billing}
}

// routeProvider simulates smart PSP routing
func routeProvider(amount int64) string {
	if amount <= 5000 {
		return "mock_stripe"
	}
	return "mock_razorpay"
}

func (u *PaymentUsecase) CreateIntent(ctx context.Context, invoiceID string, amount int64, currency, idemKey string) (domain.PaymentIntent, error) {
	if invoiceID == "" || amount <= 0 || idemKey == "" {
		return domain.PaymentIntent{}, domain.ErrInvalidInput
	}
	if currency == "" {
		currency = "USD"
	}
	return u.repo.CreateIntent(ctx, domain.PaymentIntent{
		InvoiceID:      invoiceID,
		Amount:         amount,
		Currency:       currency,
		Provider:       routeProvider(amount),
		Status:         "pending",
		IdempotencyKey: idemKey,
	})
}

func (u *PaymentUsecase) ListIntents(ctx context.Context) ([]domain.PaymentIntent, error) {
	return u.repo.ListIntents(ctx)
}

// ConfirmIntent settles the payment via Billing service
func (u *PaymentUsecase) ConfirmIntent(ctx context.Context, id string) (domain.PaymentIntent, error) {
	if id == "" {
		return domain.PaymentIntent{}, errors.New("payment id required")
	}
	intent, err := u.repo.GetIntent(ctx, id)
	if err != nil {
		return domain.PaymentIntent{}, err
	}
	if intent.Status != "pending" {
		return domain.PaymentIntent{}, domain.ErrAlreadyConfirmed
	}

	if err := u.billing.PayInvoice(ctx, intent.InvoiceID); err != nil {
		_ = u.repo.UpdateStatus(ctx, id, "failed")
		return domain.PaymentIntent{}, err
	}

	if err := u.repo.UpdateStatus(ctx, id, "succeeded"); err != nil {
		return domain.PaymentIntent{}, err
	}
	intent.Status = "succeeded"
	return intent, nil
}
