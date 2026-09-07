package dashboard_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

func TestRecentTaskReaderGetRecentTasksKeepsShortProviderList(t *testing.T) {
	items := []contracttask.Task{{
		ID:      "task-only",
		Kind:    "opaque-kind",
		Payload: json.RawMessage(`{"opaque":"short"}`),
		Status:  contracttask.StatusQueued,
		Phase:   "queued",
	}}
	provider := &recordingRecentTaskProvider{items: items}
	reader := controllerdashboard.NewRecentTaskReader(controllertasks.NewTaskLister(provider))

	got, err := reader.GetRecentTasks(context.Background(), 3)
	if err != nil {
		t.Fatalf("GetRecentTasks() error = %v", err)
	}
	if !reflect.DeepEqual(got, items) {
		t.Fatalf("GetRecentTasks() = %#v, want short provider list %#v", got, items)
	}
}

func TestRecentTaskReaderGetRecentTasksPreservesItemsAndErrorIdentity(t *testing.T) {
	cause := errors.New("task list provider cause")
	providerErr := fmt.Errorf("task list provider failed: %w", cause)
	items := []contracttask.Task{
		{ID: "task-error-newest", Payload: json.RawMessage(`{"opaque":"newest"}`)},
		{ID: "task-error-older", Payload: json.RawMessage(`{"opaque":"older"}`)},
	}
	provider := &recordingRecentTaskProvider{items: items, err: providerErr}
	reader := controllerdashboard.NewRecentTaskReader(controllertasks.NewTaskLister(provider))

	got, err := reader.GetRecentTasks(context.Background(), 1)
	if !reflect.DeepEqual(got, items) {
		t.Fatalf("GetRecentTasks() result = %#v, want exact provider items %#v", got, items)
	}
	if len(got) != len(items) {
		t.Fatalf("GetRecentTasks() returned %d items with error, want %d", len(got), len(items))
	}
	if &got[0] != &items[0] {
		t.Fatalf("GetRecentTasks() result does not retain provider slice backing storage")
	}
	if err != providerErr {
		t.Fatalf("GetRecentTasks() error = %p, want exact provider error %p", err, providerErr)
	}
	if !errors.Is(err, cause) {
		t.Fatalf("GetRecentTasks() error = %v, want original cause %v", err, cause)
	}
}

type recordingRecentTaskProvider struct {
	items  []contracttask.Task
	err    error
	calls  int
	ctx    context.Context
	filter contracttask.TaskFilter
}

func (p *recordingRecentTaskProvider) List(ctx context.Context, filter contracttask.TaskFilter) ([]contracttask.Task, error) {
	p.calls++
	p.ctx = ctx
	p.filter = filter
	return p.items, p.err
}

type taskListContextKey string

var _ controllertasks.TaskListProvider = (*recordingRecentTaskProvider)(nil)
