package drafts_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
)

func TestRevisionServicePersistsCompileFrozenAcrossReopen(t *testing.T) {
	ctx := context.Background()
	nodeID := "node-revision-service-real-chain"
	db, path := openRevisionServiceDB(t)
	transactor := storecore.NewTransactor(db)
	seedPreviewNode(t, ctx, db, transactor, nodeID)
	clientRepository := storeclients.NewRepository(db, transactor)
	seedPreviewClientsAndBindings(t, ctx, clientRepository, nodeID)
	draftRepository := storedrafts.NewRepository(db, transactor)
	created, err := draftRepository.GetOrCreate(ctx, nodeID)
	if err != nil {
		t.Fatalf("Draft GetOrCreate() error = %v", err)
	}
	saved, err := draftRepository.Save(ctx, controllerdrafts.Draft{
		NodeID:   nodeID,
		Version:  23,
		Document: previewDocument(),
	})
	if err != nil {
		t.Fatalf("Draft Save() error = %v", err)
	}
	if !saved.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("saved CreatedAt = %v, want F21 CreatedAt %v", saved.CreatedAt, created.CreatedAt)
	}

	frozen, err := controllerdrafts.NewPreviewService(transactor, draftRepository, clientRepository).CompileFrozen(ctx, nodeID)
	if err != nil {
		t.Fatalf("CompileFrozen() error = %v", err)
	}
	wantFrozen := frozen

	mutatedDocument := saved.Document
	mutatedDocument.Core.APIAddress = "127.0.0.1:19086"
	encodedDocument, err := json.Marshal(mutatedDocument)
	if err != nil {
		t.Fatalf("json.Marshal(mutatedDocument) error = %v", err)
	}
	if _, err := db.ExecContext(ctx, `
UPDATE clients
SET vless_uuid = ?, hy2_auth = ?, xray_user_stat_identity = ?
WHERE id = ?`,
		"99999999-9999-4999-8999-999999999999",
		"new-hy2-auth",
		"new-stat@example.test",
		"client-main",
	); err != nil {
		t.Fatalf("mutate client source error = %v", err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE node_drafts SET document = ? WHERE node_id = ?`, string(encodedDocument), nodeID); err != nil {
		t.Fatalf("mutate Draft source error = %v", err)
	}

	service := controllerdrafts.NewRevisionService(storedrafts.NewRepository(db, transactor))
	first, err := service.CreateRevision(ctx, frozen)
	if err != nil {
		t.Fatalf("first CreateRevision() error = %v", err)
	}
	second, err := service.CreateRevision(ctx, frozen)
	if err != nil {
		t.Fatalf("second CreateRevision() error = %v", err)
	}
	if first.RevisionID == "" || len(first.RevisionID) != 32 || first.RevisionID == second.RevisionID {
		t.Fatalf("generated revision IDs = %q and %q, want two distinct 32-character IDs", first.RevisionID, second.RevisionID)
	}
	if !reflect.DeepEqual(first.Frozen, wantFrozen) || !reflect.DeepEqual(second.Frozen, wantFrozen) {
		t.Fatal("service/repository did not preserve the complete same-call FrozenCompilation")
	}
	if first.CreatedAt.IsZero() || second.CreatedAt.IsZero() {
		t.Fatalf("repository CreatedAt values = %v and %v, want non-zero values", first.CreatedAt, second.CreatedAt)
	}

	beforeFailureRows := revisionServiceRows(t, db, nodeID)
	var beforeFailureDocument, beforeFailureUUID string
	if err := db.QueryRowContext(ctx, `SELECT document FROM node_drafts WHERE node_id = ?`, nodeID).Scan(&beforeFailureDocument); err != nil {
		t.Fatalf("read Draft before encoding failure: %v", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT vless_uuid FROM clients WHERE id = ?`, "client-main").Scan(&beforeFailureUUID); err != nil {
		t.Fatalf("read client before encoding failure: %v", err)
	}
	encodingFailureFrozen := frozen
	encodingFailureFrozen.Compiled.Config = map[string]any{"unsupported": func() {}}
	failed, err := service.CreateRevision(ctx, encodingFailureFrozen)
	if !reflect.DeepEqual(failed, controllerdrafts.NodeRevision{}) {
		t.Fatalf("encoding failure result = %#v, want zero result", failed)
	}
	var unsupportedType *json.UnsupportedTypeError
	if !errors.As(err, &unsupportedType) || unsupportedType == nil {
		t.Fatalf("encoding failure = %v, want json.UnsupportedTypeError cause", err)
	}
	if got := revisionServiceRows(t, db, nodeID); !reflect.DeepEqual(got, beforeFailureRows) {
		t.Fatalf("encoding failure changed revision rows: got %#v, want %#v", got, beforeFailureRows)
	}
	var afterFailureDocument, afterFailureUUID string
	if err := db.QueryRowContext(ctx, `SELECT document FROM node_drafts WHERE node_id = ?`, nodeID).Scan(&afterFailureDocument); err != nil {
		t.Fatalf("read Draft after encoding failure: %v", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT vless_uuid FROM clients WHERE id = ?`, "client-main").Scan(&afterFailureUUID); err != nil {
		t.Fatalf("read client after encoding failure: %v", err)
	}
	if afterFailureDocument != beforeFailureDocument || afterFailureUUID != beforeFailureUUID {
		t.Fatalf("encoding failure changed source values: Draft %q -> %q, UUID %q -> %q", beforeFailureDocument, afterFailureDocument, beforeFailureUUID, afterFailureUUID)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close controller DB: %v", err)
	}
	reopened := openReopenedRevisionServiceDB(t, path)
	defer reopened.Close()

	var count int
	if err := reopened.QueryRowContext(ctx, `SELECT COUNT(*) FROM node_revisions WHERE node_id = ?`, nodeID).Scan(&count); err != nil {
		t.Fatalf("count reopened revisions: %v", err)
	}
	if count != 2 {
		t.Fatalf("reopened revision count = %d, want 2", count)
	}
	rows, err := reopened.QueryContext(ctx, `SELECT frozen FROM node_revisions WHERE node_id = ? ORDER BY revision_id`, nodeID)
	if err != nil {
		t.Fatalf("query reopened revisions: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			t.Fatalf("scan reopened Frozen: %v", err)
		}
		gotFrozen, err := decodeRevisionServiceFrozen(raw)
		if err != nil {
			t.Fatalf("decode reopened Frozen: %v", err)
		}
		if !reflect.DeepEqual(gotFrozen, wantFrozen) {
			t.Fatalf("reopened Frozen = %#v, want %#v", gotFrozen, wantFrozen)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate reopened revisions: %v", err)
	}

	var persistedDocument string
	if err := reopened.QueryRowContext(ctx, `SELECT document FROM node_drafts WHERE node_id = ?`, nodeID).Scan(&persistedDocument); err != nil {
		t.Fatalf("read mutated Draft after reopen: %v", err)
	}
	if !strings.Contains(persistedDocument, "127.0.0.1:19086") {
		t.Fatalf("mutated Draft source was not preserved across reopen: %s", persistedDocument)
	}
	var persistedUUID string
	if err := reopened.QueryRowContext(ctx, `SELECT vless_uuid FROM clients WHERE id = ?`, "client-main").Scan(&persistedUUID); err != nil {
		t.Fatalf("read mutated client after reopen: %v", err)
	}
	if persistedUUID != "99999999-9999-4999-8999-999999999999" {
		t.Fatalf("mutated client UUID after reopen = %q", persistedUUID)
	}
}

type revisionServiceRow struct {
	revisionID string
	frozen     string
	createdAt  string
}

func revisionServiceRows(t *testing.T, db *sql.DB, nodeID string) []revisionServiceRow {
	t.Helper()
	rows, err := db.Query(`
SELECT revision_id, frozen, created_at
FROM node_revisions
WHERE node_id = ?
ORDER BY revision_id`, nodeID)
	if err != nil {
		t.Fatalf("query revision rows: %v", err)
	}
	defer rows.Close()

	var result []revisionServiceRow
	for rows.Next() {
		var row revisionServiceRow
		if err := rows.Scan(&row.revisionID, &row.frozen, &row.createdAt); err != nil {
			t.Fatalf("scan revision row: %v", err)
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate revision rows: %v", err)
	}
	return result
}

func openRevisionServiceDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		_ = db.Close()
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	return db, path
}

func openReopenedRevisionServiceDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("reopen OpenControllerDB() error = %v", err)
	}
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		_ = db.Close()
		t.Fatalf("reopen RunControllerMigrations() error = %v", err)
	}
	return db
}

func decodeRevisionServiceFrozen(raw string) (controllerdrafts.FrozenCompilation, error) {
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	var frozen controllerdrafts.FrozenCompilation
	if err := decoder.Decode(&frozen); err != nil {
		return controllerdrafts.FrozenCompilation{}, err
	}
	return frozen, nil
}
