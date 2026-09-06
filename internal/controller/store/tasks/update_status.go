package tasks

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

const (
	// EventTaskRepoUpdateStatus identifies the Task status update repository
	// operation. Only the opaque task ID is emitted with the event.
	EventTaskRepoUpdateStatus = "TASK_REPO_STATUS"
	// CodeTaskRepoUpdateStatusFailed identifies transaction and persistence
	// failures while updating a task's status fields.
	CodeTaskRepoUpdateStatusFailed derrors.Code = "tasks.repo_update_status_failed"
	operationUpdateStatus                       = "storetasks.Repository.UpdateStatus"
)

const updateTaskStatusSQL = `
UPDATE tasks
SET status = ?, phase = ?, progress = ?, updated_at = ?
WHERE id = ?`

// UpdateStatus updates only the status fields of one existing Task in one
// caller-owned transaction and returns its complete persisted record.
func (r *Repository) UpdateStatus(ctx context.Context, taskID string, status contracttask.Status, phase string, progress int) (contracttask.Task, error) {
	if ctx == nil {
		return contracttask.Task{}, invalidUpdateStatusError(taskID, "context")
	}
	if err := ctx.Err(); err != nil {
		return contracttask.Task{}, failedUpdateStatusError(taskID, "context", err)
	}
	if taskID == "" {
		return contracttask.Task{}, invalidUpdateStatusError(taskID, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return contracttask.Task{}, unavailableUpdateStatusError(taskID)
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	var updated contracttask.Task
	callbackEntered := false
	callbackCompleted := false
	callbackPhase := "callback"
	var callbackErr error
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		callbackEntered = true
		if tx == nil {
			callbackErr = errors.New("transaction callback received nil transaction")
			return callbackErr
		}

		callbackPhase = "exec"
		result, err := tx.ExecContext(ctx, updateTaskStatusSQL, status, phase, progress, now, taskID)
		if err != nil {
			callbackErr = err
			return err
		}

		callbackPhase = "rows_affected"
		rows, err := result.RowsAffected()
		if err != nil {
			callbackErr = err
			return err
		}
		if rows == 0 {
			callbackErr = sql.ErrNoRows
			return sql.ErrNoRows
		}

		callbackPhase = "query"
		var (
			nodeID       sql.NullString
			payload      []byte
			statusRaw    string
			createdAtRaw string
			updatedAtRaw string
		)
		if err := tx.QueryRowContext(ctx, selectTaskGetSQL, taskID).Scan(
			&updated.ID,
			&updated.Kind,
			&nodeID,
			&payload,
			&statusRaw,
			&updated.Phase,
			&updated.Progress,
			&createdAtRaw,
			&updatedAtRaw,
		); err != nil {
			callbackErr = err
			return err
		}

		callbackPhase = "parse_created_at"
		createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
		if err != nil {
			callbackErr = err
			return err
		}
		callbackPhase = "parse_updated_at"
		updatedAt, err := time.Parse(time.RFC3339Nano, updatedAtRaw)
		if err != nil {
			callbackErr = err
			return err
		}

		updated.Status = contracttask.Status(statusRaw)
		updated.Payload = payload
		if nodeID.Valid {
			gotNodeID := nodeID.String
			updated.NodeID = &gotNodeID
		}
		updated.CreatedAt = createdAt.UTC()
		updated.UpdatedAt = updatedAt.UTC()
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if callbackEntered && errors.Is(callbackErr, sql.ErrNoRows) && errors.Is(err, sql.ErrNoRows) {
			return contracttask.Task{}, notFoundUpdateStatusError(taskID, err)
		}
		return contracttask.Task{}, failedUpdateStatusError(taskID, updateStatusFailurePhase(callbackEntered, callbackPhase, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return contracttask.Task{}, failedUpdateStatusError(taskID, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		EventTaskRepoUpdateStatus,
		"op", operationUpdateStatus,
		"phase", "commit",
		"task_id", taskID,
	)
	return updated, nil
}

func updateStatusFailurePhase(callbackEntered bool, callbackPhase string, callbackErr error, callbackCompleted bool) string {
	if !callbackEntered {
		return "begin"
	}
	if callbackErr != nil {
		return callbackPhase
	}
	if callbackCompleted {
		return "commit"
	}
	return "callback"
}

func diagnosticUpdateStatusError(code derrors.Code, message, phase, taskID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationUpdateStatus).
		WithContext(
			"event", EventTaskRepoUpdateStatus,
			"phase", phase,
			"task_id", taskID,
		).
		WithWrap(cause)
}

func invalidUpdateStatusError(taskID, phase string) error {
	return diagnosticUpdateStatusError(derrors.CodeInvalid, "task update status input is invalid", phase, taskID, nil)
}

func unavailableUpdateStatusError(taskID string) error {
	return diagnosticUpdateStatusError(derrors.CodeUnavailable, "task repository is unavailable", "dependencies", taskID, nil)
}

func notFoundUpdateStatusError(taskID string, cause error) error {
	return diagnosticUpdateStatusError(derrors.CodeNotFound, "task was not found", "lookup", taskID, cause)
}

func failedUpdateStatusError(taskID, phase string, cause error) error {
	return diagnosticUpdateStatusError(CodeTaskRepoUpdateStatusFailed, "task repository update status failed", phase, taskID, cause)
}
