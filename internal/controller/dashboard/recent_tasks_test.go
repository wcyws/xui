package dashboard_test

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	controllerdashboard "github.com/wcyws/xui/internal/controller/dashboard"
	controllertasks "github.com/wcyws/xui/internal/controller/tasks"
)

func TestRecentTaskReaderGetRecentTasksReturnsExactLimitInProviderOrder(t *testing.T) {
	ctx := context.WithValue(context.Background(), taskListContextKey("request"), "value")
	nodeID := "node-recent"
	items := []contracttask.Task{
		{
			ID:        "task-newest",
			Kind:      "opaque-newest-kind",
			NodeID:    &nodeID,
			Payload:   json.RawMessage(` {"opaque":"newest","items":[1,true,null]} `),
			Status:    contracttask.StatusSuccess,
			Phase:     "finished",
			Progress:  100,
			CreatedAt: time.Date(2026, time.September, 7, 1, 2, 3, 4, time.UTC),
			UpdatedAt: time.Date(2026, time.September, 7, 1, 3, 3, 4, time.UTC),
		},
		{
			ID:        "task-older",
			Kind:      "opaque-older-kind",
			Payload:   json.RawMessage(`{"opaque":"older"}`),
			Status:    contracttask.StatusFailed,
			Phase:     "done",
			Progress:  7,
			CreatedAt: time.Date(2026, time.September, 6, 1, 2, 3, 4, time.UTC),
			UpdatedAt: time.Date(2026, time.September, 6, 1, 3, 3, 4, time.UTC),
		},
		{
			ID:        "task-oldest",
			Kind:      "opaque-oldest-kind",
			Payload:   json.RawMessage(`null`),
			Status:    contracttask.StatusRunning,
			Phase:     "working",
			Progress:  42,
			CreatedAt: time.Date(2026, time.September, 5, 1, 2, 3, 4, time.UTC),
			UpdatedAt: time.Date(2026, time.September, 5, 1, 3, 3, 4, time.UTC),
		},
	}
	provider := &recordingRecentTaskProvider{items: items}
	reader := controllerdashboard.NewRecentTaskReader(controllertasks.NewTaskLister(provider))

	got, err := reader.GetRecentTasks(ctx, 2)
	if err != nil {
		t.Fatalf("GetRecentTasks() error = %v", err)
	}
	want := items[:2]
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetRecentTasks() = %#v, want %#v", got, want)
	}
	if len(got) != 2 {
		t.Fatalf("GetRecentTasks() returned %d items, want exact limit 2", len(got))
	}
	if provider.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", provider.calls)
	}
	if provider.ctx != ctx {
		t.Fatalf("provider context = %p, want exact caller context %p", provider.ctx, ctx)
	}
	if !reflect.DeepEqual(provider.filter, contracttask.TaskFilter{}) {
		t.Fatalf("provider filter = %#v, want empty filter", provider.filter)
	}
}

type recordingRecentTaskProvider struct {
	items  []contracttask.Task
	calls  int
	ctx    context.Context
	filter contracttask.TaskFilter
}

func (p *recordingRecentTaskProvider) List(ctx context.Context, filter contracttask.TaskFilter) ([]contracttask.Task, error) {
	p.calls++
	p.ctx = ctx
	p.filter = filter
	return p.items, nil
}

type taskListContextKey string

var _ controllertasks.TaskListProvider = (*recordingRecentTaskProvider)(nil)
