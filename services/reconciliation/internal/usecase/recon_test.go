package usecase

import (
	"context"
	"testing"

	"github.com/ledgerflow/reconciliation/internal/domain"
)

type fakeReconRepo struct{ recs []domain.ReconResult }

func (f *fakeReconRepo) FindSucceededPaymentByInvoice(ctx context.Context, invoiceID string) (string, int64, string, error) {
	if invoiceID == "inv-ok" { return "pay-1", 1000, "USD", nil }
	return "", 0, "", nil
}
func (f *fakeReconRepo) UpsertRecord(ctx context.Context, r domain.ReconResult) (domain.ReconResult, error) {
	r.ID = "rec-1"; f.recs = append(f.recs, r); return r, nil
}
func (f *fakeReconRepo) ListRecords(ctx context.Context) ([]domain.ReconResult, error) { return f.recs, nil }
func (f *fakeReconRepo) ListExceptions(ctx context.Context) ([]domain.ReconResult, error) { return nil, nil }

func TestRecon_MatchedAndUnmatched(t *testing.T) {
	uc := NewReconciliationUsecase(&fakeReconRepo{})
	res, err := uc.ImportRecords(context.Background(), []domain.ExternalRecord{
		{ExternalID: "e1", InvoiceID: "inv-ok", Amount: 1000, Currency: "USD"},
		{ExternalID: "e2", InvoiceID: "inv-missing", Amount: 1000, Currency: "USD"},
	})
	if err != nil { t.Fatal(err) }
	if len(res) != 2 || res[0].Status != "matched" || res[1].Status != "unmatched" {
		t.Fatalf("unexpected results: %+v", res)
	}
}
