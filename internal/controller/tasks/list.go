// Package tasks owns Controller task list services.
package tasks

import (
	"context"
	"log/slog"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

const (
	// EventTaskList identifies the task list service operation. Its diagnostic
	// contains only safe operation metadata and the returned item count.
	EventTaskList = "TASK_LIST"
	operationList = "tasks.TaskLister.ListTasks"
)

// TaskListProvider is the narrow C01-F34 persistence seam consumed by the task
// list service. The provider owns persistence, filtering, ordering, and error
// semantics.
type TaskListProvider interface {
	List(context.Context, contracttask.TaskFilter) ([]contracttask.Task, error)
}

// TaskLister composes the caller-owned task list provider into the task list
// service. It owns no repository, database, filtering, ordering, or task
// lifecycle.
type TaskLister struct {
	provider TaskListProvider
}

// NewTaskLister binds the caller-owned C01-F34 task list provider.
func NewTaskLister(provider TaskListProvider) *TaskLister {
	return &TaskLister{provider: provider}
}

// ListTasks reads complete Tasks through the provider exactly once and returns
// provider results and errors without changing them.
func (l *TaskLister) ListTasks(ctx context.Context, filter contracttask.TaskFilter) ([]contracttask.Task, error) {
	items, err := l.provider.List(ctx, filter)
	if err != nil {
		return items, err
	}

	slog.DebugContext(ctx, EventTaskList, "op", operationList, "phase", "returned", "count", len(items))
	return items, nil
}
