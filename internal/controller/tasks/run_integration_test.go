package tasks_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/app"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	controllertasks "github.com/wcyws/xui/internal/controller/tasks"
)

func TestTaskRunnerPersistsSuccessThroughRealSQLiteRepository(t *testing.T) {
	ctx := context.Background()
	db := openTaskRunnerDB(t, ctx)
	repository := storetasks.NewRepository(db, storecore.NewTransactor(db))
	payload := json.RawMessage(` {"opaque":"success"} `)
	created, err := repository.Create(ctx, contracttask.Task{
		ID:      "task-run-success",
		Kind:    "probe",
		Payload: payload,
		Status:  contracttask.StatusQueued,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	registry := controllertasks.NewHandlerRegistry()
	var handled contracttask.Task
	if err := registry.RegisterHandler("probe", func(_ context.Context, task contracttask.Task) error {
		handled = task
		return nil
	}); err != nil {
		t.Fatalf("RegisterHandler() error = %v", err)
	}

	got, err := controllertasks.NewTaskRunner(repository, registry).RunTask(ctx, created.ID)
	if err != nil {
		t.Fatalf("RunTask() error = %v", err)
	}
	if got.Status != contracttask.StatusSuccess || got.ID != created.ID || got.Kind != created.Kind || !reflect.DeepEqual(got.Payload, payload) {
		t.Fatalf("terminal task = %#v, want persisted success for %#v", got, created)
	}
	if handled.Status != contracttask.StatusRunning || handled.ID != created.ID || !reflect.DeepEqual(handled.Payload, payload) {
		t.Fatalf("handler task = %#v, want complete running task", handled)
	}
	persisted, err := repository.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Get() after RunTask() error = %v", err)
	}
	if !reflect.DeepEqual(persisted, got) {
		t.Fatalf("persisted terminal task = %#v, want %#v", persisted, got)
	}
}

func TestTaskRunnerPersistsFailureThroughRealSQLiteRepository(t *testing.T) {
	ctx := context.Background()
	db := openTaskRunnerDB(t, ctx)
	repository := storetasks.NewRepository(db, storecore.NewTransactor(db))
	created, err := repository.Create(ctx, contracttask.Task{
		ID:      "task-run-failure",
		Kind:    "probe",
		Payload: json.RawMessage(`{"opaque":"failure"}`),
		Status:  contracttask.StatusQueued,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	handlerCause := errors.New("handler integration sentinel")
	registry := controllertasks.NewHandlerRegistry()
	if err := registry.RegisterHandler("probe", func(context.Context, contracttask.Task) error {
		return handlerCause
	}); err != nil {
		t.Fatalf("RegisterHandler() error = %v", err)
	}

	got, err := controllertasks.NewTaskRunner(repository, registry).RunTask(ctx, created.ID)
	if !reflect.DeepEqual(got, contracttask.Task{}) || err != handlerCause {
		t.Fatalf("RunTask() result/error = %#v/%v, want zero/exact handler cause", got, err)
	}
	persisted, err := repository.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Get() after failed RunTask() error = %v", err)
	}
	if persisted.Status != contracttask.StatusFailed || persisted.ID != created.ID || persisted.Kind != created.Kind || !reflect.DeepEqual(persisted.Payload, created.Payload) {
		t.Fatalf("persisted failed task = %#v, want failed task preserving entity fields", persisted)
	}
}

func openTaskRunnerDB(t *testing.T, ctx context.Context) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	return db
}
