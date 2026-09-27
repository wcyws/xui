package enforcement

import (
	"errors"
	"log/slog"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	EventEnforcementRepoList                   = "ENFORCEMENT_REPO_LIST"
	CodeEnforcementRepoListFailed derrors.Code = "node.enforcement_repo_list_failed"
	operationList                              = "enforcement.EnforcementRepo.List"
)

const listSQL = `
SELECT scope_type, scope_id, allowed, reason
FROM enforcement_states
ORDER BY scope_type ASC, scope_id ASC`

// List reads all last caller-reported results in scope order.
// Persisted reports do not attest to the current Core state.
func (r *EnforcementRepo) List() ([]EnforcementState, error) {
	if r == nil {
		return nil, listFailure("dependencies", errors.New("enforcement repository must not be nil"))
	}
	if r.db == nil {
		return nil, listFailure("dependencies", errors.New("database must not be nil"))
	}

	rows, err := r.db.Query(listSQL)
	if err != nil {
		return nil, listFailure("query", err)
	}
	defer rows.Close()

	states := make([]EnforcementState, 0)
	for rows.Next() {
		var state EnforcementState
		if err := rows.Scan(&state.Scope.Type, &state.Scope.ID, &state.Allowed, &state.Reason); err != nil {
			return nil, listFailure("scan", err)
		}
		states = append(states, state)
	}
	if err := rows.Err(); err != nil {
		return nil, listFailure("rows", err)
	}
	if err := rows.Close(); err != nil {
		return nil, listFailure("close", err)
	}

	slog.Debug(EventEnforcementRepoList, "op", operationList)
	return states, nil
}

func listFailure(phase string, cause error) error {
	return derrors.New(CodeEnforcementRepoListFailed, "enforcement state list failed").
		WithOp(operationList).
		WithContext("event", EventEnforcementRepoList, "phase", phase).
		WithWrap(cause)
}
