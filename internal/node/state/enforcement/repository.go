// Package enforcement stores Node-local reports of completed enforcement actions.
package enforcement

import (
	"database/sql"
	"errors"
	"log/slog"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/state/counters"
)

const (
	EventEnforcementRepoGet                      = "ENFORCEMENT_REPO_GET"
	CodeEnforcementRepoGetFailed    derrors.Code = "node.enforcement_repo_get_failed"
	operationGet                                 = "enforcement.EnforcementRepo.Get"
	EventEnforcementRepoUpsert                   = "ENFORCEMENT_REPO_UPSERT"
	CodeEnforcementRepoUpsertFailed derrors.Code = "node.enforcement_repo_upsert_failed"
	operationUpsert                              = "enforcement.EnforcementRepo.Upsert"
)

// EnforcementState is a caller-reported result of an already completed action.
type EnforcementState struct {
	Scope   counters.TrafficScope
	Allowed bool
	Reason  string
}

// EnforcementRepo binds a caller-owned, already-open and migrated Node state DB.
type EnforcementRepo struct {
	db *sql.DB
}

// NewEnforcementRepo binds db without taking ownership of its lifecycle.
func NewEnforcementRepo(db *sql.DB) *EnforcementRepo {
	return &EnforcementRepo{db: db}
}

const getSQL = `
SELECT scope_type, scope_id, allowed, reason
FROM enforcement_states
WHERE scope_type = ? AND scope_id = ?`

// Get reads the last caller-reported result for the exact scope.
// A persisted report does not attest to the current Core state.
func (r *EnforcementRepo) Get(scope counters.TrafficScope) (EnforcementState, error) {
	if r == nil {
		return EnforcementState{}, getFailure(scope, "dependencies", errors.New("enforcement repository must not be nil"))
	}
	if r.db == nil {
		return EnforcementState{}, getFailure(scope, "dependencies", errors.New("database must not be nil"))
	}

	var state EnforcementState
	err := r.db.QueryRow(getSQL, scope.Type, scope.ID).Scan(
		&state.Scope.Type,
		&state.Scope.ID,
		&state.Allowed,
		&state.Reason,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return EnforcementState{}, getNotFound(scope, err)
	}
	if err != nil {
		return EnforcementState{}, getFailure(scope, "read", err)
	}

	slog.Debug(EventEnforcementRepoGet, "op", operationGet, "scope_type", scope.Type, "scope_id", scope.ID)
	return state, nil
}

const upsertSQL = `
INSERT INTO enforcement_states (scope_type, scope_id, allowed, reason)
VALUES (?, ?, ?, ?)
ON CONFLICT(scope_type, scope_id) DO UPDATE SET
    allowed = excluded.allowed,
    reason = excluded.reason`

// Upsert commits the caller's last reported result for the exact scope.
func (r *EnforcementRepo) Upsert(state EnforcementState) error {
	if r == nil {
		return upsertFailure(state.Scope, "dependencies", errors.New("enforcement repository must not be nil"))
	}
	if r.db == nil {
		return upsertFailure(state.Scope, "dependencies", errors.New("database must not be nil"))
	}
	return upsertEnforcement(r.db, state)
}

// UpsertTx joins the caller's successful same-Node deployment commit.
func (r *EnforcementRepo) UpsertTx(tx *sql.Tx, state EnforcementState) error {
	return upsertEnforcement(tx, state)
}

func upsertEnforcement(db interface {
	Exec(string, ...any) (sql.Result, error)
}, state EnforcementState) error {
	if _, err := db.Exec(upsertSQL, state.Scope.Type, state.Scope.ID, state.Allowed, state.Reason); err != nil {
		return upsertFailure(state.Scope, "write", err)
	}
	slog.Debug(EventEnforcementRepoUpsert, "op", operationUpsert, "scope_type", state.Scope.Type, "scope_id", state.Scope.ID)
	return nil
}

func upsertFailure(scope counters.TrafficScope, phase string, cause error) error {
	return derrors.New(CodeEnforcementRepoUpsertFailed, "enforcement state upsert failed").
		WithOp(operationUpsert).
		WithContext(
			"event", EventEnforcementRepoUpsert,
			"phase", phase,
			"scope_type", scope.Type,
			"scope_id", scope.ID,
		).
		WithWrap(cause)
}

func getNotFound(scope counters.TrafficScope, cause error) error {
	return derrors.NotFound(
		"enforcement state not found",
		operationGet,
		"event", EventEnforcementRepoGet,
		"phase", "lookup",
		"scope_type", scope.Type,
		"scope_id", scope.ID,
	).WithWrap(cause)
}

func getFailure(scope counters.TrafficScope, phase string, cause error) error {
	return derrors.New(CodeEnforcementRepoGetFailed, "enforcement state get failed").
		WithOp(operationGet).
		WithContext(
			"event", EventEnforcementRepoGet,
			"phase", phase,
			"scope_type", scope.Type,
			"scope_id", scope.ID,
		).
		WithWrap(cause)
}
