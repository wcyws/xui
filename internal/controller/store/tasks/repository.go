// Package tasks provides the Controller task persistence seam.
package tasks

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

const (
	// EventTaskRepoCreate identifies the Task Create repository operation. Only
	// the opaque task ID is emitted with the event.
	EventTaskRepoCreate = "TASK_REPO_CREATE"
	// CodeTaskRepoCreateFailed identifies transaction and persistence failures
	// while creating a task.
	CodeTaskRepoCreateFailed derrors.Code = "tasks.repo_create_failed"
	operationCreate                       = "storetasks.Repository.Create"
)

const insertTaskSQL = `
INSERT INTO tasks
    (id, kind, node_id, payload, status, phase, progress, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO NOTHING`

// TxRunner is the caller-owned transaction seam consumed by the repository.
// The runner owns begin/commit/rollback policy; the repository owns only its
// single SQL callback.
type TxRunner interface {
	WithTx(context.Context, func(*sql.Tx) error) error
}

// Repository binds a caller-owned Controller DB and transaction runner. It
// does not open, migrate, health-check, or close the database.
type Repository struct {
	db *sql.DB
	tx TxRunner
}

// NewRepository binds db and tx. Production callers pass the same db to
// core.NewTransactor and this constructor explicitly.
func NewRepository(db *sql.DB, tx TxRunner) *Repository {
	return &Repository{db: db, tx: tx}
}

// Create inserts one caller-supplied Task using exactly one caller-owned
// transaction. The repository owns the initial timestamps and returns the
// complete persisted record.
func (r *Repository) Create(ctx context.Context, input contracttask.Task) (contracttask.Task, error) {
	if ctx == nil {
		return contracttask.Task{}, invalidCreateError(input, "context", nil)
	}
	if err := ctx.Err(); err != nil {
		return contracttask.Task{}, invalidCreateError(input, "context", err)
	}
	if err := validateTask(input); err != nil {
		return contracttask.Task{}, invalidCreateError(input, "entity", nil)
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return contracttask.Task{}, unavailableCreateError(input)
	}

	now := time.Now().UTC()
	created := input
	created.CreatedAt = now
	created.UpdatedAt = now

	var nodeID any
	if input.NodeID != nil {
		nodeID = *input.NodeID
	}

	callbackEntered := false
	callbackCompleted := false
	var callbackErr error
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		callbackEntered = true
		if tx == nil {
			callbackErr = errors.New("transaction callback received nil transaction")
			return callbackErr
		}

		result, err := tx.ExecContext(
			ctx,
			insertTaskSQL,
			input.ID,
			input.Kind,
			nodeID,
			string(input.Payload),
			input.Status,
			input.Phase,
			input.Progress,
			now.Format(time.RFC3339Nano),
			now.Format(time.RFC3339Nano),
		)
		if err != nil {
			callbackErr = err
			return err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			callbackErr = err
			return err
		}
		if rows == 0 {
			callbackErr = errTaskConflict
			return callbackErr
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(callbackErr, errTaskConflict) {
			return contracttask.Task{}, conflictCreateError(input, err)
		}
		return contracttask.Task{}, failedCreateError(input, createFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return contracttask.Task{}, failedCreateError(input, "transaction", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(ctx, EventTaskRepoCreate, "task_id", input.ID)
	return created, nil
}

func validateTask(input contracttask.Task) error {
	if strings.TrimSpace(input.ID) == "" || strings.TrimSpace(input.Kind) == "" {
		return errors.New("task identity is invalid")
	}
	if !json.Valid(input.Payload) {
		return errors.New("task payload is invalid")
	}
	if input.Status != contracttask.StatusQueued || input.Phase != "" || input.Progress != 0 {
		return errors.New("task initial state is invalid")
	}
	return nil
}

var errTaskConflict = errors.New("task ID already exists")

func isNilLike(value any) bool {
	if value == nil {
		return true
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return rv.IsNil()
	default:
		return false
	}
}

func diagnosticCreateError(code derrors.Code, message, phase string, input contracttask.Task, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationCreate).
		WithContext(
			"event", EventTaskRepoCreate,
			"phase", phase,
			"task_id", input.ID,
		).
		WithWrap(cause)
}

func invalidCreateError(input contracttask.Task, phase string, cause error) error {
	return diagnosticCreateError(derrors.CodeInvalid, "task input is invalid", phase, input, cause)
}

func unavailableCreateError(input contracttask.Task) error {
	return diagnosticCreateError(derrors.CodeUnavailable, "task repository is unavailable", "dependencies", input, nil)
}

func conflictCreateError(input contracttask.Task, cause error) error {
	return diagnosticCreateError(derrors.CodeConflict, "task already exists", "insert", input, cause)
}

func failedCreateError(input contracttask.Task, phase string, cause error) error {
	return diagnosticCreateError(CodeTaskRepoCreateFailed, "task repository create failed", phase, input, cause)
}

func createFailurePhase(callbackEntered bool, callbackErr error, callbackCompleted bool) string {
	if !callbackEntered {
		return "begin"
	}
	if callbackErr != nil {
		return "insert"
	}
	if callbackCompleted {
		return "commit"
	}
	return "transaction"
}
