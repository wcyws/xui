package tasks

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

const (
	// EventTaskRepoList identifies the Task list repository operation. The
	// operation does not emit task payloads or kinds.
	EventTaskRepoList = "TASK_REPO_LIST"
	// CodeTaskRepoListFailed identifies query, scan, and timestamp parse
	// failures while reading task history.
	CodeTaskRepoListFailed derrors.Code = "tasks.repo_list_failed"
	operationList                       = "storetasks.Repository.List"
)

const selectTaskListSQL = `
SELECT id, kind, node_id, payload, status, phase, progress, created_at, updated_at
FROM tasks`

// List reads the caller-owned, already-migrated task database without using
// the repository transaction seam.
func (r *Repository) List(ctx context.Context, filter contracttask.TaskFilter) ([]contracttask.Task, error) {
	if ctx == nil {
		return nil, invalidListError("context")
	}
	if err := ctx.Err(); err != nil {
		return nil, failedListError("context", err)
	}
	query, args, err := buildTaskListQuery(filter)
	if err != nil {
		return nil, invalidListError("filter")
	}
	if r == nil || r.db == nil {
		return nil, unavailableListError()
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, failedListError(listQueryFailurePhase(err), err)
	}
	defer rows.Close()

	items := make([]contracttask.Task, 0)
	for rows.Next() {
		var (
			item         contracttask.Task
			nodeID       sql.NullString
			payload      []byte
			status       string
			createdAtRaw string
			updatedAtRaw string
		)
		if err := rows.Scan(
			&item.ID,
			&item.Kind,
			&nodeID,
			&payload,
			&status,
			&item.Phase,
			&item.Progress,
			&createdAtRaw,
			&updatedAtRaw,
		); err != nil {
			return nil, failedListError("scan", err)
		}

		createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
		if err != nil {
			return nil, failedListError("parse_created_at", err)
		}
		updatedAt, err := time.Parse(time.RFC3339Nano, updatedAtRaw)
		if err != nil {
			return nil, failedListError("parse_updated_at", err)
		}

		item.Status = contracttask.Status(status)
		item.Payload = json.RawMessage(append([]byte(nil), payload...))
		if nodeID.Valid {
			gotNodeID := nodeID.String
			item.NodeID = &gotNodeID
		}
		item.CreatedAt = createdAt.UTC()
		item.UpdatedAt = updatedAt.UTC()
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, failedListError(listQueryFailurePhase(err), err)
	}

	slog.DebugContext(ctx, EventTaskRepoList, "op", operationList)
	return items, nil
}

func buildTaskListQuery(filter contracttask.TaskFilter) (string, []any, error) {
	if filter.Status != "" && !isTaskListStatus(filter.Status) {
		return "", nil, derrors.ErrInvalid
	}

	clauses := make([]string, 0, 3)
	args := make([]any, 0, 3)
	if filter.NodeID != "" {
		clauses = append(clauses, "node_id = ?")
		args = append(args, filter.NodeID)
	}
	if filter.Kind != "" {
		clauses = append(clauses, "kind = ?")
		args = append(args, filter.Kind)
	}
	if filter.Status != "" {
		clauses = append(clauses, "status = ?")
		args = append(args, string(filter.Status))
	}

	query := selectTaskListSQL
	if len(clauses) > 0 {
		query += "\nWHERE " + strings.Join(clauses, " AND ")
	}
	query += "\nORDER BY updated_at DESC, id DESC"
	return query, args, nil
}

func isTaskListStatus(status contracttask.Status) bool {
	switch status {
	case contracttask.StatusQueued, contracttask.StatusRunning, contracttask.StatusSuccess, contracttask.StatusFailed:
		return true
	default:
		return false
	}
}

func listQueryFailurePhase(cause error) string {
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "context"
	}
	return "query"
}

func diagnosticListError(code derrors.Code, message, phase string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationList).
		WithContext(
			"event", EventTaskRepoList,
			"phase", phase,
		).
		WithWrap(cause)
}

func invalidListError(phase string) error {
	return diagnosticListError(derrors.CodeInvalid, "task list input is invalid", phase, nil)
}

func unavailableListError() error {
	return diagnosticListError(derrors.CodeUnavailable, "task repository is unavailable", "dependencies", nil)
}

func failedListError(phase string, cause error) error {
	return diagnosticListError(CodeTaskRepoListFailed, "task repository list failed", phase, cause)
}
