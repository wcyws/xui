package tasks

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

func TestTaskRunnerRunsQueuedTaskToSuccess(t *testing.T) {
	ctx := context.WithValue(context.Background(), taskRunContextKey("request"), "value")
	nodeID := "node-1"
	queued := contracttask.Task{
		ID:        "task-success",
		Kind:      "probe",
		NodeID:    &nodeID,
		Payload:   []byte(`{"opaque":"payload"}`),
		Status:    contracttask.StatusQueued,
		Phase:     "prepare",
		Progress:  41,
		CreatedAt: time.Date(2026, time.September, 6, 1, 2, 3, 4, time.UTC),
		UpdatedAt: time.Date(2026, time.September, 6, 1, 3, 3, 4, time.UTC),
	}
	running := queued
	running.Status = contracttask.StatusRunning
	running.UpdatedAt = time.Date(2026, time.September, 6, 1, 4, 3, 4, time.UTC)
	terminal := running
	terminal.Status = contracttask.StatusSuccess
	terminal.UpdatedAt = time.Date(2026, time.September, 6, 1, 5, 3, 4, time.UTC)
	repository := &recordingTaskRunnerRepository{
		got:     queued,
		updates: []contracttask.Task{running, terminal},
	}
	registry := NewHandlerRegistry()
	var handlerContext context.Context
	var handlerTask contracttask.Task
	handlerCalls := 0
	if err := registry.RegisterHandler("probe", func(gotContext context.Context, gotTask contracttask.Task) error {
		handlerCalls++
		handlerContext = gotContext
		handlerTask = gotTask
		return nil
	}); err != nil {
		t.Fatalf("RegisterHandler() error = %v", err)
	}

	got, err := NewTaskRunner(repository, registry).RunTask(ctx, queued.ID)
	if err != nil {
		t.Fatalf("RunTask() error = %v", err)
	}
	if !reflect.DeepEqual(got, terminal) {
		t.Fatalf("RunTask() = %#v, want terminal %#v", got, terminal)
	}
	if repository.getCalls != 2 || len(repository.statusUpdates) != 2 {
		t.Fatalf("Get/status calls = %d/%d, want 2/2", repository.getCalls, len(repository.statusUpdates))
	}
	if handlerCalls != 1 {
		t.Fatalf("handler calls = %d, want 1", handlerCalls)
	}
	if handlerContext != ctx {
		t.Fatalf("handler context = %p, want exact caller context %p", handlerContext, ctx)
	}
	if !reflect.DeepEqual(handlerTask, running) {
		t.Fatalf("handler task = %#v, want persisted running task %#v", handlerTask, running)
	}
	assertTaskRunnerStatusUpdate(t, repository.statusUpdates[0], queued.ID, contracttask.StatusRunning, queued.Phase, queued.Progress)
	assertTaskRunnerStatusUpdate(t, repository.statusUpdates[1], queued.ID, contracttask.StatusSuccess, running.Phase, running.Progress)
}

func TestTaskRunnerPreservesHandlerCauseWhenMarkingFailed(t *testing.T) {
	queued := taskRunnerTask(contracttask.StatusQueued)
	running := queued
	running.Status = contracttask.StatusRunning
	handlerCause := errors.New("handler sentinel")
	failedUpdateCause := errors.New("failed status sentinel")
	repository := &recordingTaskRunnerRepository{
		got:          queued,
		updates:      []contracttask.Task{running},
		updateErrors: []error{nil, failedUpdateCause},
	}
	registry := NewHandlerRegistry()
	if err := registry.RegisterHandler(queued.Kind, func(context.Context, contracttask.Task) error {
		return handlerCause
	}); err != nil {
		t.Fatalf("RegisterHandler() error = %v", err)
	}

	got, err := NewTaskRunner(repository, registry).RunTask(context.Background(), queued.ID)
	if !reflect.DeepEqual(got, contracttask.Task{}) {
		t.Fatalf("RunTask() = %#v, want zero task on handler failure", got)
	}
	if !errors.Is(err, handlerCause) || !errors.Is(err, failedUpdateCause) {
		t.Fatalf("RunTask() error = %v, want handler and persistence causes", err)
	}
	if len(repository.statusUpdates) != 2 {
		t.Fatalf("status update calls = %d, want 2", len(repository.statusUpdates))
	}
	assertTaskRunnerStatusUpdate(t, repository.statusUpdates[0], queued.ID, contracttask.StatusRunning, queued.Phase, queued.Progress)
	assertTaskRunnerStatusUpdate(t, repository.statusUpdates[1], queued.ID, contracttask.StatusFailed, running.Phase, running.Progress)
}

func TestTaskRunnerDoesNotRunHandlerForUnknownKind(t *testing.T) {
	queued := taskRunnerTask(contracttask.StatusQueued)
	queued.Kind = "unknown"
	repository := &recordingTaskRunnerRepository{got: queued}
	registry := NewHandlerRegistry()
	handlerCalls := 0
	if err := registry.RegisterHandler("known", func(context.Context, contracttask.Task) error {
		handlerCalls++
		return nil
	}); err != nil {
		t.Fatalf("RegisterHandler() error = %v", err)
	}

	got, err := NewTaskRunner(repository, registry).RunTask(context.Background(), queued.ID)
	if err == nil || !errors.Is(err, errTaskHandlerNotFound) {
		t.Fatalf("RunTask() error = %v, want unregistered-handler error", err)
	}
	if !reflect.DeepEqual(got, contracttask.Task{}) || repository.getCalls != 1 || len(repository.statusUpdates) != 0 || handlerCalls != 0 {
		t.Fatalf("result/Get/status/handler = %#v/%d/%d/%d, want zero/1/0/0", got, repository.getCalls, len(repository.statusUpdates), handlerCalls)
	}
}

func TestTaskRunnerDoesNotRunNonQueuedTask(t *testing.T) {
	nonQueued := taskRunnerTask(contracttask.StatusRunning)
	repository := &recordingTaskRunnerRepository{got: nonQueued}
	registry := NewHandlerRegistry()
	handlerCalls := 0
	if err := registry.RegisterHandler(nonQueued.Kind, func(context.Context, contracttask.Task) error {
		handlerCalls++
		return nil
	}); err != nil {
		t.Fatalf("RegisterHandler() error = %v", err)
	}

	got, err := NewTaskRunner(repository, registry).RunTask(context.Background(), nonQueued.ID)
	if err == nil || !errors.Is(err, errTaskNotQueued) {
		t.Fatalf("RunTask() error = %v, want non-queued error", err)
	}
	if !reflect.DeepEqual(got, contracttask.Task{}) || repository.getCalls != 1 || len(repository.statusUpdates) != 0 || handlerCalls != 0 {
		t.Fatalf("result/Get/status/handler = %#v/%d/%d/%d, want zero/1/0/0", got, repository.getCalls, len(repository.statusUpdates), handlerCalls)
	}
}

func TestTaskRunnerDoesNotRunHandlerWhenGetFails(t *testing.T) {
	getCause := errors.New("get sentinel")
	repository := &recordingTaskRunnerRepository{getErr: getCause}
	registry := NewHandlerRegistry()
	handlerCalls := 0
	if err := registry.RegisterHandler("probe", func(context.Context, contracttask.Task) error {
		handlerCalls++
		return nil
	}); err != nil {
		t.Fatalf("RegisterHandler() error = %v", err)
	}

	got, err := NewTaskRunner(repository, registry).RunTask(context.Background(), "task-get-failure")
	if err != getCause {
		t.Fatalf("RunTask() error = %v, want exact Get cause %v", err, getCause)
	}
	if !reflect.DeepEqual(got, contracttask.Task{}) || repository.getCalls != 1 || len(repository.statusUpdates) != 0 || handlerCalls != 0 {
		t.Fatalf("result/Get/status/handler = %#v/%d/%d/%d, want zero/1/0/0", got, repository.getCalls, len(repository.statusUpdates), handlerCalls)
	}
}

func TestTaskRunnerDoesNotRunHandlerWhenRunningUpdateFails(t *testing.T) {
	queued := taskRunnerTask(contracttask.StatusQueued)
	runningCause := errors.New("running update sentinel")
	repository := &recordingTaskRunnerRepository{
		got:          queued,
		updateErrors: []error{runningCause},
	}
	registry := NewHandlerRegistry()
	handlerCalls := 0
	if err := registry.RegisterHandler(queued.Kind, func(context.Context, contracttask.Task) error {
		handlerCalls++
		return nil
	}); err != nil {
		t.Fatalf("RegisterHandler() error = %v", err)
	}

	got, err := NewTaskRunner(repository, registry).RunTask(context.Background(), queued.ID)
	if err != runningCause {
		t.Fatalf("RunTask() error = %v, want exact running update cause %v", err, runningCause)
	}
	if !reflect.DeepEqual(got, contracttask.Task{}) || repository.getCalls != 1 || len(repository.statusUpdates) != 1 || handlerCalls != 0 {
		t.Fatalf("result/Get/status/handler = %#v/%d/%d/%d, want zero/1/1/0", got, repository.getCalls, len(repository.statusUpdates), handlerCalls)
	}
	assertTaskRunnerStatusUpdate(t, repository.statusUpdates[0], queued.ID, contracttask.StatusRunning, queued.Phase, queued.Progress)
}

type recordingTaskRunnerRepository struct {
	logs          []contracttask.TaskLog
	got           contracttask.Task
	getErr        error
	getCalls      int
	statusUpdates []taskRunnerStatusUpdate
	updates       []contracttask.Task
	updateErrors  []error
}

func (r *recordingTaskRunnerRepository) SetPhase(context.Context, string, string, int) error {
	return nil
}

func (r *recordingTaskRunnerRepository) AppendLog(_ context.Context, log contracttask.TaskLog) (int64, error) {
	r.logs = append(r.logs, log)
	return int64(len(r.logs)), nil
}

func (r *recordingTaskRunnerRepository) Get(ctx context.Context, taskID string) (contracttask.Task, error) {
	r.getCalls++
	if r.getErr != nil {
		return contracttask.Task{}, r.getErr
	}
	return r.got, nil
}

func (r *recordingTaskRunnerRepository) UpdateStatus(ctx context.Context, taskID string, status contracttask.Status, phase string, progress int) (contracttask.Task, error) {
	r.statusUpdates = append(r.statusUpdates, taskRunnerStatusUpdate{
		ctx:      ctx,
		taskID:   taskID,
		status:   status,
		phase:    phase,
		progress: progress,
	})
	index := len(r.statusUpdates) - 1
	if index < len(r.updateErrors) && r.updateErrors[index] != nil {
		return contracttask.Task{}, r.updateErrors[index]
	}
	if index < len(r.updates) {
		return r.updates[index], nil
	}
	return contracttask.Task{}, nil
}

type taskRunnerStatusUpdate struct {
	ctx      context.Context
	taskID   string
	status   contracttask.Status
	phase    string
	progress int
}

type taskRunContextKey string

func taskRunnerTask(status contracttask.Status) contracttask.Task {
	return contracttask.Task{
		ID:       "task-runner",
		Kind:     "probe",
		Payload:  []byte(`{"opaque":true}`),
		Status:   status,
		Phase:    "execute",
		Progress: 73,
	}
}

func assertTaskRunnerStatusUpdate(t *testing.T, got taskRunnerStatusUpdate, taskID string, status contracttask.Status, phase string, progress int) {
	t.Helper()
	if got.taskID != taskID || got.status != status || got.phase != phase || got.progress != progress {
		t.Fatalf("status update = %#v, want task_id/status/phase/progress = %q/%q/%q/%d", got, taskID, status, phase, progress)
	}
}
