package drafts_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/drafts"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
)

func TestGetTxReadsUncommittedDraftUsingOnlyCallerTransaction(t *testing.T) {
	db := openGetTxDB(t)
	ctx := context.Background()
	nodeID := "node-get-tx-uncommitted"
	document := drafts.EmptyDocument()
	document.Core = drafts.CoreMetadata{
		CoreType:      "xray",
		TargetVersion: "26.7.28",
		APIAddress:    "127.0.0.1:19085",
	}
	encoded, err := json.Marshal(document)
	if err != nil {
		t.Fatalf("json.Marshal(document) error = %v", err)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("BeginTx() error = %v", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `
INSERT INTO node_drafts (node_id, draft_version, document, created_at, updated_at)
VALUES (?, ?, ?, ?, ?)`, nodeID, 17, string(encoded), "2026-09-13T01:02:03Z", "2026-09-13T04:05:06Z"); err != nil {
		t.Fatalf("uncommitted draft insert: %v", err)
	}

	// GetTx must not consult Repository.db or Repository.tx. Both are nil here;
	// the real transaction is the only read dependency.
	got, err := storedrafts.NewRepository(nil, nil).GetTx(ctx, tx, nodeID)
	if err != nil {
		t.Fatalf("GetTx() error = %v", err)
	}
	want := drafts.Draft{
		NodeID:    nodeID,
		Version:   17,
		Document:  document,
		CreatedAt: time.Date(2026, 9, 13, 1, 2, 3, 0, time.UTC),
		UpdatedAt: time.Date(2026, 9, 13, 4, 5, 6, 0, time.UTC),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetTx() = %#v, want %#v", got, want)
	}

	if err := tx.Rollback(); err != nil {
		t.Fatalf("Rollback() error = %v", err)
	}
	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM node_drafts WHERE node_id = ?`, nodeID).Scan(&count); err != nil {
		t.Fatalf("count rolled-back draft: %v", err)
	}
	if count != 0 {
		t.Fatalf("rolled-back draft count = %d, want 0", count)
	}
}

func TestGetTxNotFoundPreservesSQLCauseAndReturnsZero(t *testing.T) {
	db := openGetTxDB(t)
	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatalf("BeginTx() error = %v", err)
	}
	defer tx.Rollback()

	got, err := storedrafts.NewRepository(nil, nil).GetTx(context.Background(), tx, "node-get-tx-missing")
	if !reflect.DeepEqual(got, drafts.Draft{}) {
		t.Fatalf("GetTx() Draft = %#v, want zero Draft", got)
	}
	if err == nil || !errors.Is(err, sql.ErrNoRows) || !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("GetTx() error = %v, want not_found and sql.ErrNoRows", err)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Code != derrors.CodeNotFound {
		t.Fatalf("GetTx() error = %v, want not_found DomainError", err)
	}
}

func openGetTxDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        filepath.Join(t.TempDir(), "controller.db"),
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		_ = db.Close()
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}
