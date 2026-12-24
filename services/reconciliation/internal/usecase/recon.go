package usecase

import (
	"context"
	"errors"

	"github.com/ledgerflow/reconciliation/internal/domain"
)

// ReconciliationRepository storage contract
type ReconciliationRepository interface {
	FindSucceededPaymentByInvoice(ctx context.Context, invoiceID string) (paymentID string, amount int64, currency string, err error)
	UpsertRecord(ctx context.Context, r domain.ReconResult) (domain.ReconResult, error)
	ListRecords(ctx context.Context) ([]domain.ReconResult, error)
	ListExceptions(ctx context.Context) ([]domain.ReconResult, error)
}

// ReconciliationUsecase contains matching business logic
type ReconciliationUsecase struct {
	repo ReconciliationRepository
}

func NewReconciliationUsecase(repo ReconciliationRepository) *ReconciliationUsecase {
	return &ReconciliationUsecase{repo: repo}
}

// ImportRecords matches external settlement records against succeeded payment intents
func (u *ReconciliationUsecase) ImportRecords(ctx context.Context, records []domain.ExternalRecord) ([]domain.ReconResult, error) {
	if len(records) == 0 {
		return nil, domain.ErrInvalidInput
	}

	out := make([]domain.ReconResult, 0, len(records))
	for _, rec := range records {
		if rec.ExternalID == "" || rec.InvoiceID == "" || rec.Amount <= 0 {
			return nil, errors.New("external_id, invoice_id and amount > 0 required")
		}
		if rec.Currency == "" {
			rec.Currency = "USD"
		}
		if rec.Provider == "" {
			rec.Provider = "unknown"
		}

		res := domain.ReconResult{
			ExternalID: rec.ExternalID,
			InvoiceID:  rec.InvoiceID,
			Amount:     rec.Amount,
			Currency:   rec.Currency,
			Provider:   rec.Provider,
		}

		paymentID, pAmount, pCurrency, err := u.repo.FindSucceededPaymentByInvoice(ctx, rec.InvoiceID)
		if err != nil {
			return nil, err
		}

		switch {
		case paymentID == "":
			res.Status = "unmatched"
			res.Reason = "payment_not_found"
		case pAmount != rec.Amount:
			res.Status = "unmatched"
			res.Reason = "amount_mismatch"
		case pCurrency != rec.Currency:
			res.Status = "unmatched"
			res.Reason = "currency_mismatch"
		default:
			res.Status = "matched"
			res.MatchedPaymentID = paymentID
		}

		saved, err := u.repo.UpsertRecord(ctx, res)
		if err != nil {
			return nil, err
		}
		out = append(out, saved)
	}
	return out, nil
}

func (u *ReconciliationUsecase) ListRecords(ctx context.Context) ([]domain.ReconResult, error) {
	return u.repo.ListRecords(ctx)
}

func (u *ReconciliationUsecase) ListExceptions(ctx context.Context) ([]domain.ReconResult, error) {
	return u.repo.ListExceptions(ctx)
}
