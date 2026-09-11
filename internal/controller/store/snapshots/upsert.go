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
WHERE id = ?`
	insertSnapshotSQL = `
INSERT INTO node_snapshots
    (node_id, state, observed_at)
VALUES (?, ?, ?)`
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
	if r == nil || r.db == nil || isNilLike(r.tx) {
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
	})
	if err != nil {
		if callbackPhase == "node_lookup" && errors.Is(callbackErr, sql.ErrNoRows) {
			return notFoundUpsertError(input, err)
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
