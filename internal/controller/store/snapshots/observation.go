package snapshots

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/telemetry"
)

// UpsertObservation atomically replaces a complete observation in the caller's
// transaction, without touching the readiness row or the contribution ledger.
func (r *Repository) UpsertObservation(ctx context.Context, input telemetry.SavedNodeObservation) error {
	if r == nil || r.db == nil || isNilTransactionRunner(r.tx) {
		return derrors.Unavailable("observation repository is unavailable", "snapshots.UpsertObservation")
	}
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		var current string
		err := tx.QueryRowContext(ctx, `SELECT received_at FROM node_observations WHERE node_id=?`, input.NodeID).Scan(&current)
		if err == nil {
			at, err := time.Parse(time.RFC3339Nano, current)
			if err != nil {
				return err
			}
			if input.ReceivedAt.Before(at) {
				return nil
			}
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO node_observations(node_id,received_at,raw) VALUES(?,?,?)
			ON CONFLICT(node_id) DO UPDATE SET received_at=excluded.received_at,raw=excluded.raw`,
			input.NodeID, input.ReceivedAt.UTC().Format(time.RFC3339Nano), input.Raw)
		return err
	})
	if err != nil {
		return fmt.Errorf("save complete node observation: %w", err)
	}
	return nil
}

// GetObservation only reads persisted bytes. A missing row is distinct from
// a failed read or a corrupt persisted receive time.
func (r *Repository) GetObservation(ctx context.Context, nodeID string) (*telemetry.SavedNodeObservation, error) {
	if r == nil || r.db == nil {
		return nil, derrors.Unavailable("observation repository is unavailable", "snapshots.GetObservation")
	}
	var raw []byte
	var at string
	err := r.db.QueryRowContext(ctx, `SELECT received_at,raw FROM node_observations WHERE node_id=?`, nodeID).Scan(&at, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read complete node observation: %w", err)
	}
	received, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return nil, fmt.Errorf("read complete node observation time: %w", err)
	}
	return &telemetry.SavedNodeObservation{NodeID: nodeID, ReceivedAt: received.UTC(), Raw: raw}, nil
}
