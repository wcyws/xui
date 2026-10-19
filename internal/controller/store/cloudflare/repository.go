package cloudflare

import (
	"context"
	"database/sql"
	"errors"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	domain "github.com/wcyws/xui/internal/controller/certificates"
)

// Adapted from the fixed #247/#249/#251/#255 parameterized insert/list
// providers. Typed relationships and encrypted token replace opaque payloads.
type TxRunner interface {
	WithTx(context.Context, func(*sql.Tx) error) error
}
type Repository struct {
	db *sql.DB
	tx TxRunner
}

func NewRepository(db *sql.DB, tx TxRunner) *Repository { return &Repository{db: db, tx: tx} }
func (r *Repository) CreateProvider(ctx context.Context, p domain.Provider) (domain.Provider, error) {
	p.CreatedAt = time.Now().UTC()
	p.UpdatedAt = p.CreatedAt
	p.EncryptedToken = append([]byte(nil), p.EncryptedToken...)
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO dns_providers(id,name,zone_id,encrypted_token,created_at,updated_at) VALUES(?,?,?,?,?,?) ON CONFLICT(id) DO NOTHING`, p.ID, p.Name, p.ZoneID, p.EncryptedToken, p.CreatedAt.Format(time.RFC3339Nano), p.UpdatedAt.Format(time.RFC3339Nano))
		return inserted(res, err)
	})
	if err != nil {
		return domain.Provider{}, storeError(err)
	}
	return p, nil
}
func (r *Repository) ListProviders(ctx context.Context) ([]domain.Provider, error) {
	return r.providers(ctx, `SELECT id,name,zone_id,encrypted_token,created_at,updated_at FROM dns_providers ORDER BY id`)
}
func (r *Repository) GetProvider(ctx context.Context, id string) (domain.Provider, error) {
	rows, err := r.providers(ctx, `SELECT id,name,zone_id,encrypted_token,created_at,updated_at FROM dns_providers WHERE id=?`, id)
	if err != nil {
		return domain.Provider{}, err
	}
	if len(rows) == 0 {
		return domain.Provider{}, derrors.New(derrors.CodeNotFound, "provider was not found")
	}
	return rows[0], nil
}
func (r *Repository) providers(ctx context.Context, query string, args ...any) ([]domain.Provider, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, storeError(err)
	}
	defer rows.Close()
	out := make([]domain.Provider, 0)
	for rows.Next() {
		var p domain.Provider
		var a, b string
		if err := rows.Scan(&p.ID, &p.Name, &p.ZoneID, &p.EncryptedToken, &a, &b); err != nil {
			return nil, storeError(err)
		}
		p.CreatedAt, err = time.Parse(time.RFC3339Nano, a)
		if err != nil {
			return nil, storeError(err)
		}
		p.UpdatedAt, err = time.Parse(time.RFC3339Nano, b)
		if err != nil {
			return nil, storeError(err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, storeError(err)
	}
	return out, nil
}
func (r *Repository) CreateHostname(ctx context.Context, h domain.Hostname) (domain.Hostname, error) {
	h.CreatedAt = time.Now().UTC()
	h.UpdatedAt = h.CreatedAt
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO hostnames(id,node_id,provider_id,fqdn,created_at,updated_at) VALUES(?,?,?,?,?,?) ON CONFLICT(id) DO NOTHING`, h.ID, h.NodeID, h.ProviderID, h.FQDN, h.CreatedAt.Format(time.RFC3339Nano), h.UpdatedAt.Format(time.RFC3339Nano))
		return inserted(res, err)
	})
	if err != nil {
		return domain.Hostname{}, storeError(err)
	}
	return h, nil
}
func (r *Repository) GetHostname(ctx context.Context, id string) (domain.Hostname, error) {
	rows, err := r.hostnames(ctx, `SELECT id,node_id,provider_id,fqdn,created_at,updated_at FROM hostnames WHERE id=?`, id)
	if err != nil {
		return domain.Hostname{}, err
	}
	if len(rows) == 0 {
		return domain.Hostname{}, derrors.New(derrors.CodeNotFound, "hostname was not found")
	}
	return rows[0], nil
}
func (r *Repository) ListHostnames(ctx context.Context, f domain.HostnameFilter) ([]domain.Hostname, error) {
	return r.hostnames(ctx, `SELECT id,node_id,provider_id,fqdn,created_at,updated_at FROM hostnames WHERE (?='' OR node_id=?) AND (?='' OR provider_id=?) ORDER BY id`, f.NodeID, f.NodeID, f.ProviderID, f.ProviderID)
}
func (r *Repository) hostnames(ctx context.Context, query string, args ...any) ([]domain.Hostname, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, storeError(err)
	}
	defer rows.Close()
	out := make([]domain.Hostname, 0)
	for rows.Next() {
		var h domain.Hostname
		var a, b string
		if err := rows.Scan(&h.ID, &h.NodeID, &h.ProviderID, &h.FQDN, &a, &b); err != nil {
			return nil, storeError(err)
		}
		h.CreatedAt, err = time.Parse(time.RFC3339Nano, a)
		if err != nil {
			return nil, storeError(err)
		}
		h.UpdatedAt, err = time.Parse(time.RFC3339Nano, b)
		if err != nil {
			return nil, storeError(err)
		}
		out = append(out, h)
	}
	if err := rows.Err(); err != nil {
		return nil, storeError(err)
	}
	return out, nil
}

var errConflict = errors.New("certificate entity ID already exists")

func inserted(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errConflict
	}
	return nil
}
func storeError(err error) error {
	code := derrors.Code("certificates.store_failed")
	if errors.Is(err, errConflict) {
		code = derrors.CodeConflict
	}
	return derrors.New(code, "certificate persistence failed").WithWrap(err)
}
