package usecase

import (
	"context"
	"errors"

	"github.com/ledgerflow/ledger/internal/domain"
)

// LedgerRepository defines storage contract implemented by adapters
type LedgerRepository interface {
	CreateAccount(ctx context.Context, a domain.Account) (domain.Account, error)
	ListAccounts(ctx context.Context) ([]domain.Account, error)
	GetAccountBalance(ctx context.Context, accountID string) (domain.Account, error)
	PostTransaction(ctx context.Context, t domain.Transaction) (string, error)
	ReverseTransaction(ctx context.Context, origID string) (string, error)
	ListTransactions(ctx context.Context, limit, offset int) ([]domain.Transaction, error)
	ListAccountEntries(ctx context.Context, accountID string, limit, offset int) ([]domain.LedgerEntry, error)
}

// LedgerUsecase contains business logic
type LedgerUsecase struct {
	repo LedgerRepository
}

func NewLedgerUsecase(repo LedgerRepository) *LedgerUsecase {
	return &LedgerUsecase{repo: repo}
}

func (u *LedgerUsecase) CreateAccount(ctx context.Context, name, accType, currency string) (domain.Account, error) {
	if name == "" || accType == "" {
		return domain.Account{}, errors.New("name and type required")
	}
	if currency == "" {
		currency = "USD"
	}
	return u.repo.CreateAccount(ctx, domain.Account{Name: name, Type: accType, Currency: currency})
}

func (u *LedgerUsecase) ListAccounts(ctx context.Context) ([]domain.Account, error) {
	return u.repo.ListAccounts(ctx)
}

func (u *LedgerUsecase) GetAccountBalance(ctx context.Context, accountID string) (domain.Account, error) {
	if accountID == "" {
		return domain.Account{}, errors.New("account id required")
	}
	return u.repo.GetAccountBalance(ctx, accountID)
}

func (u *LedgerUsecase) PostTransaction(ctx context.Context, t domain.Transaction) (string, error) {
	if t.Reference == "" {
		return "", errors.New("reference required")
	}
	if err := t.Validate(); err != nil {
		return "", err
	}
	return u.repo.PostTransaction(ctx, t)
}

func (u *LedgerUsecase) ReverseTransaction(ctx context.Context, origID string) (string, error) {
	if origID == "" {
		return "", errors.New("id required")
	}
	return u.repo.ReverseTransaction(ctx, origID)
}

func (u *LedgerUsecase) ListTransactions(ctx context.Context, limit, offset int) ([]domain.Transaction, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return u.repo.ListTransactions(ctx, limit, offset)
}

func (u *LedgerUsecase) ListAccountEntries(ctx context.Context, accountID string, limit, offset int) ([]domain.LedgerEntry, error) {
	if accountID == "" {
		return nil, errors.New("account id required")
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return u.repo.ListAccountEntries(ctx, accountID, limit, offset)
}
