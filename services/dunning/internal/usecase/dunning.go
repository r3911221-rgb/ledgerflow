package usecase

import (
	"context"
	"errors"

	"github.com/ledgerflow/dunning/internal/domain"
)

// DunningRepository storage contract
type DunningRepository interface {
	CreateCase(ctx context.Context, c domain.DunningCase) (domain.DunningCase, error)
	GetCase(ctx context.Context, id string) (domain.DunningCase, error)
	ListCases(ctx context.Context) ([]domain.DunningCase, error)
	UpdateCase(ctx context.Context, c domain.DunningCase) error
}

// DunningUsecase contains retry/overdue business logic
type DunningUsecase struct {
	repo DunningRepository
}

func NewDunningUsecase(repo DunningRepository) *DunningUsecase {
	return &DunningUsecase{repo: repo}
}

func (u *DunningUsecase) StartCase(ctx context.Context, invoiceID string, maxAttempts int) (domain.DunningCase, error) {
	if invoiceID == "" {
		return domain.DunningCase{}, domain.ErrInvalidInput
	}
	if maxAttempts <= 0 {
		maxAttempts = 3
	}
	return u.repo.CreateCase(ctx, domain.DunningCase{
		InvoiceID:   invoiceID,
		MaxAttempts: maxAttempts,
		Status:      "active",
	})
}

func (u *DunningUsecase) ListCases(ctx context.Context) ([]domain.DunningCase, error) {
	return u.repo.ListCases(ctx)
}

// RetryCase increments attempts; marks exhausted when max attempts reached
func (u *DunningUsecase) RetryCase(ctx context.Context, id, errMsg string) (domain.DunningCase, error) {
	if id == "" {
		return domain.DunningCase{}, errors.New("id required")
	}
	c, err := u.repo.GetCase(ctx, id)
	if err != nil {
		return domain.DunningCase{}, err
	}
	if c.Status != "active" {
		return domain.DunningCase{}, domain.ErrNotActive
	}

	c.Attempts++
	c.LastError = errMsg
	if c.Attempts >= c.MaxAttempts {
		c.Status = "exhausted"
	}

	if err := u.repo.UpdateCase(ctx, c); err != nil {
		return domain.DunningCase{}, err
	}
	return c, nil
}

// ResolveCase marks a case recovered when payment succeeds
func (u *DunningUsecase) ResolveCase(ctx context.Context, id string) (domain.DunningCase, error) {
	if id == "" {
		return domain.DunningCase{}, errors.New("id required")
	}
	c, err := u.repo.GetCase(ctx, id)
	if err != nil {
		return domain.DunningCase{}, err
	}
	if c.Status == "recovered" {
		return c, nil
	}
	c.Status = "recovered"
	c.LastError = ""
	if err := u.repo.UpdateCase(ctx, c); err != nil {
		return domain.DunningCase{}, err
	}
	return c, nil
}
