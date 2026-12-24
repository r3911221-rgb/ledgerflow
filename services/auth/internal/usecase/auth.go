package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"github.com/ledgerflow/auth/internal/domain"
)

// AuthRepository storage contract
type AuthRepository interface {
	CreateTenant(ctx context.Context, t domain.Tenant) (domain.Tenant, error)
	ListTenants(ctx context.Context) ([]domain.Tenant, error)
	TenantExists(ctx context.Context, id string) (bool, error)
	CreateAPIKey(ctx context.Context, k domain.APIKey, keyHash string) (domain.APIKey, error)
	FindByHash(ctx context.Context, hash string) (domain.APIKey, error)
	ListKeysByTenant(ctx context.Context, tenantID string) ([]domain.APIKey, error)
}

// AuthUsecase contains tenant and API key logic
type AuthUsecase struct {
	repo AuthRepository
}

func NewAuthUsecase(repo AuthRepository) *AuthUsecase {
	return &AuthUsecase{repo: repo}
}

func (u *AuthUsecase) CreateTenant(ctx context.Context, name string) (domain.Tenant, error) {
	if name == "" {
		return domain.Tenant{}, domain.ErrInvalidInput
	}
	return u.repo.CreateTenant(ctx, domain.Tenant{Name: name})
}

func (u *AuthUsecase) ListTenants(ctx context.Context) ([]domain.Tenant, error) {
	return u.repo.ListTenants(ctx)
}

// CreateAPIKey generates a random key, stores only its SHA-256 hash and prefix
func (u *AuthUsecase) CreateAPIKey(ctx context.Context, tenantID string) (domain.APIKey, error) {
	if tenantID == "" {
		return domain.APIKey{}, domain.ErrInvalidInput
	}
	ok, err := u.repo.TenantExists(ctx, tenantID)
	if err != nil {
		return domain.APIKey{}, err
	}
	if !ok {
		return domain.APIKey{}, domain.ErrNotFound
	}

	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return domain.APIKey{}, err
	}
	raw := "lf_live_" + hex.EncodeToString(b)
	prefix := raw[:12]
	hash := hashKey(raw)

	key, err := u.repo.CreateAPIKey(ctx, domain.APIKey{
		TenantID: tenantID,
		Prefix:   prefix,
		Active:   true,
	}, hash)
	if err != nil {
		return domain.APIKey{}, err
	}
	key.RawKey = raw
	return key, nil
}

// VerifyAPIKey checks raw key against stored hash and returns tenant_id
func (u *AuthUsecase) VerifyAPIKey(ctx context.Context, rawKey string) (string, error) {
	if rawKey == "" {
		return "", errors.New("api key required")
	}
	hash := hashKey(rawKey)
	k, err := u.repo.FindByHash(ctx, hash)
	if err != nil || !k.Active {
		return "", domain.ErrUnauthorized
	}
	return k.TenantID, nil
}

func (u *AuthUsecase) ListKeysByTenant(ctx context.Context, tenantID string) ([]domain.APIKey, error) {
	if tenantID == "" {
		return nil, domain.ErrInvalidInput
	}
	return u.repo.ListKeysByTenant(ctx, tenantID)
}

func hashKey(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
