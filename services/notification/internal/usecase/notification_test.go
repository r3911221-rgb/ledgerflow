package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ledgerflow/notification/internal/domain"
)

type fakeNotifRepo struct{ n domain.Notification }

func (f *fakeNotifRepo) Create(ctx context.Context, n domain.Notification) (domain.Notification, error) {
	n.ID = "n-1"; f.n = n; return n, nil
}
func (f *fakeNotifRepo) Get(ctx context.Context, id string) (domain.Notification, error) { return f.n, nil }
func (f *fakeNotifRepo) List(ctx context.Context) ([]domain.Notification, error) { return []domain.Notification{f.n}, nil }
func (f *fakeNotifRepo) Update(ctx context.Context, n domain.Notification) error { f.n = n; return nil }

func TestNotification_Send(t *testing.T) {
	uc := NewNotificationUsecase(&fakeNotifRepo{})
	_, err := uc.Send(context.Background(), "fax", "a@b.com", "s", "b")
	if !errors.Is(err, domain.ErrInvalidInput) { t.Fatalf("expected ErrInvalidInput, got %v", err) }
	n, err := uc.Send(context.Background(), "email", "ok@example.com", "Sub", "Body")
	if err != nil || n.Status != "sent" { t.Fatalf("expected sent, got %+v %v", n, err) }
	n2, err := uc.Send(context.Background(), "email", "fail@example.com", "Sub", "Body")
	if err != nil || n2.Status != "failed" { t.Fatalf("expected failed, got %+v %v", n2, err) }
}
