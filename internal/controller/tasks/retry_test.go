package tasks_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	controllertasks "github.com/wcyws/xui/internal/controller/tasks"
)

func TestTaskRetrierCopiesFailedTaskInputsAndReturnsCreatedTask(t *testing.T) {
	ctx := context.WithValue(context.Background(), retryContextKey("request"), "value")
	nodeID := "node-retry"
	payload := json.RawMessage(` {"opaque":"retry-payload","array":[1,true,null]} `)
	original := contracttask.Task{
		ID:        "task-failed-original",
		Kind:      "opaque-task-kind",
		NodeID:    &nodeID,
		Payload:   payload,
		Status:    contracttask.StatusFailed,
		Phase:     "handler_failed",
		Progress:  61,
		CreatedAt: time.Date(2026, time.September, 12, 1, 2, 3, 4, time.UTC),
		UpdatedAt: time.Date(2026, time.September, 12, 1, 3, 3, 4, time.UTC),
	}
	created := contracttask.Task{
		ID:        "task-retry-created",
		Kind:      original.Kind,
		NodeID:    &nodeID,
		Payload:   payload,
		Status:    contracttask.StatusQueued,
		CreatedAt: time.Date(2026, time.September, 12, 1, 4, 3, 4, time.UTC),
		UpdatedAt: time.Date(2026, time.September, 12, 1, 4, 3, 4, time.UTC),
	}
	getter := &recordingRetryGetter{value: original}
	creator := &recordingRetryCreator{value: created}

	got, err := controllertasks.NewTaskRetrier(getter, creator).RetryTask(ctx, original.ID)
	if err != nil {
		t.Fatalf("RetryTask() error = %v", err)
	}
	if !reflect.DeepEqual(got, created) {
		t.Fatalf("RetryTask() = %#v, want complete created task %#v", got, created)
	}
	if getter.calls != 1 || getter.ctx != ctx || getter.id != original.ID {
		t.Fatalf("Get call = %d/%p/%q, want 1/%p/%q", getter.calls, getter.ctx, getter.id, ctx, original.ID)
	}
	if creator.calls != 1 || creator.ctx != ctx || creator.kind != original.Kind {
		t.Fatalf("Create call = %d/%p/%q, want 1/%p/%q", creator.calls, creator.ctx, creator.kind, ctx, original.Kind)
	}
	if !reflect.DeepEqual(creator.nodeID, original.NodeID) {
		t.Fatalf("Create node ID = %#v, want %#v", creator.nodeID, original.NodeID)
	}
	if !bytes.Equal(creator.payload, payload) {
		t.Fatalf("Create payload = %q, want exact opaque payload %q", creator.payload, payload)
	}
}

func TestTaskRetrierPreservesNilNodeAndOpaquePayload(t *testing.T) {
	payload := json.RawMessage(` {"opaque":"nil-node","nested":{"value":true}} `)
	original := contracttask.Task{
		ID:      "task-failed-nil-node",
		Kind:    "probe",
		Payload: payload,
		Status:  contracttask.StatusFailed,
	}
	getter := &recordingRetryGetter{value: original}
	creator := &recordingRetryCreator{}

	if _, err := controllertasks.NewTaskRetrier(getter, creator).RetryTask(context.Background(), original.ID); err != nil {
		t.Fatalf("RetryTask() error = %v", err)
	}
	if creator.calls != 1 || creator.nodeID != nil || !bytes.Equal(creator.payload, payload) {
		t.Fatalf("Create call/node/payload = %d/%#v/%q, want 1/nil/%q", creator.calls, creator.nodeID, creator.payload, payload)
	}
}

func TestTaskRetrierRejectsNonFailedTaskWithoutCreate(t *testing.T) {
	payload := json.RawMessage(`{"opaque":"must-not-be-retried"}`)
	for _, status := range []contracttask.Status{
		contracttask.StatusQueued,
		contracttask.StatusRunning,
		contracttask.StatusSuccess,
	} {
		t.Run(string(status), func(t *testing.T) {
			getter := &recordingRetryGetter{value: contracttask.Task{
				ID:      "task-" + string(status),
				Kind:    "probe",
				Payload: payload,
				Status:  status,
			}}
			creator := &recordingRetryCreator{}

			got, err := controllertasks.NewTaskRetrier(getter, creator).RetryTask(context.Background(), getter.value.ID)
			if !reflect.DeepEqual(got, contracttask.Task{}) {
				t.Fatalf("RetryTask() = %#v, want zero task", got)
			}
			if err == nil || !errors.Is(err, derrors.ErrConflict) {
				t.Fatalf("RetryTask() error = %v, want typed conflict", err)
			}
			if code, ok := derrors.CodeOf(err); !ok || code != derrors.CodeConflict {
				t.Fatalf("RetryTask() error code = %q/%v, want %q/true", code, ok, derrors.CodeConflict)
			}
			if strings.Contains(err.Error(), string(payload)) {
				t.Fatalf("RetryTask() conflict exposed payload: %v", err)
			}
			if creator.calls != 0 {
				t.Fatalf("Create calls = %d, want 0", creator.calls)
			}
		})
	}
}

func TestTaskRetrierPreservesGetAndCreateCauses(t *testing.T) {
	getCause := errors.New("retry get sentinel")
	getter := &recordingRetryGetter{err: getCause}
	creator := &recordingRetryCreator{}
	got, err := controllertasks.NewTaskRetrier(getter, creator).RetryTask(context.Background(), "task-get-failure")
	if !reflect.DeepEqual(got, contracttask.Task{}) || err != getCause {
		t.Fatalf("Get failure result/error = %#v/%v, want zero/exact cause", got, err)
	}
	if getter.calls != 1 || creator.calls != 0 {
		t.Fatalf("Get/Create calls = %d/%d, want 1/0", getter.calls, creator.calls)
	}

	createCause := errors.New("retry create sentinel")
	getter = &recordingRetryGetter{value: contracttask.Task{
		ID:      "task-create-failure",
		Kind:    "probe",
		Payload: json.RawMessage(`{"opaque":"create-failure"}`),
		Status:  contracttask.StatusFailed,
	}}
	creator = &recordingRetryCreator{err: createCause}
	got, err = controllertasks.NewTaskRetrier(getter, creator).RetryTask(context.Background(), getter.value.ID)
	if !reflect.DeepEqual(got, contracttask.Task{}) || err != createCause {
		t.Fatalf("Create failure result/error = %#v/%v, want zero/exact cause", got, err)
	}
	if getter.calls != 1 || creator.calls != 1 {
		t.Fatalf("Get/Create calls = %d/%d, want 1/1", getter.calls, creator.calls)
	}
}

type recordingRetryGetter struct {
	value contracttask.Task
	err   error
	calls int
	ctx   context.Context
	id    string
}

func (g *recordingRetryGetter) Get(ctx context.Context, taskID string) (contracttask.Task, error) {
	g.calls++
	g.ctx = ctx
	g.id = taskID
	if g.err != nil {
		return contracttask.Task{}, g.err
	}
	return g.value, nil
}

type recordingRetryCreator struct {
	value   contracttask.Task
	err     error
	calls   int
	ctx     context.Context
	kind    string
	nodeID  *string
	payload json.RawMessage
}

func (c *recordingRetryCreator) CreateTask(ctx context.Context, kind string, nodeID *string, payload json.RawMessage) (contracttask.Task, error) {
	c.calls++
	c.ctx = ctx
	c.kind = kind
	c.nodeID = nodeID
	c.payload = payload
	if c.err != nil {
		return contracttask.Task{}, c.err
	}
	return c.value, nil
}

type retryContextKey string

var _ controllertasks.TaskGetter = (*recordingRetryGetter)(nil)
var _ controllertasks.TaskCreatorService = (*recordingRetryCreator)(nil)
