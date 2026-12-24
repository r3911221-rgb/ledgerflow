package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ledgerflow/dunning/internal/domain"
)

type fakeDunningRepo struct{ cases map[string]domain.DunningCase }

func (f *fakeDunningRepo) CreateCase(ctx context.Context, c domain.DunningCase) (domain.DunningCase, error) {
	c.ID = "case-1"
	if f.cases == nil { f.cases = map[string]domain.DunningCase{} }
	f.cases[c.ID] = c
	return c, nil
}
func (f *fakeDunningRepo) GetCase(ctx context.Context, id string) (domain.DunningCase, error) {
	c, ok := f.cases[id]
	if !ok { return c, domain.ErrNotFound }
	return c, nil
}
func (f *fakeDunningRepo) ListCases(ctx context.Context) ([]domain.DunningCase, error) { return nil, nil }
func (f *fakeDunningRepo) UpdateCase(ctx context.Context, c domain.DunningCase) error {
	f.cases[c.ID] = c
	return nil
}

func TestDunning_Exhausted(t *testing.T) {
	repo := &fakeDunningRepo{}
	uc := NewDunningUsecase(repo)
	c, err := uc.StartCase(context.Background(), "inv-1", 2)
	if err != nil { t.Fatal(err) }
	_, _ = uc.RetryCase(context.Background(), c.ID, "fail1")
	c2, err := uc.RetryCase(context.Background(), c.ID, "fail2")
	if err != nil || c2.Status != "exhausted" {
		t.Fatalf("expected exhausted, got %v / %s", err, c2.Status)
	}
	_, err = uc.RetryCase(context.Background(), c.ID, "fail3")
	if !errors.Is(err, domain.ErrNotActive) {
		t.Fatalf("expected ErrNotActive, got %v", err)
	}
}
