package tasks_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/app"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	controllertasks "github.com/wcyws/xui/internal/controller/tasks"
)

func TestTaskCreatorPersistsThroughRealSQLiteProvider(t *testing.T) {
	ctx := context.Background()
	db, path := openTaskCreatorDB(t, ctx)
	nodeID := "node-integration"
	payload := json.RawMessage(` {"opaque":"payload","array":[1,true,null]} `)

	created, err := controllertasks.NewTaskCreator(storetasks.NewRepository(db, storecore.NewTransactor(db))).CreateTask(ctx, "probe", &nodeID, payload)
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
