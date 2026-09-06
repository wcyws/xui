// Package tasks owns Controller task read services.
package tasks

import (
	"context"
	"log/slog"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

const (
	// EventTaskGet identifies the task read service operation. Its diagnostic
	// contains only the opaque task ID and safe operation metadata.
	EventTaskGet = "TASK_GET"
	operationGet = "tasks.TaskReader.GetTask"
)

// TaskGetter is the narrow C01-F28 persistence seam consumed by the task read
// service. The provider owns persistence and error semantics.
type TaskGetter interface {
	Get(context.Context, string) (contracttask.Task, error)
}

// TaskReader composes the caller-owned task getter into the task read service.
// It owns no repository, database, transaction, cache, or task lifecycle.
type TaskReader struct {
	getter TaskGetter
}

// NewTaskReader binds the caller-owned C01-F28 task getter.
func NewTaskReader(getter TaskGetter) *TaskReader {
	return &TaskReader{getter: getter}
}

// GetTask reads one complete Task through the provider exactly once and
// returns provider errors unchanged.
func (r *TaskReader) GetTask(ctx context.Context, taskID string) (contracttask.Task, error) {
	got, err := r.getter.Get(ctx, taskID)
	if err != nil {
		return contracttask.Task{}, err
	}

	slog.DebugContext(ctx, EventTaskGet, "op", operationGet, "phase", "returned", "task_id", taskID)
	return got, nil
}
