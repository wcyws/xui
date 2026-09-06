package tasks

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

const (
	// EventTaskRepoGet identifies the Task Get repository operation. Only the
	// opaque task ID is emitted with the event.
	EventTaskRepoGet = "TASK_REPO_GET"
	// CodeTaskRepoGetFailed identifies query, scan, and timestamp parse
	// failures while reading a task.
	CodeTaskRepoGetFailed derrors.Code = "tasks.repo_get_failed"
	operationGet                       = "storetasks.Repository.Get"
)

const selectTaskGetSQL = `
SELECT id, kind, node_id, payload, status, phase, progress, created_at, updated_at
FROM tasks
WHERE id = ?`

// Get reads one Task by its exact non-empty opaque ID from the caller-owned,
// already-migrated database. It is read-only and does not use the repository
// transaction seam.
func (r *Repository) Get(ctx context.Context, taskID string) (contracttask.Task, error) {
	if ctx == nil {
		return contracttask.Task{}, invalidGetError(taskID, "context")
	}
	if err := ctx.Err(); err != nil {
		return contracttask.Task{}, failedGetError(taskID, "context", err)
	}
	if taskID == "" {
		return contracttask.Task{}, invalidGetError(taskID, "entity")
	}
	if r == nil || r.db == nil {
		return contracttask.Task{}, unavailableGetError(taskID)
	}

	var (
		got                  contracttask.Task
		nodeID               sql.NullString
		payload              []byte
		status, createdAtRaw string
		updatedAtRaw         string
	)
	if err := r.db.QueryRowContext(ctx, selectTaskGetSQL, taskID).Scan(
		&got.ID,
		&got.Kind,
		&nodeID,
		&payload,
		&status,
		&got.Phase,
		&got.Progress,
		&createdAtRaw,
		&updatedAtRaw,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return contracttask.Task{}, notFoundGetError(taskID, err)
		}
		return contracttask.Task{}, failedGetError(taskID, getQueryFailurePhase(err), err)
	}

	createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
	if err != nil {
		return contracttask.Task{}, failedGetError(taskID, "parse_created_at", err)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, updatedAtRaw)
	if err != nil {
		return contracttask.Task{}, failedGetError(taskID, "parse_updated_at", err)
	}

	got.Status = contracttask.Status(status)
	got.Payload = json.RawMessage(payload)
	if nodeID.Valid {
		gotNodeID := nodeID.String
		got.NodeID = &gotNodeID
	}
	got.CreatedAt = createdAt.UTC()
	got.UpdatedAt = updatedAt.UTC()

	slog.DebugContext(
		ctx,
		EventTaskRepoGet,
		"op", operationGet,
		"task_id", taskID,
	)
	return got, nil
}

func getQueryFailurePhase(cause error) string {
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "context"
	}
	return "query"
}

func diagnosticGetError(code derrors.Code, message, phase, taskID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationGet).
		WithContext(
			"event", EventTaskRepoGet,
			"phase", phase,
			"task_id", taskID,
		).
		WithWrap(cause)
}

func invalidGetError(taskID, phase string) error {
	return diagnosticGetError(derrors.CodeInvalid, "task get input is invalid", phase, taskID, nil)
}

func unavailableGetError(taskID string) error {
	return diagnosticGetError(derrors.CodeUnavailable, "task repository is unavailable", "dependencies", taskID, nil)
}

func notFoundGetError(taskID string, cause error) error {
	return diagnosticGetError(derrors.CodeNotFound, "task was not found", "lookup", taskID, cause)
}

func failedGetError(taskID, phase string, cause error) error {
	return diagnosticGetError(CodeTaskRepoGetFailed, "task repository get failed", phase, taskID, cause)
}
