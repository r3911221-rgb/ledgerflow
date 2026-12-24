package usecase

import (
	"context"
	"errors"
	"strings"

	"github.com/ledgerflow/tax/internal/domain"
)

// TaxRepository storage contract
type TaxRepository interface {
	GetRuleByCountry(ctx context.Context, country string) (domain.TaxRule, error)
	ListRules(ctx context.Context) ([]domain.TaxRule, error)
	UpsertRule(ctx context.Context, r domain.TaxRule) (domain.TaxRule, error)
}

// TaxUsecase contains tax calculation business logic
type TaxUsecase struct {
	repo TaxRepository
}

func NewTaxUsecase(repo TaxRepository) *TaxUsecase {
	return &TaxUsecase{repo: repo}
}

func (u *TaxUsecase) ListRules(ctx context.Context) ([]domain.TaxRule, error) {
	return u.repo.ListRules(ctx)
}

func (u *TaxUsecase) UpsertRule(ctx context.Context, country, taxName string, rateBps int) (domain.TaxRule, error) {
	country = strings.ToUpper(strings.TrimSpace(country))
	if country == "" || taxName == "" || rateBps < 0 {
		return domain.TaxRule{}, domain.ErrInvalidInput
	}
	return u.repo.UpsertRule(ctx, domain.TaxRule{
		Country: country,
		TaxName: taxName,
		RateBps: rateBps,
	})
}

// Calculate computes tax amount using integer basis points
func (u *TaxUsecase) Calculate(ctx context.Context, country string, amount int64) (domain.TaxCalculation, error) {
	country = strings.ToUpper(strings.TrimSpace(country))
	if country == "" || amount <= 0 {
		return domain.TaxCalculation{}, errors.New("country and amount > 0 required")
	}
	rule, err := u.repo.GetRuleByCountry(ctx, country)
	if err != nil {
		return domain.TaxCalculation{}, err
	}
	taxAmount := (amount * int64(rule.RateBps)) / 10000
	return domain.TaxCalculation{
		Country:     rule.Country,
		TaxName:     rule.TaxName,
		RateBps:     rule.RateBps,
		Amount:      amount,
		TaxAmount:   taxAmount,
		TotalAmount: amount + taxAmount,
	}, nil
}
