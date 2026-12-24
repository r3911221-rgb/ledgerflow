package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ledgerflow/auth/internal/domain"
)

type fakeAuthRepo struct{ keys map[string]domain.APIKey }

func (f *fakeAuthRepo) CreateTenant(ctx context.Context, t domain.Tenant) (domain.Tenant, error) { return t, nil }
func (f *fakeAuthRepo) ListTenants(ctx context.Context) ([]domain.Tenant, error) { return nil, nil }
func (f *fakeAuthRepo) TenantExists(ctx context.Context, id string) (bool, error) { return id == "t1", nil }
func (f *fakeAuthRepo) CreateAPIKey(ctx context.Context, k domain.APIKey, hash string) (domain.APIKey, error) {
	k.ID = "k1"
	if f.keys == nil { f.keys = map[string]domain.APIKey{} }
	f.keys[hash] = k
	return k, nil
}
func (f *fakeAuthRepo) FindByHash(ctx context.Context, hash string) (domain.APIKey, error) {
	k, ok := f.keys[hash]
	if !ok { return k, domain.ErrNotFound }
	return k, nil
}
func (f *fakeAuthRepo) ListKeysByTenant(ctx context.Context, tenantID string) ([]domain.APIKey, error) { return nil, nil }

func TestAuth_VerifyKey(t *testing.T) {
	repo := &fakeAuthRepo{}
	uc := NewAuthUsecase(repo)
	k, err := uc.CreateAPIKey(context.Background(), "t1")
	if err != nil || k.RawKey == "" { t.Fatalf("create key failed: %v", err) }
	tid, err := uc.VerifyAPIKey(context.Background(), k.RawKey)
	if err != nil || tid != "t1" { t.Fatalf("verify failed: %v %s", err, tid) }
	_, err = uc.VerifyAPIKey(context.Background(), "bad-key")
	if !errors.Is(err, domain.ErrUnauthorized) { t.Fatalf("expected ErrUnauthorized, got %v", err) }
}
