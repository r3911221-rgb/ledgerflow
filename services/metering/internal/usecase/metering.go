package usecase

import (
	"context"
	"errors"

	"github.com/ledgerflow/metering/internal/domain"
)

// MeteringRepository storage contract
type MeteringRepository interface {
	IngestEvents(ctx context.Context, events []domain.UsageEvent) (accepted int, skipped int, err error)
	ListEvents(ctx context.Context, limit, offset int) ([]domain.UsageEvent, error)
	GetSummary(ctx context.Context, accountID, metric string) (domain.UsageSummary, error)
}

// MeteringUsecase contains usage ingestion and aggregation logic
type MeteringUsecase struct {
	repo MeteringRepository
}

func NewMeteringUsecase(repo MeteringRepository) *MeteringUsecase {
	return &MeteringUsecase{repo: repo}
}

func (u *MeteringUsecase) IngestEvents(ctx context.Context, events []domain.UsageEvent) (int, int, error) {
	if len(events) == 0 {
		return 0, 0, errors.New("at least one event required")
	}
	for _, e := range events {
		if e.EventID == "" || e.AccountID == "" || e.Metric == "" || e.Quantity <= 0 {
			return 0, 0, domain.ErrInvalidInput
		}
	}
	return u.repo.IngestEvents(ctx, events)
}

func (u *MeteringUsecase) ListEvents(ctx context.Context, limit, offset int) ([]domain.UsageEvent, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return u.repo.ListEvents(ctx, limit, offset)
}

func (u *MeteringUsecase) GetSummary(ctx context.Context, accountID, metric string) (domain.UsageSummary, error) {
	if accountID == "" || metric == "" {
		return domain.UsageSummary{}, domain.ErrInvalidInput
	}
	return u.repo.GetSummary(ctx, accountID, metric)
}
