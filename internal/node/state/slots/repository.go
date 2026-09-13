// Package slots owns the Node-local single running configuration repository.
package slots

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/wcyws/xui/internal/contracts/bundle"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	slotmigrations "github.com/wcyws/xui/migrations/node/slots"
)

const (
	// EventRunningConfigGet identifies a running configuration read.
	EventRunningConfigGet = "NODE_RUNNING_CONFIG_GET"
	// EventRunningConfigUpsert identifies a running configuration write.
	EventRunningConfigUpsert = "NODE_RUNNING_CONFIG_UPSERT"

	// CodeRunningConfigGetFailed identifies a failed running configuration read.
	CodeRunningConfigGetFailed derrors.Code = "node.running_config_get_failed"
	// CodeRunningConfigUpsertFailed identifies a failed running configuration
	// write.
	CodeRunningConfigUpsertFailed derrors.Code = "node.running_config_upsert_failed"
	// CodeRunningConfigInvalid identifies invalid input or corrupt stored state.
	CodeRunningConfigInvalid derrors.Code = "node.running_config_invalid"

	runningConfigGetOperation    = "slots.RunningConfigRepo.Get"
	runningConfigUpsertOperation = "slots.RunningConfigRepo.Upsert"
)

// RunningConfigState is the single persisted runtime observation. Source is
// populated only for the migration's unverified historical active metadata;
// confirmed writes clear it.
type RunningConfigState struct {
	SourceRevisionID    string              `json:"sourceRevisionId"`
	RequestedRevisionID string              `json:"requestedRevisionId"`
	RunningRevisionID   string              `json:"runningRevisionId"`
	CoreType            string              `json:"coreType"`
	CoreVersion         string              `json:"coreVersion"`
	BinaryPath          string              `json:"binaryPath"`
	ConfigPath          string              `json:"configPath"`
	RuntimeState        bundle.RuntimeState `json:"runtimeState"`
	Status              bundle.Status       `json:"status"`
}

// RunningConfigRepo binds a caller-owned, already-open and already-migrated
// Node state database. It does not open, migrate, close, or configure it.
type RunningConfigRepo struct {
	db *sql.DB
}

// NewRunningConfigRepo binds db without taking ownership of its lifecycle.
func NewRunningConfigRepo(db *sql.DB) *RunningConfigRepo {
	return &RunningConfigRepo{db: db}
}

const runningConfigSelectSQL = `
SELECT source_revision_id, requested_revision_id, running_revision_id,
       core_type, core_version, binary_path, config_path, runtime_state, status
FROM ` + slotmigrations.RunningConfigTable + `
WHERE singleton_id = 1`

const runningConfigUpsertSQL = `
INSERT INTO ` + slotmigrations.RunningConfigTable + ` (
    singleton_id,
    source_revision_id,
    requested_revision_id,
    running_revision_id,
    core_type,
    core_version,
    binary_path,
    config_path,
    runtime_state,
    status
)
VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(singleton_id) DO UPDATE SET
    source_revision_id = excluded.source_revision_id,
    requested_revision_id = excluded.requested_revision_id,
    running_revision_id = excluded.running_revision_id,
    core_type = excluded.core_type,
    core_version = excluded.core_version,
    binary_path = excluded.binary_path,
    config_path = excluded.config_path,
    runtime_state = excluded.runtime_state,
    status = excluded.status`

// Get returns the one persisted observation. A missing singleton is an empty
// state, not a successful or failed runtime result.
func (r *RunningConfigRepo) Get() (*RunningConfigState, error) {
	if r == nil {
		return nil, runningConfigGetFailure("dependencies", errors.New("running configuration repository must not be nil"))
	}
	if r.db == nil {
		return nil, runningConfigGetFailure("dependencies", errors.New("database must not be nil"))
	}

	state, err := scanRunningConfig(r.db)
	if err != nil {
		return nil, runningConfigGetFailure("read", err)
	}
	return state, nil
}

// Upsert stores the caller's final runtime observation in one transaction. It
// never probes, confirms, applies, or infers a running revision.
func (r *RunningConfigRepo) Upsert(state RunningConfigState) error {
	if r == nil {
		return runningConfigUpsertFailure("dependencies", errors.New("running configuration repository must not be nil"))
	}
	if r.db == nil {
		return runningConfigUpsertFailure("dependencies", errors.New("database must not be nil"))
	}
	if state.RuntimeState == bundle.RuntimeStateApplied {
		state.SourceRevisionID = ""
	}
	if err := validateRunningConfigState(state); err != nil {
		return runningConfigInvalidFailure(EventRunningConfigUpsert, runningConfigUpsertOperation, "validation", err)
	}

	tx, err := r.db.Begin()
	if err != nil {
		return runningConfigUpsertFailure("begin", err)
	}
	rollback := func(cause error) error {
		_ = tx.Rollback()
		return runningConfigUpsertFailure("write", cause)
	}

	current, err := scanRunningConfig(tx)
	if err != nil {
		return rollback(err)
	}
	state, err = prepareRunningConfigUpsert(state, current)
	if err != nil {
		return rollback(err)
	}
	if err := validateStoredRunningConfig(state); err != nil {
		_ = tx.Rollback()
		return runningConfigInvalidFailure(EventRunningConfigUpsert, runningConfigUpsertOperation, "validation", err)
	}
	if _, err := tx.Exec(
		runningConfigUpsertSQL,
		state.SourceRevisionID,
		state.RequestedRevisionID,
		state.RunningRevisionID,
		state.CoreType,
		state.CoreVersion,
		state.BinaryPath,
		state.ConfigPath,
		state.RuntimeState,
		state.Status,
	); err != nil {
		return rollback(err)
	}
	if err := tx.Commit(); err != nil {
		return runningConfigUpsertFailure("commit", err)
	}
	return nil
}

type runningConfigRowQuerier interface {
	QueryRow(string, ...any) *sql.Row
}

func scanRunningConfig(queryer runningConfigRowQuerier) (*RunningConfigState, error) {
	var state RunningConfigState
	err := queryer.QueryRow(runningConfigSelectSQL).Scan(
		&state.SourceRevisionID,
		&state.RequestedRevisionID,
		&state.RunningRevisionID,
		&state.CoreType,
		&state.CoreVersion,
		&state.BinaryPath,
		&state.ConfigPath,
		&state.RuntimeState,
		&state.Status,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := validateStoredRunningConfig(state); err != nil {
		return nil, err
	}
	return &state, nil
}

func prepareRunningConfigUpsert(state RunningConfigState, current *RunningConfigState) (RunningConfigState, error) {
	switch state.RuntimeState {
	case bundle.RuntimeStateApplied:
		state.SourceRevisionID = ""
	case bundle.RuntimeStateUnchanged, bundle.RuntimeStateRestored:
		if current == nil || current.SourceRevisionID != "" || current.RunningRevisionID == "" {
			return RunningConfigState{}, errors.New("failed runtime result requires an existing confirmed running revision")
		}
		if state.RunningRevisionID != current.RunningRevisionID {
			return RunningConfigState{}, errors.New("failed runtime result must retain the existing running revision")
		}
		if state.CoreType != current.CoreType || state.CoreVersion != current.CoreVersion || state.BinaryPath != current.BinaryPath || state.ConfigPath != current.ConfigPath {
			return RunningConfigState{}, errors.New("failed runtime result must retain the existing Core metadata and paths")
		}
		state.SourceRevisionID = ""
	case bundle.RuntimeStateUnavailable, bundle.RuntimeStateUnknown:
		if state.RunningRevisionID != "" {
			return RunningConfigState{}, errors.New("unavailable or unknown runtime result must not carry a running revision")
		}
	default:
		return RunningConfigState{}, fmt.Errorf("unsupported runtime state %q", state.RuntimeState)
	}
	return state, nil
}

func validateRunningConfigState(state RunningConfigState) error {
	switch state.RuntimeState {
	case bundle.RuntimeStateApplied:
		if state.Status != bundle.StatusSucceeded {
			return errors.New("applied runtime state requires succeeded status")
		}
		if state.RequestedRevisionID == "" || state.RunningRevisionID == "" {
			return errors.New("applied runtime state requires requested and running revisions")
		}
		if state.RequestedRevisionID != state.RunningRevisionID {
			return errors.New("applied runtime state requires matching requested and running revisions")
		}
	case bundle.RuntimeStateUnchanged, bundle.RuntimeStateRestored:
		if state.Status != bundle.StatusFailed {
			return errors.New("unchanged or restored runtime state requires failed status")
		}
		if state.RunningRevisionID == "" {
			return errors.New("unchanged or restored runtime state requires a running revision")
		}
	case bundle.RuntimeStateUnavailable, bundle.RuntimeStateUnknown:
		if state.Status == bundle.StatusSucceeded {
			return errors.New("unavailable or unknown runtime state must not be succeeded")
		}
		if state.RunningRevisionID != "" {
			return errors.New("unavailable or unknown runtime state must not carry a running revision")
		}
	default:
		return fmt.Errorf("unsupported runtime state %q", state.RuntimeState)
	}
	if state.SourceRevisionID != "" && (state.RequestedRevisionID != "" || state.RunningRevisionID != "" || state.RuntimeState != bundle.RuntimeStateUnknown || state.Status != "") {
		return errors.New("unverified source state contains confirmed runtime fields")
	}
	if state.Status != "" && state.Status != bundle.StatusPending && state.Status != bundle.StatusRunning && state.Status != bundle.StatusSucceeded && state.Status != bundle.StatusFailed && state.Status != bundle.StatusSkipped {
		return fmt.Errorf("unsupported status %q", state.Status)
	}
	return nil
}

func validateStoredRunningConfig(state RunningConfigState) error {
	return validateRunningConfigState(state)
}

func runningConfigGetFailure(phase string, cause error) error {
	return derrors.New(CodeRunningConfigGetFailed, "running configuration read failed").
		WithOp(runningConfigGetOperation).
		WithContext("event", EventRunningConfigGet, "phase", phase).
		WithWrap(cause)
}

func runningConfigUpsertFailure(phase string, cause error) error {
	return derrors.New(CodeRunningConfigUpsertFailed, "running configuration write failed").
		WithOp(runningConfigUpsertOperation).
		WithContext("event", EventRunningConfigUpsert, "phase", phase).
		WithWrap(cause)
}

func runningConfigInvalidFailure(event, operation, phase string, cause error) error {
	return derrors.New(CodeRunningConfigInvalid, "running configuration is invalid").
		WithOp(operation).
		WithContext("event", event, "phase", phase).
		WithWrap(cause)
}
