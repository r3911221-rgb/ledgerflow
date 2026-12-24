package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/auth/internal/domain"
)

// AuthRepo implements AuthRepository using PostgreSQL
type AuthRepo struct {
	db *pgxpool.Pool
}

func NewAuthRepo(db *pgxpool.Pool) *AuthRepo {
	return &AuthRepo{db: db}
}

func (r *AuthRepo) CreateTenant(ctx context.Context, t domain.Tenant) (domain.Tenant, error) {
	err := r.db.QueryRow(ctx,
		`INSERT INTO tenants (name) VALUES ($1) RETURNING id`, t.Name,
	).Scan(&t.ID)
	return t, err
}

func (r *AuthRepo) ListTenants(ctx context.Context) ([]domain.Tenant, error) {
	rows, err := r.db.Query(ctx, `SELECT id, name FROM tenants ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.Tenant{}
	for rows.Next() {
		var t domain.Tenant
		if err := rows.Scan(&t.ID, &t.Name); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *AuthRepo) TenantExists(ctx context.Context, id string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM tenants WHERE id=$1)`, id).Scan(&exists)
	return exists, err
}

func (r *AuthRepo) CreateAPIKey(ctx context.Context, k domain.APIKey, keyHash string) (domain.APIKey, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO api_keys (tenant_id, prefix, key_hash, active)
		VALUES ($1,$2,$3,$4) RETURNING id`,
		k.TenantID, k.Prefix, keyHash, k.Active,
	).Scan(&k.ID)
	return k, err
}

func (r *AuthRepo) FindByHash(ctx context.Context, hash string) (domain.APIKey, error) {
	var k domain.APIKey
	err := r.db.QueryRow(ctx, `
		SELECT id, tenant_id, prefix, active
		FROM api_keys WHERE key_hash=$1`, hash).
		Scan(&k.ID, &k.TenantID, &k.Prefix, &k.Active)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return k, domain.ErrNotFound
		}
		return k, err
	}
	return k, nil
}

func (r *AuthRepo) ListKeysByTenant(ctx context.Context, tenantID string) ([]domain.APIKey, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, tenant_id, prefix, active
		FROM api_keys WHERE tenant_id=$1 ORDER BY created_at DESC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.APIKey{}
	for rows.Next() {
		var k domain.APIKey
		if err := rows.Scan(&k.ID, &k.TenantID, &k.Prefix, &k.Active); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}
