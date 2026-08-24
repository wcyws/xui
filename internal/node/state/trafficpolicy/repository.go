// Package trafficpolicy owns the Node-local current traffic policy state.
package trafficpolicy

import (
	"context"
	"database/sql"
	"errors"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contractpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	nodemigrations "github.com/wcyws/xui/migrations/node/traffic"
)

const (
	// EventCurrentTrafficPolicyReplace identifies the current policy write
	// operation in Node state diagnostics.
	EventCurrentTrafficPolicyReplace = "TRAFFIC_POLICY_REPLACE"
	// EventCurrentTrafficPolicyRead identifies the current policy read
	// operation in Node state diagnostics.
	EventCurrentTrafficPolicyRead = "TRAFFIC_POLICY_READ"

	// CodeCurrentTrafficPolicyReplaceFailed identifies a failed current policy
	// replacement while preserving the underlying cause.
	CodeCurrentTrafficPolicyReplaceFailed derrors.Code = "node.traffic_policy_replace_failed"
	// CodeCurrentTrafficPolicyReadFailed identifies a failed current policy
	// read while preserving the underlying cause.
	CodeCurrentTrafficPolicyReadFailed derrors.Code = "node.traffic_policy_read_failed"
	// CodeCurrentTrafficPolicyInvalid identifies an invalid policy input or a
	// corrupt stored mode.
	CodeCurrentTrafficPolicyInvalid derrors.Code = "node.traffic_policy_invalid"

	replaceOperation = "trafficpolicy.Repository.ReplaceCurrentTrafficPolicy"
	readOperation    = "trafficpolicy.Repository.CurrentNodeUsageMode"
)

const replaceCurrentTrafficPolicySQL = `
INSERT INTO current_traffic_policy (singleton_id, node_usage_mode)
VALUES (1, ?)
ON CONFLICT(singleton_id) DO UPDATE SET
	 node_usage_mode = excluded.node_usage_mode`

// NodeUsageModeProvider is the stable read seam for Node traffic collectors.
type NodeUsageModeProvider interface {
	CurrentNodeUsageMode(context.Context) (contractpolicy.NodeUsageMode, error)
}

// Repository binds a caller-owned, already-open and migrated Node state DB.
// It does not open, migrate, configure, or close the database.
type Repository struct {
	db *sql.DB
}

var _ NodeUsageModeProvider = (*Repository)(nil)

// NewRepository binds db without taking ownership of its lifecycle.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// ReplaceCurrentTrafficPolicy atomically inserts or replaces the singleton
// current policy row with the validated typed policy document.
func (r *Repository) ReplaceCurrentTrafficPolicy(ctx context.Context, policy contractpolicy.TrafficPolicyDocument) error {
	if r == nil {
		return replaceFailure("dependencies", errors.New("traffic policy repository must not be nil"))
	}
	if r.db == nil {
		return replaceFailure("dependencies", errors.New("database must not be nil"))
	}
	if err := policy.Validate(); err != nil {
		return invalidPolicyFailure(EventCurrentTrafficPolicyReplace, replaceOperation, "validation", err)
	}

	if _, err := r.db.ExecContext(ctx, replaceCurrentTrafficPolicySQL, policy.NodeUsageMode); err != nil {
		return replaceFailure("write", err)
	}
	return nil
}

// CurrentNodeUsageMode returns the validated mode stored in the singleton
// current policy row. Missing, corrupt, and database failures are returned
// directly as distinct structured errors.
func (r *Repository) CurrentNodeUsageMode(ctx context.Context) (contractpolicy.NodeUsageMode, error) {
	if r == nil {
		return "", readFailure("dependencies", errors.New("traffic policy repository must not be nil"))
	}
	if r.db == nil {
		return "", readFailure("dependencies", errors.New("database must not be nil"))
	}

	var rawMode string
	err := r.db.QueryRowContext(
		ctx,
		`SELECT node_usage_mode FROM `+nodemigrations.CurrentTrafficPolicyTable+` WHERE singleton_id = 1`,
	).Scan(&rawMode)
	if errors.Is(err, sql.ErrNoRows) {
		return "", derrors.NotFound(
			"current node traffic policy not found",
			readOperation,
			"event", EventCurrentTrafficPolicyRead,
			"phase", "lookup",
		).WithWrap(err)
	}
	if err != nil {
		return "", readFailure("read", err)
	}

	mode := contractpolicy.NodeUsageMode(rawMode)
	if !mode.Valid() {
		return "", invalidPolicyFailure(
			EventCurrentTrafficPolicyRead,
			readOperation,
			"stored_value",
			&storedModeError{value: rawMode},
		)
	}
	return mode, nil
}

func replaceFailure(phase string, cause error) error {
	return derrors.New(CodeCurrentTrafficPolicyReplaceFailed, "current traffic policy replacement failed").
		WithOp(replaceOperation).
		WithContext("event", EventCurrentTrafficPolicyReplace, "phase", phase).
		WithWrap(cause)
}

func readFailure(phase string, cause error) error {
	return derrors.New(CodeCurrentTrafficPolicyReadFailed, "current traffic policy read failed").
		WithOp(readOperation).
		WithContext("event", EventCurrentTrafficPolicyRead, "phase", phase).
		WithWrap(cause)
}

func invalidPolicyFailure(event, operation, phase string, cause error) error {
	return derrors.New(CodeCurrentTrafficPolicyInvalid, "current traffic policy is invalid").
		WithOp(operation).
		WithContext("event", event, "phase", phase).
		WithWrap(cause)
}

type storedModeError struct {
	value string
}

func (e *storedModeError) Error() string {
	return "stored node_usage_mode is invalid: " + e.value
}
