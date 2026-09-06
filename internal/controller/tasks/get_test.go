package tasks_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	controllertasks "github.com/wcyws/xui/internal/controller/tasks"
)

func TestTaskReaderGetTaskPassesExactInputsAndReturnsCompleteTask(t *testing.T) {
	ctx := context.WithValue(context.Background(), taskGetContextKey("request"), "value")
	nodeID := "node-task-reader"
	payload := json.RawMessage(` {"opaque":"task-payload","array":[1,true,null]} `)
	want := contracttask.Task{
		ID:        "task-reader-exact",
		Kind:      "opaque-task-kind",
		NodeID:    &nodeID,
		Payload:   payload,
		Status:    contracttask.StatusSuccess,
		Phase:     "finished",
		Progress:  73,
		CreatedAt: time.Date(2026, time.September, 6, 1, 2, 3, 4, time.UTC),
		UpdatedAt: time.Date(2026, time.September, 6, 1, 3, 3, 4, time.UTC),
	}
	getter := &recordingTaskGetter{value: want}

	previousLogger := slog.Default()
	var logs bytes.Buffer
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	got, err := controllertasks.NewTaskReader(getter).GetTask(ctx, want.ID)
	if err != nil {
		t.Fatalf("GetTask() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetTask() = %#v, want %#v", got, want)
	}
	if getter.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", getter.calls)
	}
	if getter.ctx != ctx {
		t.Fatalf("provider context = %p, want exact caller context %p", getter.ctx, ctx)
	}
	if getter.id != want.ID {
		t.Fatalf("provider ID = %q, want exact ID %q", getter.id, want.ID)
	}

	logText := logs.String()
	if strings.Count(logText, "msg="+controllertasks.EventTaskGet) != 1 {
		t.Fatalf("TASK_GET log count = %d, want 1: %q", strings.Count(logText, "msg="+controllertasks.EventTaskGet), logText)
	}
	for _, expected := range []string{
		"op=tasks.TaskReader.GetTask",
		"phase=returned",
		"task_id=" + want.ID,
	} {
		if !strings.Contains(logText, expected) {
			t.Fatalf("TASK_GET log = %q, want %q", logText, expected)
		}
	}
	for _, forbidden := range []string{string(payload), want.Kind} {
		if strings.Contains(logText, forbidden) {
			t.Fatalf("TASK_GET log exposes %q: %q", forbidden, logText)
		}
	}
}

func TestTaskReaderGetTaskReturnsZeroAndProviderErrorsUnchanged(t *testing.T) {
	providerCause := errors.New("task provider failure")
	notFound := derrors.New(derrors.CodeNotFound, "task was not found")
	cases := []struct {
		name string
		err  error
		ctx  context.Context
	}{
		{name: "provider", err: providerCause, ctx: context.Background()},
		{name: "typed_not_found", err: notFound, ctx: context.Background()},
		{name: "cancellation", err: context.Canceled, ctx: canceledTaskGetContext()},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			getter := &recordingTaskGetter{
				value: contracttask.Task{ID: "must-not-escape"},
				err:   tc.err,
			}
			got, err := controllertasks.NewTaskReader(getter).GetTask(tc.ctx, "task-reader-error")
			if err != tc.err {
				t.Fatalf("GetTask() error = %p, want exact provider error %p", err, tc.err)
			}
			if !reflect.DeepEqual(got, contracttask.Task{}) {
				t.Fatalf("GetTask() = %#v, want zero task on error", got)
			}
			if getter.calls != 1 || getter.ctx != tc.ctx || getter.id != "task-reader-error" {
				t.Fatalf("provider call = count %d/context %p/ID %q, want 1/%p/%q", getter.calls, getter.ctx, getter.id, tc.ctx, "task-reader-error")
			}
			if tc.name == "typed_not_found" && !errors.Is(err, derrors.ErrNotFound) {
				t.Fatalf("not-found error = %v, want recognizable not-found", err)
			}
		})
	}
}

type recordingTaskGetter struct {
	value contracttask.Task
	err   error
	calls int
	ctx   context.Context
	id    string
}

func (g *recordingTaskGetter) Get(ctx context.Context, taskID string) (contracttask.Task, error) {
	g.calls++
	g.ctx = ctx
	g.id = taskID
	if g.err != nil {
		return g.value, g.err
	}
	return g.value, nil
}

type taskGetContextKey string

func canceledTaskGetContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

var _ controllertasks.TaskGetter = (*recordingTaskGetter)(nil)
