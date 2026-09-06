package tasks_test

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
	"modernc.org/sqlite"
)

func TestRepositoryCreatePersistsTaskAfterReopen(t *testing.T) {
	db, path := openTaskDB(t)

	nodeID := "node-1"
	input := contracttask.Task{
		ID:        "task-1",
		Kind:      "probe",
		NodeID:    &nodeID,
		Payload:   []byte(` {"secret":"payload","n":1} `),
		Status:    contracttask.StatusQueued,
		Phase:     "",
		Progress:  0,
		CreatedAt: time.Unix(7, 8),
		UpdatedAt: time.Unix(9, 10),
	}
	inputBefore := input
	runner := &countingRunner{runner: storecore.NewTransactor(db)}
	created, err := storetasks.NewRepository(db, runner).Create(context.Background(), input)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if runner.calls != 1 {
		t.Fatalf("WithTx calls = %d, want 1", runner.calls)
	}
	if !reflect.DeepEqual(input, inputBefore) {
		t.Fatalf("Create() mutated input: got %#v want %#v", input, inputBefore)
	}
	if created.ID != input.ID || created.Kind != input.Kind || created.NodeID == nil || *created.NodeID != nodeID ||
		!bytes.Equal(created.Payload, input.Payload) || created.Status != contracttask.StatusQueued || created.Phase != "" || created.Progress != 0 {
		t.Fatalf("created task = %#v, want persisted input fields", created)
	}
	if !created.CreatedAt.Equal(created.UpdatedAt) || created.CreatedAt.Location() != time.UTC {
		t.Fatalf("created timestamps = (%s, %s), want same UTC instant", created.CreatedAt, created.UpdatedAt)
	}
	if !created.CreatedAt.After(input.UpdatedAt) {
		t.Fatalf("created timestamp = %s, want repository-owned timestamp", created.CreatedAt)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB: %v", err)
	}
	defer reopened.Close()

	var (
		gotID, gotKind, gotPayload, gotStatus, gotPhase string
		gotNodeID                                       sql.NullString
		gotProgress                                     int
		createdAt, updatedAt                            string
	)
	if err := reopened.QueryRow(`
SELECT id, kind, node_id, payload, status, phase, progress, created_at, updated_at
FROM tasks WHERE id = ?`, input.ID).Scan(
		&gotID, &gotKind, &gotNodeID, &gotPayload, &gotStatus, &gotPhase, &gotProgress, &createdAt, &updatedAt,
	); err != nil {
		t.Fatalf("observe persisted task: %v", err)
	}
	if gotID != input.ID || gotKind != input.Kind || !gotNodeID.Valid || gotNodeID.String != nodeID || gotPayload != string(input.Payload) ||
		gotStatus != string(contracttask.StatusQueued) || gotPhase != "" || gotProgress != 0 {
		t.Fatalf("persisted task = (%q, %q, %#v, %q, %q, %q, %d), want input fields", gotID, gotKind, gotNodeID, gotPayload, gotStatus, gotPhase, gotProgress)
	}
	if createdAt != updatedAt {
		t.Fatalf("persisted timestamps = (%q, %q), want exact equality", createdAt, updatedAt)
	}
	parsed, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		t.Fatalf("parse persisted timestamp %q: %v", createdAt, err)
	}
	if parsed.Location() != time.UTC || !parsed.Equal(created.CreatedAt) {
		t.Fatalf("persisted timestamp = %s, want returned UTC timestamp %s", parsed, created.CreatedAt)
	}
}

func TestRepositoryCreatePersistsControllerWideTaskWithNullNodeID(t *testing.T) {
	db, _ := openTaskDB(t)
	defer db.Close()
	input := validTask()
	input.NodeID = nil
	if _, err := storetasks.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	var nodeID sql.NullString
	if err := db.QueryRow(`SELECT node_id FROM tasks WHERE id = ?`, input.ID).Scan(&nodeID); err != nil {
		t.Fatalf("observe task node_id: %v", err)
	}
	if nodeID.Valid {
		t.Fatalf("node_id = %#v, want SQL NULL", nodeID)
	}
}

func TestRepositoryCreateDuplicateDoesNotOverwriteAndReturnsConflict(t *testing.T) {
	db, _ := openTaskDB(t)
	defer db.Close()
	first := validTask()
	if _, err := storetasks.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), first); err != nil {
		t.Fatalf("first Create() error = %v", err)
	}
	candidate := first
	candidate.Kind = "changed-kind"
	candidate.Payload = []byte(`{"changed":true}`)
	runner := &countingRunner{runner: storecore.NewTransactor(db)}
	created, err := storetasks.NewRepository(db, runner).Create(context.Background(), candidate)
	if !reflect.DeepEqual(created, contracttask.Task{}) {
		t.Fatalf("duplicate result = %#v, want zero task", created)
	}
	assertTaskCodeAndPhase(t, err, derrors.CodeConflict, "insert")
	if runner.calls != 1 {
		t.Fatalf("duplicate WithTx calls = %d, want 1", runner.calls)
	}
	var kind, payload string
	if err := db.QueryRow(`SELECT kind, payload FROM tasks WHERE id = ?`, first.ID).Scan(&kind, &payload); err != nil {
		t.Fatalf("observe original task: %v", err)
	}
	if kind != first.Kind || payload != string(first.Payload) {
		t.Fatalf("original task = (%q, %q), want unchanged (%q, %q)", kind, payload, first.Kind, first.Payload)
	}
}

func TestRepositoryCreateCanBeConsumedByCallerShapedC06CreateTask(t *testing.T) {
	db, _ := openTaskDB(t)
	defer db.Close()
	runner := &countingRunner{runner: storecore.NewTransactor(db)}
	caller := callerShapedC06Consumer{
		repository: storetasks.NewRepository(db, runner),
		taskID:     "task-from-c06",
	}
	nodeID := "node-c06"
	payload := json.RawMessage(`{"caller":"c06","opaque":"payload"}`)

	created, err := caller.CreateTask(context.Background(), "probe", &nodeID, payload)
	if err != nil {
		t.Fatalf("caller-shaped CreateTask() error = %v", err)
	}
	if runner.calls != 1 {
		t.Fatalf("repository WithTx calls = %d, want 1", runner.calls)
	}
	if created.ID != caller.taskID || created.Kind != "probe" || created.NodeID == nil || *created.NodeID != nodeID ||
		!bytes.Equal(created.Payload, payload) || created.Status != contracttask.StatusQueued || created.Phase != "" || created.Progress != 0 {
		t.Fatalf("caller-shaped CreateTask() result = %#v, want persisted queued task", created)
	}
}

func TestRepositoryCreateRejectsInvalidInputsBeforeTransaction(t *testing.T) {
	db, _ := openTaskDB(t)
	defer db.Close()
	runner := &countingRunner{runner: storecore.NewTransactor(db)}
	repo := storetasks.NewRepository(db, runner)
	base := validTask()
	cases := []struct {
		name   string
		mutate func(*contracttask.Task)
	}{
		{name: "empty_id", mutate: func(input *contracttask.Task) { input.ID = "" }},
		{name: "empty_kind", mutate: func(input *contracttask.Task) { input.Kind = "" }},
		{name: "invalid_payload", mutate: func(input *contracttask.Task) { input.Payload = []byte(`{"invalid"`) }},
		{name: "invalid_status", mutate: func(input *contracttask.Task) { input.Status = "running" }},
		{name: "invalid_phase", mutate: func(input *contracttask.Task) { input.Phase = "probe" }},
		{name: "invalid_progress", mutate: func(input *contracttask.Task) { input.Progress = 1 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := base
			tc.mutate(&input)
			created, err := repo.Create(context.Background(), input)
			if !reflect.DeepEqual(created, contracttask.Task{}) {
				t.Fatalf("Create() result = %#v, want zero task", created)
			}
			assertTaskCodeAndPhase(t, err, derrors.CodeInvalid, "entity")
			if strings.Contains(err.Error(), string(input.Payload)) {
				t.Fatalf("Create() error exposes payload: %v", err)
			}
		})
	}
	if runner.calls != 0 {
		t.Fatalf("invalid input WithTx calls = %d, want 0", runner.calls)
	}
}

func TestRepositoryCreateRejectsMissingContextAndDependencies(t *testing.T) {
	db, _ := openTaskDB(t)
	defer db.Close()
	input := validTask()
	typedNilRunner := (*countingRunner)(nil)
	var typedNil storetasks.TxRunner = typedNilRunner
	canceled := canceledContext()
	cases := []struct {
		name      string
		ctx       context.Context
		repo      *storetasks.Repository
		wantCode  derrors.Code
		wantPhase string
		wantCause error
	}{
		{name: "nil_context", repo: storetasks.NewRepository(db, &countingRunner{runner: storecore.NewTransactor(db)}), wantCode: derrors.CodeInvalid, wantPhase: "context"},
		{name: "canceled_context", ctx: canceled, repo: storetasks.NewRepository(db, &countingRunner{runner: storecore.NewTransactor(db)}), wantCode: derrors.CodeInvalid, wantPhase: "context", wantCause: context.Canceled},
		{name: "nil_repository", ctx: context.Background(), repo: nil, wantCode: derrors.CodeUnavailable, wantPhase: "dependencies"},
		{name: "nil_db", ctx: context.Background(), repo: storetasks.NewRepository(nil, &countingRunner{runner: storecore.NewTransactor(db)}), wantCode: derrors.CodeUnavailable, wantPhase: "dependencies"},
		{name: "nil_runner", ctx: context.Background(), repo: storetasks.NewRepository(db, nil), wantCode: derrors.CodeUnavailable, wantPhase: "dependencies"},
		{name: "typed_nil_runner", ctx: context.Background(), repo: storetasks.NewRepository(db, typedNil), wantCode: derrors.CodeUnavailable, wantPhase: "dependencies"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			created, err := tc.repo.Create(tc.ctx, input)
			if !reflect.DeepEqual(created, contracttask.Task{}) {
				t.Fatalf("Create() result = %#v, want zero task", created)
			}
			assertTaskCodeAndPhase(t, err, tc.wantCode, tc.wantPhase)
			if tc.wantCause != nil && !errors.Is(err, tc.wantCause) {
				t.Fatalf("Create() error = %v, want cause %v", err, tc.wantCause)
			}
		})
	}
}

func TestRepositoryCreateFailurePreservesCauseAndNoPartialRow(t *testing.T) {
	db := openControllerDBOnly(t)
	defer db.Close()
	input := validTask()

	created, err := storetasks.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input)
	if !reflect.DeepEqual(created, contracttask.Task{}) {
		t.Fatalf("Create() result = %#v, want zero task", created)
	}
	assertTaskCodeAndPhase(t, err, storetasks.CodeTaskRepoCreateFailed, "insert")
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) || sqliteErr == nil {
		t.Fatalf("Create() error = %T %v, want concrete sqlite cause", err, err)
	}
	if strings.Contains(err.Error(), string(input.Payload)) {
		t.Fatalf("Create() error exposes payload: %v", err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'tasks'`).Scan(&count); err != nil {
		t.Fatalf("observe tasks table: %v", err)
	}
	if count != 0 {
		t.Fatalf("tasks table count = %d, want 0", count)
	}
}

func TestRepositoryCreateTransactionFailuresPreserveCauseAndNoPartialRow(t *testing.T) {
	cases := []struct {
		name      string
		mode      string
		wantPhase string
	}{
		{name: "begin", mode: "begin", wantPhase: "begin"},
		{name: "commit", mode: "commit", wantPhase: "commit"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := openTaskDB(t)
			defer db.Close()
			cause := errors.New(tc.name + " failure")
			runner := &failureRunner{db: db, mode: tc.mode, cause: cause}
			input := validTask()
			input.ID = "task-failure-" + tc.name

			created, err := storetasks.NewRepository(db, runner).Create(context.Background(), input)
			if !reflect.DeepEqual(created, contracttask.Task{}) {
				t.Fatalf("Create() result = %#v, want zero task", created)
			}
			assertTaskCodeAndPhase(t, err, storetasks.CodeTaskRepoCreateFailed, tc.wantPhase)
			if !errors.Is(err, cause) {
				t.Fatalf("Create() error = %v, want cause %v", err, cause)
			}
			if runner.calls != 1 {
				t.Fatalf("WithTx calls = %d, want 1", runner.calls)
			}
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE id = ?`, input.ID).Scan(&count); err != nil {
				t.Fatalf("observe failed task: %v", err)
			}
			if count != 0 {
				t.Fatalf("failed task count = %d, want 0", count)
			}
		})
	}
}

func TestRepositoryCreateLogsOnlySafeTaskIdentity(t *testing.T) {
	db, _ := openTaskDB(t)
	defer db.Close()
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })

	input := validTask()
	if _, err := storetasks.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if !strings.Contains(output.String(), storetasks.EventTaskRepoCreate) || !strings.Contains(output.String(), "task_id="+input.ID) {
		t.Fatalf("log = %q, want task event and opaque ID", output.String())
	}
	if strings.Contains(output.String(), string(input.Payload)) || strings.Contains(output.String(), input.Kind) {
		t.Fatalf("log exposes task payload or kind: %q", output.String())
	}
}

type countingRunner struct {
	runner *storecore.Transactor
	calls  int
}

func (r *countingRunner) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	r.calls++
	return r.runner.WithTx(ctx, fn)
}

type failureRunner struct {
	db    *sql.DB
	mode  string
	cause error
	calls int
}

type callerShapedC06Consumer struct {
	repository interface {
		Create(context.Context, contracttask.Task) (contracttask.Task, error)
	}
	taskID string
}

func (c callerShapedC06Consumer) CreateTask(ctx context.Context, kind string, nodeID *string, payload json.RawMessage) (contracttask.Task, error) {
	return c.repository.Create(ctx, contracttask.Task{
		ID:      c.taskID,
		Kind:    kind,
		NodeID:  nodeID,
		Payload: payload,
		Status:  contracttask.StatusQueued,
	})
}

func (r *failureRunner) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	r.calls++
	if r.mode == "begin" {
		return r.cause
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if r.mode == "commit" {
		_ = tx.Rollback()
		return r.cause
	}
	return tx.Commit()
}

func validTask() contracttask.Task {
	return contracttask.Task{
		ID:      "task-valid",
		Kind:    "probe",
		Payload: []byte(`{"secret":"payload"}`),
		Status:  contracttask.StatusQueued,
	}
}

func canceledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func openTaskDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		_ = db.Close()
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	return db, path
}

func openControllerDBOnly(t *testing.T) *sql.DB {
	t.Helper()
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	return db
}

func assertTaskCodeAndPhase(t *testing.T, err error, wantCode derrors.Code, wantPhase string) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", wantCode)
	}
	if code, ok := derrors.CodeOf(err); !ok || code != wantCode {
		t.Fatalf("error code = %q (ok=%v), want %q; error=%v", code, ok, wantCode, err)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want DomainError with phase %q", err, wantPhase)
	}
	for _, pair := range domainErr.Context {
		if pair.Key == "event" && pair.Value != storetasks.EventTaskRepoCreate {
			t.Fatalf("event = %q, want %q", pair.Value, storetasks.EventTaskRepoCreate)
		}
		if pair.Key == "phase" {
			if pair.Value != wantPhase {
				t.Fatalf("phase = %q, want %q", pair.Value, wantPhase)
			}
			return
		}
	}
	t.Fatalf("error context has no phase, want %q", wantPhase)
}
