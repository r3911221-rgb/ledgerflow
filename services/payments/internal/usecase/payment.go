package usecase

import (
	"context"
	"errors"
	"log"

	"github.com/ledgerflow/payments/internal/domain"
)

type PaymentRepository interface {
	CreateIntent(ctx context.Context, p domain.PaymentIntent) (domain.PaymentIntent, error)
	GetIntent(ctx context.Context, id string) (domain.PaymentIntent, error)
	ListIntents(ctx context.Context) ([]domain.PaymentIntent, error)
	UpdateStatus(ctx context.Context, id, status string) error
}

type BillingClient interface {
	PayInvoice(ctx context.Context, invoiceID string) error
}

type FraudClient interface {
	ScoreRisk(ctx context.Context, accountID string, amount int64) (score int, decision string, err error)
}

// EventSink receives post-payment side effects (webhook/notification)
type EventSink interface {
	OnPaymentSucceeded(ctx context.Context, invoiceID string, amount int64, currency string)
}

type PaymentUsecase struct {
	repo    PaymentRepository
	billing BillingClient
	fraud   FraudClient
	events  EventSink
}

func NewPaymentUsecase(repo PaymentRepository, billing BillingClient, fraud FraudClient, events EventSink) *PaymentUsecase {
	return &PaymentUsecase{repo: repo, billing: billing, fraud: fraud, events: events}
}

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

	if u.fraud != nil {
		_, decision, err := u.fraud.ScoreRisk(ctx, intent.InvoiceID, intent.Amount)
		if err != nil {
			_ = u.repo.UpdateStatus(ctx, id, "failed")
			return domain.PaymentIntent{}, err
		}
		if decision == "block" {
			_ = u.repo.UpdateStatus(ctx, id, "failed")
			return domain.PaymentIntent{}, errors.New("payment blocked by fraud risk")
		}
	}

	if err := u.billing.PayInvoice(ctx, intent.InvoiceID); err != nil {
		_ = u.repo.UpdateStatus(ctx, id, "failed")
		return domain.PaymentIntent{}, err
	}

	if err := u.repo.UpdateStatus(ctx, id, "succeeded"); err != nil {
		return domain.PaymentIntent{}, err
	}
	intent.Status = "succeeded"

	if u.events != nil {
		u.events.OnPaymentSucceeded(ctx, intent.InvoiceID, intent.Amount, intent.Currency)
	}
	_ = log.Default()
	return intent, nil
}
