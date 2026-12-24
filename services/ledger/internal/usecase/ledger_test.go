package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ledgerflow/ledger/internal/domain"
)

// fakeRepo is an in-memory mock repository for unit testing
type fakeRepo struct {
	accounts []domain.Account
	txns     map[string]domain.Transaction
}

func (f *fakeRepo) CreateAccount(ctx context.Context, a domain.Account) (domain.Account, error) {
	a.ID = "acc-1"
	f.accounts = append(f.accounts, a)
	return a, nil
}

func (f *fakeRepo) ListAccounts(ctx context.Context) ([]domain.Account, error) {
	return f.accounts, nil
}

func (f *fakeRepo) PostTransaction(ctx context.Context, t domain.Transaction) (string, error) {
	if f.txns == nil {
		f.txns = map[string]domain.Transaction{}
	}
	if _, exists := f.txns[t.Reference]; exists {
		return "", domain.ErrDuplicateRef
	}
	f.txns[t.Reference] = t
	return "txn-1", nil
}

func (f *fakeRepo) ReverseTransaction(ctx context.Context, origID string) (string, error) {
	return "rev-1", nil
}

func (f *fakeRepo) ListTransactions(ctx context.Context, limit, offset int) ([]domain.Transaction, error) {
	return nil, nil
}

func (f *fakeRepo) ListAccountEntries(ctx context.Context, accountID string, limit, offset int) ([]domain.LedgerEntry, error) {
	return nil, nil
}

// TestCreateAccount_Validation checks required fields
func TestCreateAccount_Validation(t *testing.T) {
	uc := NewLedgerUsecase(&fakeRepo{})
	_, err := uc.CreateAccount(context.Background(), "", "liability", "USD")
	if err == nil {
		t.Fatal("expected error for empty name")
	}
}

// TestPostTransaction_Unbalanced checks debit != credit rejection
func TestPostTransaction_Unbalanced(t *testing.T) {
	uc := NewLedgerUsecase(&fakeRepo{})
	_, err := uc.PostTransaction(context.Background(), domain.Transaction{
		Reference: "ref1",
		Entries: []domain.Entry{
			{AccountID: "a1", Direction: "debit", Amount: 100},
			{AccountID: "a2", Direction: "credit", Amount: 90},
		},
	})
	if !errors.Is(err, domain.ErrUnbalanced) {
		t.Fatalf("expected ErrUnbalanced, got %v", err)
	}
}

// TestPostTransaction_DuplicateRef checks idempotency on reference
func TestPostTransaction_DuplicateRef(t *testing.T) {
	repo := &fakeRepo{txns: map[string]domain.Transaction{"ref1": {}}}
	uc := NewLedgerUsecase(repo)
	_, err := uc.PostTransaction(context.Background(), domain.Transaction{
		Reference: "ref1",
		Entries: []domain.Entry{
			{AccountID: "a1", Direction: "debit", Amount: 100},
			{AccountID: "a2", Direction: "credit", Amount: 100},
		},
	})
	if !errors.Is(err, domain.ErrDuplicateRef) {
		t.Fatalf("expected ErrDuplicateRef, got %v", err)
	}
}

// TestPostTransaction_Success checks balanced transaction succeeds
func TestPostTransaction_Success(t *testing.T) {
	uc := NewLedgerUsecase(&fakeRepo{})
	id, err := uc.PostTransaction(context.Background(), domain.Transaction{
		Reference: "ref_ok",
		Entries: []domain.Entry{
			{AccountID: "a1", Direction: "debit", Amount: 500},
			{AccountID: "a2", Direction: "credit", Amount: 500},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id == "" {
		t.Fatal("expected transaction id")
	}
}

func (f *fakeRepo) GetAccountBalance(ctx context.Context, accountID string) (domain.Account, error) {
	return domain.Account{ID: accountID, Balance: 0}, nil
}
