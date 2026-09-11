// Package snapshots provides the PM09 persisted Node snapshot repository
// seam.
package snapshots

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/telemetry"
)

const (
	// EventSnapshotRepoUpsert identifies the snapshot upsert repository event.
	EventSnapshotRepoUpsert = "SNAPSHOT_REPO_UPSERT"
	// EventSnapshotRepoGet identifies the latest snapshot read repository event.
	EventSnapshotRepoGet = "SNAPSHOT_REPO_GET"
	// CodeSnapshotRepoUpsertFailed identifies snapshot upsert infrastructure
	// failures.
	CodeSnapshotRepoUpsertFailed derrors.Code = "snapshots.repo_upsert_failed"
	// CodeSnapshotRepoGetFailed identifies latest snapshot read infrastructure
	// failures.
	CodeSnapshotRepoGetFailed derrors.Code = "snapshots.repo_get_failed"
	operationUpsert                        = "storesnapshots.Repository.UpsertLatest"
	operationGet                           = "storesnapshots.Repository.GetLatest"
)

// TxRunner is the PM00 transaction seam consumed by the snapshot repository.
// The runner owns begin/commit/rollback policy; the repository owns its SQL
// callback.
type TxRunner interface {
	WithTx(context.Context, func(*sql.Tx) error) error
}

// Repository binds a caller-owned Controller database and transaction runner.
// It does not open, migrate, health-check, or close either dependency.
type Repository struct {
	db *sql.DB
	tx TxRunner
}

// NewRepository binds the caller-owned database and transaction runner.
func NewRepository(db *sql.DB, tx TxRunner) *Repository {
	return &Repository{db: db, tx: tx}
}

func normalizeSnapshot(input telemetry.NodeSnapshot) (telemetry.NodeSnapshot, error) {
	if input.NodeID == "" || strings.TrimSpace(input.NodeID) != input.NodeID {
		return telemetry.NodeSnapshot{}, errors.New("node ID is invalid")
	}
	if !validSnapshotState(input.State) {
		return telemetry.NodeSnapshot{}, errors.New("snapshot state is invalid")
	}
	if input.ObservedAt.IsZero() {
		return telemetry.NodeSnapshot{}, errors.New("snapshot observation time is invalid")
	}
	input.ObservedAt = input.ObservedAt.UTC()
	return input, nil
}

func validSnapshotState(state telemetry.NodeSnapshotState) bool {
	switch state {
	case telemetry.NodeSnapshotStateReady, telemetry.NodeSnapshotStateNotReady, telemetry.NodeSnapshotStateOffline:
		return true
	default:
		return false
	}
}

func isNilTransactionRunner(value TxRunner) bool {
	if value == nil {
		return true
	}
	rv := reflect.ValueOf(value)
	return rv.Kind() == reflect.Pointer && rv.IsNil()
}

func diagnosticError(code derrors.Code, message, operation, event, phase, nodeID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operation).
		WithContext(
			"event", event,
			"phase", phase,
			"node_id", nodeID,
		).
		WithWrap(cause)
}

func invalidUpsertError(snapshot telemetry.NodeSnapshot, phase string) error {
	return diagnosticError(derrors.CodeInvalid, "node snapshot input is invalid", operationUpsert, EventSnapshotRepoUpsert, phase, snapshot.NodeID, nil)
}

func unavailableUpsertError(snapshot telemetry.NodeSnapshot) error {
	return diagnosticError(derrors.CodeUnavailable, "snapshot repository is unavailable", operationUpsert, EventSnapshotRepoUpsert, "dependencies", snapshot.NodeID, nil)
}

func notFoundUpsertError(snapshot telemetry.NodeSnapshot, cause error) error {
	return diagnosticError(derrors.CodeNotFound, "node was not found", operationUpsert, EventSnapshotRepoUpsert, "node_lookup", snapshot.NodeID, cause)
}

func conflictUpsertError(snapshot telemetry.NodeSnapshot, cause error) error {
	return diagnosticError(derrors.CodeConflict, "snapshot observation conflicts with the latest value", operationUpsert, EventSnapshotRepoUpsert, "latest_compare", snapshot.NodeID, cause)
}

func failedUpsertError(snapshot telemetry.NodeSnapshot, phase string, cause error) error {
	return diagnosticError(CodeSnapshotRepoUpsertFailed, "snapshot repository upsert failed", operationUpsert, EventSnapshotRepoUpsert, phase, snapshot.NodeID, cause)
}

func invalidGetError(nodeID, phase string) error {
	return diagnosticError(derrors.CodeInvalid, "snapshot node ID is invalid", operationGet, EventSnapshotRepoGet, phase, nodeID, nil)
}

func unavailableGetError(nodeID string) error {
	return diagnosticError(derrors.CodeUnavailable, "snapshot repository is unavailable", operationGet, EventSnapshotRepoGet, "dependencies", nodeID, nil)
}

func notFoundGetError(nodeID string, cause error) error {
	return diagnosticError(derrors.CodeNotFound, "node snapshot was not found", operationGet, EventSnapshotRepoGet, "lookup", nodeID, cause)
}

func failedGetError(nodeID, phase string, cause error) error {
	return diagnosticError(CodeSnapshotRepoGetFailed, "snapshot repository get failed", operationGet, EventSnapshotRepoGet, phase, nodeID, cause)
}

func parseSnapshotState(raw string) (telemetry.NodeSnapshotState, error) {
	state := telemetry.NodeSnapshotState(raw)
	if !validSnapshotState(state) {
		return "", errors.New("persisted snapshot state is invalid")
	}
	return state, nil
}

func parseObservedAt(raw string) (time.Time, error) {
	observedAt, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return time.Time{}, err
	}
	if observedAt.IsZero() {
		return time.Time{}, errors.New("persisted snapshot observation time is zero")
	}
	return observedAt.UTC(), nil
}
