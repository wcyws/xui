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
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	controllertasks "github.com/wcyws/xui/internal/controller/tasks"
)

func TestTaskReaderGetTaskReadsCompleteTaskThroughRealSQLiteProvider(t *testing.T) {
	ctx := context.Background()
	db := openTaskReaderDB(t, ctx)

	payload := json.RawMessage(` {"opaque":"integration-payload","nested":{"n":1}} `)
	const (
		taskID     = "task-reader-integration"
		kind       = "integration-kind"
		status     = "success"
		phase      = "terminal"
		progress   = 100
		createdRaw = "2026-09-06T09:10:11.123456789+08:00"
		updatedRaw = "2026-09-06T09:10:12.987654321+08:00"
	)
	if _, err := db.ExecContext(ctx, `
INSERT INTO tasks
    (id, kind, node_id, payload, status, phase, progress, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		taskID, kind, nil, string(payload), status, phase, progress, createdRaw, updatedRaw,
	); err != nil {
		t.Fatalf("insert persisted task: %v", err)
	}

	createdAt, err := time.Parse(time.RFC3339Nano, createdRaw)
	if err != nil {
		t.Fatalf("parse created timestamp: %v", err)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, updatedRaw)
	if err != nil {
		t.Fatalf("parse updated timestamp: %v", err)
	}
	want := contracttask.Task{
		ID:        taskID,
		Kind:      kind,
		NodeID:    nil,
		Payload:   payload,
		Status:    contracttask.StatusSuccess,
		Phase:     phase,
		Progress:  progress,
		CreatedAt: createdAt.UTC(),
		UpdatedAt: updatedAt.UTC(),
	}

	reader := controllertasks.NewTaskReader(storetasks.NewRepository(db, nil))
	got, err := reader.GetTask(ctx, taskID)
	if err != nil {
		t.Fatalf("GetTask() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetTask() = %#v, want %#v", got, want)
	}
	if !bytes.Equal(got.Payload, payload) {
		t.Fatalf("GetTask() payload = %q, want exact opaque payload %q", got.Payload, payload)
	}

	var storedStatus, storedPhase string
	var storedProgress int
	if err := db.QueryRowContext(ctx, `SELECT status, phase, progress FROM tasks WHERE id = ?`, taskID).Scan(&storedStatus, &storedPhase, &storedProgress); err != nil {
		t.Fatalf("observe persisted task: %v", err)
	}
	if storedStatus != status || storedPhase != phase || storedProgress != progress {
		t.Fatalf("persisted state = (%q, %q, %d), want unchanged (%q, %q, %d)", storedStatus, storedPhase, storedProgress, status, phase, progress)
	}
}

func openTaskReaderDB(t *testing.T, ctx context.Context) *sql.DB {
	t.Helper()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath:        filepath.Join(t.TempDir(), "controller.db"),
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	return db
}
