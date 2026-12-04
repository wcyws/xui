package snapshots

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	"github.com/wcyws/xui/internal/controller/telemetry"
)

const (
	selectNodeExistsSQL = `
SELECT 1
FROM nodes
WHERE id = ? AND id NOT IN (SELECT node_id FROM removed_node_registrations)`
	selectSnapshotForUpsertSQL = `
SELECT state, observed_at
FROM node_snapshots
WHERE node_id = ?`
	insertSnapshotSQL = `
INSERT INTO node_snapshots
	(node_id, state, observed_at)
VALUES (?, ?, ?)`
	updateSnapshotSQL = `
UPDATE node_snapshots
SET state = ?, observed_at = ?
WHERE node_id = ?`
)

// UpsertLatest stores the latest observation for one configured Node.
func (r *Repository) UpsertLatest(ctx context.Context, input telemetry.NodeSnapshot) error {
	if ctx == nil {
		return invalidUpsertError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return failedUpsertError(input, "context", err)
	}
	normalized, err := normalizeSnapshot(input)
	if err != nil {
		return invalidUpsertError(input, "entity")
	}
	if r == nil || r.db == nil || isNilTransactionRunner(r.tx) {
		return unavailableUpsertError(input)
	}

	callbackEntered := false
	callbackCompleted := false
	callbackPhase := "transaction"
	var callbackErr error
	err = r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		callbackEntered = true
		if tx == nil {
			callbackErr = errors.New("transaction callback received nil transaction")
			return callbackErr
		}

		callbackPhase = "node_lookup"
		var exists int
		if err := tx.QueryRowContext(ctx, selectNodeExistsSQL, normalized.NodeID).Scan(&exists); err != nil {
			callbackErr = err
			return err
		}

		callbackPhase = "snapshot_lookup"
		var currentStateRaw, currentObservedAtRaw string
		err := tx.QueryRowContext(ctx, selectSnapshotForUpsertSQL, normalized.NodeID).Scan(&currentStateRaw, &currentObservedAtRaw)
		if errors.Is(err, sql.ErrNoRows) {
			callbackPhase = "insert"
			if _, err := tx.ExecContext(
				ctx,
				insertSnapshotSQL,
				normalized.NodeID,
				string(normalized.State),
				normalized.ObservedAt.Format(timeFormat),
			); err != nil {
				callbackErr = err
				return err
			}
			callbackCompleted = true
			return nil
		}
		if err != nil {
			callbackErr = err
			return err
		}

		callbackPhase = "latest_compare"
		currentState, err := parseSnapshotState(currentStateRaw)
		if err != nil {
			callbackErr = err
			return err
		}
		currentObservedAt, err := parseObservedAt(currentObservedAtRaw)
		if err != nil {
			callbackErr = err
			return err
		}
		switch {
		case normalized.ObservedAt.Before(currentObservedAt):
			callbackErr = errSnapshotConflict
			return callbackErr
		case normalized.ObservedAt.Equal(currentObservedAt) && normalized.State != currentState:
			callbackErr = errSnapshotConflict
			return callbackErr
		case normalized.ObservedAt.Equal(currentObservedAt):
			callbackCompleted = true
			return nil
		default:
			callbackPhase = "update"
			if _, err := tx.ExecContext(
				ctx,
				updateSnapshotSQL,
				string(normalized.State),
				normalized.ObservedAt.Format(timeFormat),
				normalized.NodeID,
			); err != nil {
				callbackErr = err
				return err
			}
			callbackCompleted = true
			return nil
		}
	})
	if err != nil {
		if callbackPhase == "node_lookup" && errors.Is(callbackErr, sql.ErrNoRows) {
			return notFoundUpsertError(input, err)
		}
		if errors.Is(callbackErr, errSnapshotConflict) {
			return conflictUpsertError(input, err)
		}
		return failedUpsertError(input, upsertFailurePhase(callbackEntered, callbackPhase, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return failedUpsertError(input, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		EventSnapshotRepoUpsert,
		"op", operationUpsert,
		"phase", "commit",
		"node_id", normalized.NodeID,
	)
	return nil
}

var errSnapshotConflict = errors.New("snapshot observation is stale or conflicting")

func upsertFailurePhase(callbackEntered bool, callbackPhase string, callbackErr error, callbackCompleted bool) string {
	if !callbackEntered {
		return "begin"
	}
	if callbackErr != nil {
		return callbackPhase
	}
	if callbackCompleted {
		return "commit"
	}
	return callbackPhase
}
