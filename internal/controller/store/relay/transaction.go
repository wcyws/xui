package relay

import (
	"context"
	"database/sql"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	relaylink "github.com/wcyws/xui/internal/controller/relay"
)

// These adapters reuse the cumulative #245 SQL and error handling inside the
// caller's transaction. They never begin, commit or roll back a transaction.
type relayQueryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

type suppliedTx struct{ tx *sql.Tx }

func (t suppliedTx) WithTx(_ context.Context, fn func(*sql.Tx) error) error { return fn(t.tx) }

func (r *Repository) readDB() relayQueryer {
	if r.query != nil {
		return r.query
	}
	return r.db
}

func (r *Repository) inTx(tx *sql.Tx) (*Repository, error) {
	if r == nil || tx == nil {
		return nil, derrors.New(derrors.CodeUnavailable, "relay transaction is unavailable")
	}
	bound := *r
	bound.tx = suppliedTx{tx}
	bound.query = tx
	return &bound, nil
}

func (r *Repository) CreateTx(ctx context.Context, tx *sql.Tx, link relaylink.RelayLink) (relaylink.RelayLink, error) {
	bound, err := r.inTx(tx)
	if err != nil {
		return relaylink.RelayLink{}, err
	}
	return bound.Create(ctx, link)
}

func (r *Repository) GetTx(ctx context.Context, tx *sql.Tx, id string) (relaylink.RelayLink, error) {
	bound, err := r.inTx(tx)
	if err != nil {
		return relaylink.RelayLink{}, err
	}
	return bound.Get(ctx, id)
}

func (r *Repository) UpdateTx(ctx context.Context, tx *sql.Tx, link relaylink.RelayLink) (relaylink.RelayLink, error) {
	bound, err := r.inTx(tx)
	if err != nil {
		return relaylink.RelayLink{}, err
	}
	return bound.Update(ctx, link)
}

func (r *Repository) ListTx(ctx context.Context, tx *sql.Tx, filter relaylink.RelayFilter) ([]relaylink.RelayLink, error) {
	bound, err := r.inTx(tx)
	if err != nil {
		return nil, err
	}
	return bound.List(ctx, filter)
}

func (r *Repository) DeleteTx(ctx context.Context, tx *sql.Tx, id string) error {
	bound, err := r.inTx(tx)
	if err != nil {
		return err
	}
	return bound.Delete(ctx, id)
}
