package tasks_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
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

func TestTaskRetrierPreservesFailedRowPersistsNewTaskAndFeedsRunner(t *testing.T) {
	ctx := context.Background()
	db, path := openTaskRetryDB(t, ctx)
	repository := storetasks.NewRepository(db, storecore.NewTransactor(db))
	nodeID := "node-retry-integration"
	payload := json.RawMessage(` {"opaque":"integration-payload","items":[1,true,null]} `)

	created, err := repository.Create(ctx, contracttask.Task{
		ID:      "task-retry-original",
		Kind:    "probe",
		NodeID:  &nodeID,
		Payload: payload,
		Status:  contracttask.StatusQueued,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	original, err := repository.UpdateStatus(ctx, created.ID, contracttask.StatusFailed, "handler_failed", 61)
	if err != nil {
		t.Fatalf("UpdateStatus() error = %v", err)
	}

	newTask, err := controllertasks.NewTaskRetrier(repository, controllertasks.NewTaskCreator(repository)).RetryTask(ctx, original.ID)
	if err != nil {
		t.Fatalf("RetryTask() error = %v", err)
	}
	if newTask.ID == "" || newTask.ID == original.ID || newTask.Kind != original.Kind ||
		!reflect.DeepEqual(newTask.NodeID, original.NodeID) || !bytes.Equal(newTask.Payload, original.Payload) ||
		newTask.Status != contracttask.StatusQueued || newTask.Phase != "" || newTask.Progress != 0 {
		t.Fatalf("new task = %#v, want a new queued task with exact retry inputs", newTask)
	}
	if newTask.CreatedAt.IsZero() || !newTask.CreatedAt.Equal(newTask.UpdatedAt) || newTask.CreatedAt.Location() != time.UTC {
		t.Fatalf("new task timestamps = %s/%s, want one UTC timestamp", newTask.CreatedAt, newTask.UpdatedAt)
	}

	unchanged, err := repository.Get(ctx, original.ID)
	if err != nil {
		t.Fatalf("Get() original after retry error = %v", err)
	}
	if !reflect.DeepEqual(unchanged, original) {
		t.Fatalf("original after retry = %#v, want unchanged failed row %#v", unchanged, original)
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
	reopenedRepository := storetasks.NewRepository(reopened, storecore.NewTransactor(reopened))
	reopenedOriginal, err := reopenedRepository.Get(ctx, original.ID)
	if err != nil {
		t.Fatalf("Get() reopened original error = %v", err)
	}
	if !reflect.DeepEqual(reopenedOriginal, original) {
		t.Fatalf("reopened original = %#v, want unchanged failed row %#v", reopenedOriginal, original)
	}
	reopenedNew, err := reopenedRepository.Get(ctx, newTask.ID)
	if err != nil {
		t.Fatalf("Get() reopened new task error = %v", err)
	}
	if !reflect.DeepEqual(reopenedNew, newTask) {
		t.Fatalf("reopened new task = %#v, want %#v", reopenedNew, newTask)
	}

	registry := controllertasks.NewHandlerRegistry()
	var handled contracttask.Task
	if err := registry.RegisterHandler(newTask.Kind, func(_ context.Context, got contracttask.Task) error {
		handled = got
		return nil
	}); err != nil {
		t.Fatalf("RegisterHandler() error = %v", err)
	}
	runResult, err := controllertasks.NewTaskRunner(reopenedRepository, registry).RunTask(ctx, newTask.ID)
	if err != nil {
		t.Fatalf("RunTask() error = %v", err)
	}
	if runResult.Status != contracttask.StatusSuccess || runResult.ID != newTask.ID ||
		runResult.Kind != newTask.Kind || !bytes.Equal(runResult.Payload, newTask.Payload) {
		t.Fatalf("runner result = %#v, want successful new task", runResult)
	}
	if handled.Status != contracttask.StatusRunning || handled.ID != newTask.ID ||
		handled.Kind != newTask.Kind || !bytes.Equal(handled.Payload, newTask.Payload) {
		t.Fatalf("handler task = %#v, want running retried task", handled)
	}

	finalOriginal, err := reopenedRepository.Get(ctx, original.ID)
	if err != nil {
		t.Fatalf("Get() final original error = %v", err)
	}
	if !reflect.DeepEqual(finalOriginal, original) {
		t.Fatalf("final original = %#v, want unchanged failed row %#v", finalOriginal, original)
	}
}

func openTaskRetryDB(t *testing.T, ctx context.Context) (*sql.DB, string) {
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
