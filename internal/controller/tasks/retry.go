package tasks

import (
	"context"
	"encoding/json"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

const (
	// EventTaskRetry identifies the task retry decision. Its diagnostics carry
	// only the opaque task ID and status, never the task payload.
	EventTaskRetry     = "TASK_RETRY"
	operationTaskRetry = "tasks.TaskRetrier.RetryTask"
)

// TaskCreatorService is the C06-F01 task creation seam consumed by the retry
// service.
type TaskCreatorService interface {
	CreateTask(context.Context, string, *string, json.RawMessage) (contracttask.Task, error)
}

// TaskRetrier composes the caller-owned task read and create services. It does
// not mutate or execute the original Task.
type TaskRetrier struct {
	getter  TaskGetter
	creator TaskCreatorService
}

// NewTaskRetrier binds the caller-owned task read and create services.
func NewTaskRetrier(getter TaskGetter, creator TaskCreatorService) *TaskRetrier {
	return &TaskRetrier{getter: getter, creator: creator}
}

// RetryTask creates one new queued Task from a failed Task's opaque business
// inputs. Non-failed Tasks remain unchanged and are rejected as conflicts.
func (r *TaskRetrier) RetryTask(ctx context.Context, taskID string) (contracttask.Task, error) {
	original, err := r.getter.Get(ctx, taskID)
	if err != nil {
		return contracttask.Task{}, err
	}
	if original.Status != contracttask.StatusFailed {
		return contracttask.Task{}, derrors.Conflict(
			"task is not failed",
			operationTaskRetry,
			"event", EventTaskRetry,
			"phase", "status",
			"task_id", taskID,
			"status", string(original.Status),
		)
	}

	created, err := r.creator.CreateTask(ctx, original.Kind, original.NodeID, original.Payload)
	if err != nil {
		return contracttask.Task{}, err
	}
	return created, nil
}
