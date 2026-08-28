// Package trafficpolicy owns the Node-local current traffic policy state.
package trafficpolicy

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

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
	// corrupt stored policy.
	CodeCurrentTrafficPolicyInvalid derrors.Code = "node.traffic_policy_invalid"

	replaceOperation = "trafficpolicy.Repository.ReplaceCurrentTrafficPolicy"
	readOperation    = "trafficpolicy.Repository.CurrentTrafficCollectionPolicy"
)

const replaceCurrentTrafficPolicySQL = `
INSERT INTO current_traffic_policy (singleton_id, node_usage_mode, policy_json)
VALUES (1, ?, ?)
ON CONFLICT(singleton_id) DO UPDATE SET
	 node_usage_mode = excluded.node_usage_mode,
	 policy_json = excluded.policy_json`

// TrafficCollectionPolicyProvider is the typed full-policy read seam for Node
// traffic collectors.
type TrafficCollectionPolicyProvider interface {
	CurrentTrafficCollectionPolicy(context.Context) (contractpolicy.TrafficCollectionPolicy, error)
}

// NodeUsageModeProvider is retained as a compatibility seam for existing
// mode-only callers. Its implementation reads the same full policy row.
type NodeUsageModeProvider interface {
	CurrentNodeUsageMode(context.Context) (contractpolicy.NodeUsageMode, error)
}

// Repository binds a caller-owned, already-open and migrated Node state DB.
// It does not open, migrate, configure, or close the database.
type Repository struct {
	db *sql.DB
}

var _ TrafficCollectionPolicyProvider = (*Repository)(nil)
var _ NodeUsageModeProvider = (*Repository)(nil)

// NewRepository binds db without taking ownership of its lifecycle.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// ReplaceCurrentTrafficPolicy validates and atomically replaces the singleton
// current policy with one complete typed document. It does not touch traffic
// counters or cycle usage.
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

	policyJSON, err := json.Marshal(policy)
	if err != nil {
		return replaceFailure("encode", err)
	}
	if _, err := r.db.ExecContext(ctx, replaceCurrentTrafficPolicySQL, policy.NodeUsageMode, policyJSON); err != nil {
		return replaceFailure("write", err)
	}
	return nil
}

// CurrentTrafficCollectionPolicy performs one storage read and returns the
// exact validated typed policy stored in the singleton. Missing, corrupt, and
// invalid state are returned directly without a default or fallback.
func (r *Repository) CurrentTrafficCollectionPolicy(ctx context.Context) (contractpolicy.TrafficCollectionPolicy, error) {
	if r == nil {
		return contractpolicy.TrafficCollectionPolicy{}, readFailure("dependencies", errors.New("traffic policy repository must not be nil"))
	}
	if r.db == nil {
		return contractpolicy.TrafficCollectionPolicy{}, readFailure("dependencies", errors.New("database must not be nil"))
	}

	var rawMode sql.NullString
	var rawPolicy sql.NullString
	err := r.db.QueryRowContext(
		ctx,
		`SELECT node_usage_mode, policy_json FROM `+nodemigrations.CurrentTrafficPolicyTable+` WHERE singleton_id = 1`,
	).Scan(&rawMode, &rawPolicy)
	if errors.Is(err, sql.ErrNoRows) {
		return contractpolicy.TrafficCollectionPolicy{}, derrors.NotFound(
			"current node traffic policy not found",
			readOperation,
			"event", EventCurrentTrafficPolicyRead,
			"phase", "lookup",
		).WithWrap(err)
	}
	if err != nil {
		return contractpolicy.TrafficCollectionPolicy{}, readFailure("read", err)
	}
	if !rawMode.Valid || !rawPolicy.Valid || rawPolicy.String == "" {
		return contractpolicy.TrafficCollectionPolicy{}, invalidPolicyFailure(
			EventCurrentTrafficPolicyRead,
			readOperation,
			"stored_value",
			errors.New("stored current traffic policy is incomplete"),
		)
	}

	var policy contractpolicy.TrafficCollectionPolicy
	if err := json.Unmarshal([]byte(rawPolicy.String), &policy); err != nil {
		return contractpolicy.TrafficCollectionPolicy{}, invalidPolicyFailure(
			EventCurrentTrafficPolicyRead,
			readOperation,
			"decode",
			fmt.Errorf("stored policy JSON: %w", err),
		)
	}
	if err := policy.Validate(); err != nil {
		return contractpolicy.TrafficCollectionPolicy{}, invalidPolicyFailure(
			EventCurrentTrafficPolicyRead,
			readOperation,
			"stored_value",
			err,
		)
	}
	if contractpolicy.NodeUsageMode(rawMode.String) != policy.NodeUsageMode {
		return contractpolicy.TrafficCollectionPolicy{}, invalidPolicyFailure(
			EventCurrentTrafficPolicyRead,
			readOperation,
			"stored_value",
			fmt.Errorf("stored node_usage_mode does not match policy JSON"),
		)
	}
	return policy, nil
}

// CurrentNodeUsageMode returns the mode from the same validated full policy
// returned by CurrentTrafficCollectionPolicy.
func (r *Repository) CurrentNodeUsageMode(ctx context.Context) (contractpolicy.NodeUsageMode, error) {
	policy, err := r.CurrentTrafficCollectionPolicy(ctx)
	if err != nil {
		return "", err
	}
	return policy.NodeUsageMode, nil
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
