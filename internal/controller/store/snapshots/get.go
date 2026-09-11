package snapshots

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/wcyws/xui/internal/controller/telemetry"
)

const selectSnapshotSQL = `
SELECT state, observed_at
FROM node_snapshots
WHERE node_id = ?`

const timeFormat = time.RFC3339Nano

// GetLatest reads the exact latest snapshot for one Node.
func (r *Repository) GetLatest(ctx context.Context, nodeID string) (telemetry.NodeSnapshot, error) {
	if ctx == nil {
		return telemetry.NodeSnapshot{}, invalidGetError(nodeID, "context")
	}
	if err := ctx.Err(); err != nil {
		return telemetry.NodeSnapshot{}, failedGetError(nodeID, "context", err)
	}
	if nodeID == "" || strings.TrimSpace(nodeID) != nodeID {
		return telemetry.NodeSnapshot{}, invalidGetError(nodeID, "entity")
	}
	if r == nil || r.db == nil {
		return telemetry.NodeSnapshot{}, unavailableGetError(nodeID)
	}

	var stateRaw, observedAtRaw string
	if err := r.db.QueryRowContext(ctx, selectSnapshotSQL, nodeID).Scan(&stateRaw, &observedAtRaw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return telemetry.NodeSnapshot{}, notFoundGetError(nodeID, err)
		}
		return telemetry.NodeSnapshot{}, failedGetError(nodeID, getFailurePhase(err), err)
	}
	state, err := parseSnapshotState(stateRaw)
	if err != nil {
		return telemetry.NodeSnapshot{}, failedGetError(nodeID, "scan_state", err)
	}
	observedAt, err := parseObservedAt(observedAtRaw)
	if err != nil {
		return telemetry.NodeSnapshot{}, failedGetError(nodeID, "parse_observed_at", err)
	}

	snapshot := telemetry.NodeSnapshot{NodeID: nodeID, State: state, ObservedAt: observedAt}
	slog.DebugContext(
		ctx,
		EventSnapshotRepoGet,
		"op", operationGet,
		"phase", "returned",
		"node_id", nodeID,
	)
	return snapshot, nil
}

func getFailurePhase(cause error) string {
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "context"
	}
	return "query"
}
