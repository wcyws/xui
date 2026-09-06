package tasks_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log/slog"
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

func TestRepositoryUpdateStatusPersistsCompleteTaskAfterReopen(t *testing.T) {
	db, path := openTaskDB(t)
	nodeID := "node-update-status"
	input := validTask()
	input.ID = "task-update-status"
	input.Kind = "probe"
	input.NodeID = &nodeID
	input.Payload = []byte(` {"opaque":"payload","n":1} `)

	creator := storetasks.NewRepository(db, storecore.NewTransactor(db))
	created, err := creator.Create(context.Background(), input)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	status := contracttask.Status("custom-state")
	runner := &countingRunner{runner: storecore.NewTransactor(db)}
	got, err := storetasks.NewRepository(db, runner).UpdateStatus(
		context.Background(),
		input.ID,
		status,
		"execute",
		73,
	)
	if err != nil {
		t.Fatalf("UpdateStatus() error = %v", err)
	}
	if runner.calls != 1 {
		t.Fatalf("UpdateStatus() WithTx calls = %d, want 1", runner.calls)
	}
	want := created
	want.Status = status
	want.Phase = "execute"
	want.Progress = 73
	want.UpdatedAt = got.UpdatedAt
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("UpdateStatus() = %#v, want %#v", got, want)
	}
	if got.CreatedAt.Location() != time.UTC || got.UpdatedAt.Location() != time.UTC {
		t.Fatalf("UpdateStatus() timestamps = (%v, %v), want UTC", got.CreatedAt.Location(), got.UpdatedAt.Location())
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("reopen DB: %v", err)
	}
	defer reopened.Close()

	persisted, err := storetasks.NewRepository(reopened, nil).Get(context.Background(), input.ID)
	if err != nil {
		t.Fatalf("Get() after reopen error = %v", err)
	}
	if !reflect.DeepEqual(persisted, got) {
		t.Fatalf("persisted Task after reopen = %#v, want %#v", persisted, got)
	}
}

func TestRepositoryUpdateStatusNotFound(t *testing.T) {
	db, _ := openTaskDB(t)
	defer db.Close()

	runner := &countingRunner{runner: storecore.NewTransactor(db)}
	got, err := storetasks.NewRepository(db, runner).UpdateStatus(
		context.Background(),
		"task-update-status-missing",
		"running",
		"lookup",
		1,
	)
	assertTaskUpdateStatusError(t, err, derrors.CodeNotFound, "lookup", "task-update-status-missing", sql.ErrNoRows)
	if !reflect.DeepEqual(got, contracttask.Task{}) {
		t.Fatalf("missing UpdateStatus() result = %#v, want zero task", got)
	}
	if runner.calls != 1 {
		t.Fatalf("missing UpdateStatus() WithTx calls = %d, want 1", runner.calls)
	}
}

func TestRepositoryUpdateStatusLogsOnlySafeTaskIdentity(t *testing.T) {
	db, _ := openTaskDB(t)
	defer db.Close()

	input := validTask()
	input.ID = "task-update-status-log"
	input.Kind = "private-kind"
	input.Payload = []byte(`{"secret":"private-payload"}`)
	if _, err := storetasks.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	previousLogger := slog.Default()
	var output bytes.Buffer
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	if _, err := storetasks.NewRepository(db, storecore.NewTransactor(db)).UpdateStatus(
		context.Background(), input.ID, "running", "execute", 4,
	); err != nil {
		t.Fatalf("UpdateStatus() error = %v", err)
	}
	logs := output.String()
	if !strings.Contains(logs, storetasks.EventTaskRepoUpdateStatus) || !strings.Contains(logs, "task_id="+input.ID) {
		t.Fatalf("UpdateStatus() log = %q, want task event and opaque ID", logs)
	}
	for _, forbidden := range []string{input.Kind, string(input.Payload)} {
		if strings.Contains(logs, forbidden) {
			t.Fatalf("UpdateStatus() log exposes %q: %q", forbidden, logs)
		}
	}
}

func TestRepositoryUpdateStatusFailuresPreserveCauseAndOriginalTask(t *testing.T) {
	for _, tc := range []struct {
		name      string
		mode      string
		cause     error
		wantPhase string
	}{
		{name: "begin", mode: "begin", cause: errors.New("forced update-status begin failure"), wantPhase: "begin"},
		{name: "commit", mode: "commit", cause: errors.New("forced update-status commit failure"), wantPhase: "commit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := openTaskDB(t)
			defer db.Close()

			input := validTask()
			input.ID = "task-update-status-failure-" + tc.name
			created, err := storetasks.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input)
			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}

			runner := &failureRunner{db: db, mode: tc.mode, cause: tc.cause}
			got, err := storetasks.NewRepository(db, runner).UpdateStatus(
				context.Background(),
				input.ID,
				"replacement",
				"execute",
				2,
			)
			assertTaskUpdateStatusError(t, err, storetasks.CodeTaskRepoUpdateStatusFailed, tc.wantPhase, input.ID, tc.cause)
			if !reflect.DeepEqual(got, contracttask.Task{}) {
				t.Fatalf("%s failure result = %#v, want zero task", tc.name, got)
			}
			if runner.calls != 1 {
				t.Fatalf("%s failure WithTx calls = %d, want 1", tc.name, runner.calls)
			}

			preserved, err := storetasks.NewRepository(db, nil).Get(context.Background(), input.ID)
			if err != nil {
				t.Fatalf("Get() after %s failure error = %v", tc.name, err)
			}
			if !reflect.DeepEqual(preserved, created) {
				t.Fatalf("task after %s failure = %#v, want %#v", tc.name, preserved, created)
			}
		})
	}

	t.Run("canceled_context", func(t *testing.T) {
		db, _ := openTaskDB(t)
		defer db.Close()

		input := validTask()
		input.ID = "task-update-status-canceled"
		created, err := storetasks.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input)
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}

		ctx, cancel := context.WithCancel(context.Background())
		runner := &cancelingRunner{db: db, cancel: cancel}
		got, err := storetasks.NewRepository(db, runner).UpdateStatus(
			ctx,
			input.ID,
			"replacement",
			"execute",
			2,
		)
		cancel()
		assertTaskUpdateStatusError(t, err, storetasks.CodeTaskRepoUpdateStatusFailed, "exec", input.ID, context.Canceled)
		if !reflect.DeepEqual(got, contracttask.Task{}) {
			t.Fatalf("canceled UpdateStatus() result = %#v, want zero task", got)
		}
		if runner.calls != 1 {
			t.Fatalf("canceled UpdateStatus() WithTx calls = %d, want 1", runner.calls)
		}

		preserved, err := storetasks.NewRepository(db, nil).Get(context.Background(), input.ID)
		if err != nil {
			t.Fatalf("Get() after canceled UpdateStatus() error = %v", err)
		}
		if !reflect.DeepEqual(preserved, created) {
			t.Fatalf("task after canceled UpdateStatus() = %#v, want %#v", preserved, created)
		}
	})
}

type cancelingRunner struct {
	db     *sql.DB
	cancel context.CancelFunc
	calls  int
}

func (r *cancelingRunner) WithTx(_ context.Context, fn func(*sql.Tx) error) error {
	r.calls++
	tx, err := r.db.BeginTx(context.Background(), nil)
	if err != nil {
		return err
	}
	r.cancel()
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func assertTaskUpdateStatusError(t *testing.T, err error, wantCode derrors.Code, wantPhase, taskID string, cause error) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", wantCode)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want *DomainError", err)
	}
	if domainErr.Code != wantCode {
		t.Fatalf("domain code = %q, want %q", domainErr.Code, wantCode)
	}
	if domainErr.Op != "storetasks.Repository.UpdateStatus" {
		t.Fatalf("domain op = %q, want storetasks.Repository.UpdateStatus", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storetasks.EventTaskRepoUpdateStatus},
		{Key: "phase", Value: wantPhase},
		{Key: "task_id", Value: taskID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if cause != nil && !errors.Is(err, cause) {
		t.Fatalf("error = %v, want cause %v", err, cause)
	}
}
