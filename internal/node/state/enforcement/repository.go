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

	if _, err := r.db.Exec(upsertSQL, state.Scope.Type, state.Scope.ID, state.Allowed, state.Reason); err != nil {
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
