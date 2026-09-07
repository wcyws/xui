package tasks_test

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	controllertasks "github.com/wcyws/xui/internal/controller/tasks"
)

func TestTaskListerListTasksForwardsExactInputsAndReturnsProviderItems(t *testing.T) {
	ctx := context.WithValue(context.Background(), taskListContextKey("request"), "value")
	nodeID := "node-list"
	want := []contracttask.Task{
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
			Status:    contracttask.StatusSuccess,
			Phase:     "done",
			Progress:  100,
			CreatedAt: time.Date(2026, time.September, 6, 1, 2, 3, 4, time.UTC),
			UpdatedAt: time.Date(2026, time.September, 6, 1, 3, 3, 4, time.UTC),
		},
	}
	filter := contracttask.TaskFilter{
		NodeID: "node-filter",
		Kind:   "kind-filter",
		Status: contracttask.StatusSuccess,
	}
	provider := &recordingTaskListProvider{items: want}

	got, err := controllertasks.NewTaskLister(provider).ListTasks(ctx, filter)
	if err != nil {
		t.Fatalf("ListTasks() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ListTasks() = %#v, want exact provider items %#v", got, want)
	}
	if provider.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", provider.calls)
	}
	if provider.ctx != ctx {
		t.Fatalf("provider context = %p, want exact caller context %p", provider.ctx, ctx)
	}
	if !reflect.DeepEqual(provider.filter, filter) {
		t.Fatalf("provider filter = %#v, want exact filter %#v", provider.filter, filter)
	}
}

type recordingTaskListProvider struct {
	items  []contracttask.Task
	err    error
	calls  int
	ctx    context.Context
	filter contracttask.TaskFilter
}

func (p *recordingTaskListProvider) List(ctx context.Context, filter contracttask.TaskFilter) ([]contracttask.Task, error) {
	p.calls++
	p.ctx = ctx
	p.filter = filter
	if p.err != nil {
		return nil, p.err
	}
	return p.items, nil
}

type taskListContextKey string

var _ controllertasks.TaskListProvider = (*recordingTaskListProvider)(nil)
