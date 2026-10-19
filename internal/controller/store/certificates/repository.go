package certificates

import (
	"context"
	"database/sql"
	"errors"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	domain "github.com/wcyws/xui/internal/controller/certificates"
)

type TxRunner interface {
	WithTx(context.Context, func(*sql.Tx) error) error
}
type Repository struct {
	db *sql.DB
	tx TxRunner
}

func NewRepository(db *sql.DB, tx TxRunner) *Repository { return &Repository{db: db, tx: tx} }
func (r *Repository) CreateProfile(ctx context.Context, p domain.Profile) (domain.Profile, error) {
	p.CreatedAt = time.Now().UTC()
	p.UpdatedAt = p.CreatedAt
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO certificate_profiles(id,name,hostname_id,node_id,ca_directory,account_email,certificate_path,private_key_path,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?) ON CONFLICT(id) DO NOTHING`, p.ID, p.Name, p.HostnameID, p.NodeID, p.CADirectory, p.AccountEmail, p.CertificatePath, p.PrivateKeyPath, p.CreatedAt.Format(time.RFC3339Nano), p.UpdatedAt.Format(time.RFC3339Nano))
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err == nil && n == 0 {
			return derrors.New(derrors.CodeConflict, "certificate profile already exists")
		}
		return err
	})
	if err != nil {
		return domain.Profile{}, failure(err)
	}
	return p, nil
}

const selectProfiles = `SELECT id,name,hostname_id,node_id,ca_directory,account_email,certificate_path,private_key_path,created_at,updated_at FROM certificate_profiles `

func (r *Repository) GetProfile(ctx context.Context, id string) (domain.Profile, error) {
	rows, err := r.read(ctx, selectProfiles+`WHERE id=?`, id)
	if err != nil {
		return domain.Profile{}, err
	}
	if len(rows) == 0 {
		return domain.Profile{}, derrors.New(derrors.CodeNotFound, "certificate profile was not found")
	}
	return rows[0], nil
}
func (r *Repository) ListProfiles(ctx context.Context, nodeID string) ([]domain.Profile, error) {
	return r.read(ctx, selectProfiles+`WHERE (?='' OR node_id=?) ORDER BY id`, nodeID, nodeID)
}
func (r *Repository) read(ctx context.Context, query string, args ...any) ([]domain.Profile, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, failure(err)
	}
	defer rows.Close()
	out := make([]domain.Profile, 0)
	for rows.Next() {
		var p domain.Profile
		var email sql.NullString
		var a, b string
		if err := rows.Scan(&p.ID, &p.Name, &p.HostnameID, &p.NodeID, &p.CADirectory, &email, &p.CertificatePath, &p.PrivateKeyPath, &a, &b); err != nil {
			return nil, failure(err)
		}
		if email.Valid {
			p.AccountEmail = &email.String
		}
		p.CreatedAt, err = time.Parse(time.RFC3339Nano, a)
		if err != nil {
			return nil, failure(err)
		}
		p.UpdatedAt, err = time.Parse(time.RFC3339Nano, b)
		if err != nil {
			return nil, failure(err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, failure(err)
	}
	return out, nil
}
func failure(err error) error {
	var domainError *derrors.DomainError
	if errors.As(err, &domainError) {
		return err
	}
	return derrors.New("certificates.store_failed", "certificate persistence failed").WithWrap(err)
}
