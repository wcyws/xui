package tasks_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"strings"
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

func TestTaskListerListTasksReturnsNonNilEmptyProviderResult(t *testing.T) {
	provider := &recordingTaskListProvider{items: make([]contracttask.Task, 0)}

	got, err := controllertasks.NewTaskLister(provider).ListTasks(context.Background(), contracttask.TaskFilter{})
	if err != nil {
		t.Fatalf("ListTasks() error = %v", err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("ListTasks() = %#v, want non-nil empty result", got)
	}
}

func TestTaskListerListTasksPreservesProviderErrorAndCauseIdentity(t *testing.T) {
	cause := errors.New("task list provider cause")
	providerErr := fmt.Errorf("task list provider failed: %w", cause)
	nodeID := "node-error"
	want := []contracttask.Task{{
		ID:        "task-error-result",
		Kind:      "opaque-error-kind",
		NodeID:    &nodeID,
		Payload:   json.RawMessage(`{"opaque":"error-result"}`),
		Status:    contracttask.StatusSuccess,
		Phase:     "finished",
		Progress:  100,
		CreatedAt: time.Date(2026, time.September, 7, 2, 2, 3, 4, time.UTC),
		UpdatedAt: time.Date(2026, time.September, 7, 2, 3, 3, 4, time.UTC),
	}}
	provider := &recordingTaskListProvider{items: want, err: providerErr}

	var output bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	got, err := controllertasks.NewTaskLister(provider).ListTasks(context.Background(), contracttask.TaskFilter{})
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ListTasks() result = %#v, want exact provider slice %#v", got, want)
	}
	if len(got) != 1 || &got[0] != &want[0] {
		t.Fatalf("ListTasks() result does not retain provider slice backing storage")
	}
	if err != providerErr {
		t.Fatalf("ListTasks() error = %p, want exact provider error %p", err, providerErr)
	}
	if !errors.Is(err, cause) {
		t.Fatalf("ListTasks() error = %v, want original cause %v", err, cause)
	}
	if provider.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", provider.calls)
	}
	if strings.Contains(output.String(), "msg="+controllertasks.EventTaskList) {
		t.Fatalf("provider error emitted success diagnostic: %q", output.String())
	}
}

func TestTaskListerListTasksKeepsDomainStatusAndSafeSuccessDiagnostic(t *testing.T) {
	payload := json.RawMessage(`{"secret":"opaque-task-payload"}`)
	provider := &recordingTaskListProvider{items: []contracttask.Task{{
		ID:      "task-safe-log",
		Kind:    "opaque-task-kind",
		Payload: payload,
		Status:  contracttask.StatusSuccess,
	}}}

	var output bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	got, err := controllertasks.NewTaskLister(provider).ListTasks(context.Background(), contracttask.TaskFilter{})
	if err != nil {
		t.Fatalf("ListTasks() error = %v", err)
	}
	if len(got) != 1 || got[0].Status != contracttask.StatusSuccess || !bytes.Equal(got[0].Payload, payload) {
		t.Fatalf("ListTasks() = %#v, want complete success entity with opaque payload", got)
	}

	logText := output.String()
	if strings.Count(logText, "msg="+controllertasks.EventTaskList) != 1 {
		t.Fatalf("TASK_LIST log count = %d, want 1: %q", strings.Count(logText, "msg="+controllertasks.EventTaskList), logText)
	}
	for _, expected := range []string{
		"op=tasks.TaskLister.ListTasks",
		"phase=returned",
		"count=1",
	} {
		if !strings.Contains(logText, expected) {
			t.Fatalf("TASK_LIST log = %q, want %q", logText, expected)
		}
	}
	for _, forbidden := range []string{string(payload), provider.items[0].Kind, "succeeded"} {
		if strings.Contains(logText, forbidden) {
			t.Fatalf("TASK_LIST log exposed %q: %q", forbidden, logText)
		}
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
	return p.items, p.err
}

type taskListContextKey string

var _ controllertasks.TaskListProvider = (*recordingTaskListProvider)(nil)
