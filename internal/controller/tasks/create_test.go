package tasks

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/app"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
)

func TestTaskCreatorCreatesQueuedTaskOnceAndReturnsRepositoryEntity(t *testing.T) {
	ctx := context.WithValue(context.Background(), taskCreateContextKey("request"), "value")
	nodeID := "node-1"
	payload := json.RawMessage(` {"opaque":"payload","n":1} `)
	persisted := contracttask.Task{
		ID:        "stored-task-id",
		Kind:      "stored-kind",
		NodeID:    &nodeID,
		Payload:   json.RawMessage(`{"stored":true}`),
		Status:    contracttask.StatusQueued,
		Phase:     "stored-phase",
		Progress:  37,
		CreatedAt: time.Date(2026, time.September, 6, 1, 2, 3, 4, time.UTC),
		UpdatedAt: time.Date(2026, time.September, 6, 1, 3, 3, 4, time.UTC),
	}
	repository := &recordingTaskCreatorRepository{created: persisted}
	generatorCalls := 0
	creator := newTaskCreator(repository, func() (string, error) {
		generatorCalls++
		return "generated-task-id", nil
	})

	got, err := creator.CreateTask(ctx, "probe", &nodeID, payload)
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}
	if !reflect.DeepEqual(got, persisted) {
		t.Fatalf("CreateTask() = %#v, want exact repository entity %#v", got, persisted)
	}
	if generatorCalls != 1 || repository.calls != 1 {
		t.Fatalf("generator/repository calls = %d/%d, want 1/1", generatorCalls, repository.calls)
	}
	if repository.ctx != ctx {
		t.Fatalf("repository context = %p, want exact caller context %p", repository.ctx, ctx)
	}
	wantInput := contracttask.Task{
		ID:      "generated-task-id",
		Kind:    "probe",
		NodeID:  &nodeID,
		Payload: payload,
		Status:  contracttask.StatusQueued,
	}
	if !reflect.DeepEqual(repository.input, wantInput) {
		t.Fatalf("repository input = %#v, want %#v", repository.input, wantInput)
	}
}

func TestTaskCreatorAllowsNilNodeIDAndPreservesPayload(t *testing.T) {
	payload := json.RawMessage(` {"opaque":"nil-node"} `)
	repository := &recordingTaskCreatorRepository{}
	creator := newTaskCreator(repository, func() (string, error) {
		return "generated-task-id", nil
	})

	got, err := creator.CreateTask(context.Background(), "probe", nil, payload)
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}
	if !reflect.DeepEqual(got, contracttask.Task{}) {
		t.Fatalf("CreateTask() = %#v, want fake repository zero result", got)
	}
	if repository.calls != 1 || repository.input.NodeID != nil || !bytes.Equal(repository.input.Payload, payload) {
		t.Fatalf("repository calls/node/payload = %d/%v/%q, want 1/nil/%q", repository.calls, repository.input.NodeID, repository.input.Payload, payload)
	}
}

func TestTaskCreatorLogsOnlyOpaqueTaskIdentity(t *testing.T) {
	payload := json.RawMessage(`{"secret":"opaque-task-payload"}`)
	repository := &recordingTaskCreatorRepository{created: contracttask.Task{
		ID:      "opaque-stored-task",
		Kind:    "stored-secret-kind",
		Payload: payload,
		Status:  contracttask.StatusQueued,
	}}
	creator := newTaskCreator(repository, func() (string, error) {
		return "opaque-generated-task", nil
	})

	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })

	if _, err := creator.CreateTask(context.Background(), "request-secret-kind", nil, payload); err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}
	if !strings.Contains(output.String(), EventTaskCreate) || !strings.Contains(output.String(), "opaque-stored-task") {
		t.Fatalf("success log = %q, want event and opaque task ID", output.String())
	}
	for _, forbidden := range []string{string(payload), "request-secret-kind", "stored-secret-kind"} {
		if strings.Contains(output.String(), forbidden) {
			t.Fatalf("success log exposed %q: %s", forbidden, output.String())
		}
	}
}

func TestTaskCreatorValidatesBeforeIDOrRepository(t *testing.T) {
	validPayload := json.RawMessage(`{"opaque":"payload"}`)
	validNodeID := "node-1"
	cases := []struct {
		name      string
		ctx       context.Context
		kind      string
		nodeID    *string
		payload   json.RawMessage
		phase     string
		wantCause error
		forbidden string
	}{
		{name: "nil context", kind: "probe", nodeID: &validNodeID, payload: validPayload, phase: "context"},
		{name: "canceled context", ctx: canceledTaskCreateContext(), kind: "probe", nodeID: &validNodeID, payload: validPayload, phase: "context", wantCause: context.Canceled},
		{name: "empty kind", ctx: context.Background(), nodeID: &validNodeID, payload: validPayload, phase: "kind"},
		{name: "blank kind", ctx: context.Background(), kind: " \t", nodeID: &validNodeID, payload: validPayload, phase: "kind"},
		{name: "leading kind whitespace", ctx: context.Background(), kind: " probe", nodeID: &validNodeID, payload: validPayload, phase: "kind"},
		{name: "trailing kind whitespace", ctx: context.Background(), kind: "probe ", nodeID: &validNodeID, payload: validPayload, phase: "kind"},
		{name: "empty node ID", ctx: context.Background(), kind: "probe", nodeID: stringPointer(""), payload: validPayload, phase: "node_id"},
		{name: "blank node ID", ctx: context.Background(), kind: "probe", nodeID: stringPointer(" \t"), payload: validPayload, phase: "node_id"},
		{name: "nil payload", ctx: context.Background(), kind: "probe", nodeID: &validNodeID, phase: "payload"},
		{name: "invalid payload", ctx: context.Background(), kind: "probe", nodeID: &validNodeID, payload: json.RawMessage(`{"opaque":`), phase: "payload", forbidden: `{"opaque":`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			generatorCalls := 0
			repository := &recordingTaskCreatorRepository{}
			creator := newTaskCreator(repository, func() (string, error) {
				generatorCalls++
				return "should-not-generate", nil
			})

			got, err := creator.CreateTask(tc.ctx, tc.kind, tc.nodeID, tc.payload)
			assertTaskCreateError(t, err, derrors.CodeInvalid, tc.phase)
			if tc.wantCause != nil && !errors.Is(err, tc.wantCause) {
				t.Fatalf("error = %v, want cause %v", err, tc.wantCause)
			}
			if !reflect.DeepEqual(got, contracttask.Task{}) || generatorCalls != 0 || repository.calls != 0 {
				t.Fatalf("result/generator/repository = %#v/%d/%d, want zero/0/0", got, generatorCalls, repository.calls)
			}
			if tc.forbidden != "" && strings.Contains(err.Error(), tc.forbidden) {
				t.Fatalf("error exposed payload %q: %v", tc.forbidden, err)
			}
		})
	}
}

func TestTaskCreatorStopsDependenciesBeforeIDGeneration(t *testing.T) {
	nodeID := "node-1"
	payload := json.RawMessage(`{"opaque":"payload"}`)

	t.Run("nil repository", func(t *testing.T) {
		generatorCalls := 0
		creator := newTaskCreator(nil, func() (string, error) {
			generatorCalls++
			return "should-not-generate", nil
		})

		got, err := creator.CreateTask(context.Background(), "probe", &nodeID, payload)
		assertTaskCreateError(t, err, derrors.CodeUnavailable, "dependencies")
		if !reflect.DeepEqual(got, contracttask.Task{}) || generatorCalls != 0 {
			t.Fatalf("result/generator calls = %#v/%d, want zero/0", got, generatorCalls)
		}
	})

	t.Run("typed nil repository", func(t *testing.T) {
		var typedNil *recordingTaskCreatorRepository
		generatorCalls := 0
		creator := newTaskCreator(typedNil, func() (string, error) {
			generatorCalls++
			return "should-not-generate", nil
		})

		got, err := creator.CreateTask(context.Background(), "probe", &nodeID, payload)
		assertTaskCreateError(t, err, derrors.CodeUnavailable, "dependencies")
		if !reflect.DeepEqual(got, contracttask.Task{}) || generatorCalls != 0 {
			t.Fatalf("result/generator calls = %#v/%d, want zero/0", got, generatorCalls)
		}
	})

	t.Run("missing generator", func(t *testing.T) {
		repository := &recordingTaskCreatorRepository{}
		creator := newTaskCreator(repository, nil)

		got, err := creator.CreateTask(context.Background(), "probe", &nodeID, payload)
		assertTaskCreateError(t, err, derrors.CodeUnavailable, "dependencies")
		if !reflect.DeepEqual(got, contracttask.Task{}) || repository.calls != 0 {
			t.Fatalf("result/repository calls = %#v/%d, want zero/0", got, repository.calls)
		}
	})

	t.Run("nil creator", func(t *testing.T) {
		var creator *TaskCreator
		got, err := creator.CreateTask(context.Background(), "probe", &nodeID, payload)
		assertTaskCreateError(t, err, derrors.CodeUnavailable, "dependencies")
		if !reflect.DeepEqual(got, contracttask.Task{}) {
			t.Fatalf("result = %#v, want zero task", got)
		}
	})
}

func TestTaskCreatorPreservesGeneratorAndRepositoryFailuresWithoutRetry(t *testing.T) {
	nodeID := "node-1"
	payload := json.RawMessage(`{"opaque":"payload"}`)

	idCause := errors.New("task ID generator sentinel")
	generatorCalls := 0
	repository := &recordingTaskCreatorRepository{}
	got, err := newTaskCreator(repository, func() (string, error) {
		generatorCalls++
		return "", idCause
	}).CreateTask(context.Background(), "probe", &nodeID, payload)
	if !reflect.DeepEqual(got, contracttask.Task{}) || !errors.Is(err, idCause) || generatorCalls != 1 || repository.calls != 0 {
		t.Fatalf("generator failure result/error/calls = %#v/%v/%d/%d, want zero/preserved-cause/1/0", got, err, generatorCalls, repository.calls)
	}

	repositoryCause := errors.New("task repository sentinel")
	repository = &recordingTaskCreatorRepository{err: repositoryCause}
	got, err = newTaskCreator(repository, func() (string, error) {
		return "generated-task-id", nil
	}).CreateTask(context.Background(), "probe", &nodeID, payload)
	if !reflect.DeepEqual(got, contracttask.Task{}) || !errors.Is(err, repositoryCause) || repository.calls != 1 {
		t.Fatalf("repository failure result/error/calls = %#v/%v/%d, want zero/preserved-cause/1", got, err, repository.calls)
	}

	conflict := derrors.New(derrors.CodeConflict, "task already exists")
	repository = &recordingTaskCreatorRepository{err: conflict}
	got, err = newTaskCreator(repository, func() (string, error) {
		return "generated-task-id", nil
	}).CreateTask(context.Background(), "probe", &nodeID, payload)
	if !reflect.DeepEqual(got, contracttask.Task{}) || !errors.Is(err, conflict) || repository.calls != 1 {
		t.Fatalf("conflict result/error/calls = %#v/%v/%d, want zero/preserved-cause/1", got, err, repository.calls)
	}
}

func TestTaskCreatorPreservesCausesWithoutExposingOpaquePayload(t *testing.T) {
	nodeID := "node-1"
	payload := json.RawMessage(`{"secret":"opaque-task-payload"}`)

	generatorCause := errors.New("generator failed with " + string(payload))
	got, err := newTaskCreator(&recordingTaskCreatorRepository{}, func() (string, error) {
		return "", generatorCause
	}).CreateTask(context.Background(), "probe", &nodeID, payload)
	if !reflect.DeepEqual(got, contracttask.Task{}) || !errors.Is(err, generatorCause) {
		t.Fatalf("generator result/error = %#v/%v, want zero and preserved cause", got, err)
	}
	if strings.Contains(err.Error(), string(payload)) {
		t.Fatalf("generator error exposed payload: %v", err)
	}

	repositoryCause := errors.New("repository failed with " + string(payload))
	got, err = newTaskCreator(&recordingTaskCreatorRepository{err: repositoryCause}, func() (string, error) {
		return "generated-task-id", nil
	}).CreateTask(context.Background(), "probe", &nodeID, payload)
	if !reflect.DeepEqual(got, contracttask.Task{}) || !errors.Is(err, repositoryCause) {
		t.Fatalf("repository result/error = %#v/%v, want zero and preserved cause", got, err)
	}
	if strings.Contains(err.Error(), string(payload)) {
		t.Fatalf("repository error exposed payload: %v", err)
	}
}

func TestTaskCreatorPersistsThroughRealSQLiteProvider(t *testing.T) {
	ctx := context.Background()
	db, path := openTaskCreatorDB(t, ctx)
	nodeID := "node-integration"
	payload := json.RawMessage(` {"opaque":"payload","array":[1,true,null]} `)

	created, err := NewTaskCreator(storetasks.NewRepository(db, storecore.NewTransactor(db))).CreateTask(ctx, "probe", &nodeID, payload)
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}
	if created.ID == "" || created.Kind != "probe" || created.NodeID == nil || *created.NodeID != nodeID ||
		!bytes.Equal(created.Payload, payload) || created.Status != contracttask.StatusQueued || created.Phase != "" || created.Progress != 0 {
		t.Fatalf("created task = %#v, want queued task with opaque fields", created)
	}
	if created.CreatedAt.IsZero() || !created.CreatedAt.Equal(created.UpdatedAt) || created.CreatedAt.Location() != time.UTC {
		t.Fatalf("created timestamps = %s/%s, want one UTC timestamp", created.CreatedAt, created.UpdatedAt)
	}

	var (
		storedID, storedKind, storedNodeID, storedPayload, storedStatus, storedPhase string
		storedProgress                                                               int
	)
	if err := db.QueryRowContext(ctx, `
SELECT id, kind, node_id, payload, status, phase, progress
FROM tasks WHERE id = ?`, created.ID).Scan(
		&storedID, &storedKind, &storedNodeID, &storedPayload, &storedStatus, &storedPhase, &storedProgress,
	); err != nil {
		t.Fatalf("observe persisted task: %v", err)
	}
	if storedID != created.ID || storedKind != "probe" || storedNodeID != nodeID || storedPayload != string(payload) ||
		storedStatus != string(contracttask.StatusQueued) || storedPhase != "" || storedProgress != 0 {
		t.Fatalf("stored task = (%q, %q, %q, %q, %q, %q, %d), want service input", storedID, storedKind, storedNodeID, storedPayload, storedStatus, storedPhase, storedProgress)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close initial database: %v", err)
	}
	reopened, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen database: %v", err)
	}
	defer reopened.Close()
	if _, err := app.RunControllerMigrations(ctx, reopened); err != nil {
		t.Fatalf("rerun migrations: %v", err)
	}
	var reopenedPayload string
	if err := reopened.QueryRowContext(ctx, `SELECT payload FROM tasks WHERE id = ?`, created.ID).Scan(&reopenedPayload); err != nil {
		t.Fatalf("read reopened task: %v", err)
	}
	if reopenedPayload != string(payload) {
		t.Fatalf("reopened payload = %q, want opaque payload %q", reopenedPayload, payload)
	}
}

type recordingTaskCreatorRepository struct {
	ctx     context.Context
	input   contracttask.Task
	created contracttask.Task
	err     error
	calls   int
}

func (r *recordingTaskCreatorRepository) Create(ctx context.Context, input contracttask.Task) (contracttask.Task, error) {
	r.ctx = ctx
	r.input = input
	r.calls++
	if r.err != nil {
		return contracttask.Task{}, r.err
	}
	return r.created, nil
}

func openTaskCreatorDB(t *testing.T, ctx context.Context) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		db.Close()
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	return db, path
}

type taskCreateContextKey string

func canceledTaskCreateContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func stringPointer(value string) *string {
	return &value
}

func assertTaskCreateError(t *testing.T, err error, wantCode derrors.Code, wantPhase string) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", wantCode)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want *DomainError", err)
	}
	if domainErr.Code != wantCode {
		t.Fatalf("domain error code = %q, want %q", domainErr.Code, wantCode)
	}
	for _, pair := range domainErr.Context {
		if pair.Key == "phase" {
			if pair.Value != wantPhase {
				t.Fatalf("domain error phase = %q, want %q", pair.Value, wantPhase)
			}
			return
		}
	}
	t.Fatalf("domain error has no phase, want %q", wantPhase)
}
