package usecase

import (
	"context"
	"errors"
	"strings"

	"github.com/ledgerflow/notification/internal/domain"
)

// NotificationRepository storage contract
type NotificationRepository interface {
	Create(ctx context.Context, n domain.Notification) (domain.Notification, error)
	Get(ctx context.Context, id string) (domain.Notification, error)
	List(ctx context.Context) ([]domain.Notification, error)
	Update(ctx context.Context, n domain.Notification) error
}

// NotificationUsecase contains delivery simulation and retry logic
type NotificationUsecase struct {
	repo NotificationRepository
}

func NewNotificationUsecase(repo NotificationRepository) *NotificationUsecase {
	return &NotificationUsecase{repo: repo}
}

func (u *NotificationUsecase) Send(ctx context.Context, channel, recipient, subject, body string) (domain.Notification, error) {
	if channel != "email" && channel != "sms" && channel != "push" {
		return domain.Notification{}, domain.ErrInvalidInput
	}
	if recipient == "" || body == "" {
		return domain.Notification{}, domain.ErrInvalidInput
	}

	n, err := u.repo.Create(ctx, domain.Notification{
		Channel:   channel,
		Recipient: recipient,
		Subject:   subject,
		Body:      body,
		Status:    "pending",
	})
	if err != nil {
		return domain.Notification{}, err
	}

	// Simulated provider delivery: recipients containing "fail" trigger retry + failure
	simulateFailure := strings.Contains(strings.ToLower(recipient), "fail")
	if simulateFailure {
		n.Attempts = 2
		n.Status = "failed"
		n.LastError = "provider rejected recipient (simulated)"
	} else {
		n.Attempts = 1
		n.Status = "sent"
		n.LastError = ""
	}

	if err := u.repo.Update(ctx, n); err != nil {
		return domain.Notification{}, err
	}
	return n, nil
}

func (u *NotificationUsecase) List(ctx context.Context) ([]domain.Notification, error) {
	return u.repo.List(ctx)
}

func (u *NotificationUsecase) Get(ctx context.Context, id string) (domain.Notification, error) {
	if id == "" {
		return domain.Notification{}, errors.New("id required")
	}
	return u.repo.Get(ctx, id)
}
