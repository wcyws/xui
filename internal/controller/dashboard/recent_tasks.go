package dashboard

import (
	"context"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

// TaskLister is the C06-F09 task list service seam consumed by the dashboard
// recent-task reader.
type TaskLister interface {
	ListTasks(context.Context, contracttask.TaskFilter) ([]contracttask.Task, error)
}

// RecentTaskReader composes the caller-owned task list service into the
// dashboard recent-task read model. It owns no task filtering or persistence.
type RecentTaskReader struct {
	lister TaskLister
}

// NewRecentTaskReader binds the caller-owned C06-F09 task lister.
func NewRecentTaskReader(lister TaskLister) *RecentTaskReader {
	return &RecentTaskReader{lister: lister}
}

// GetRecentTasks returns the provider-ordered recent tasks up to the caller's
// already-validated limit. Provider items and errors are preserved unchanged.
func (r *RecentTaskReader) GetRecentTasks(ctx context.Context, limit int) ([]contracttask.Task, error) {
	items, err := r.lister.ListTasks(ctx, contracttask.TaskFilter{})
	if err != nil {
		return items, err
	}
	if len(items) > limit {
		return items[:limit], nil
	}
	return items, nil
}
