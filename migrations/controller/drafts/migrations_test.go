package drafts_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	draftmigrations "github.com/wcyws/xui/migrations/controller/drafts"
	_ "modernc.org/sqlite"
)

func TestDefinitionsCreateNodeDraftsMigrationAndAreIdempotent(t *testing.T) {
	first := draftmigrations.Definitions()
	if len(first) != 1 || first[0].Version != draftmigrations.NodeDraftsMigrationVersion || first[0].Name != draftmigrations.NodeDraftsMigrationName || first[0].Up == nil {
		t.Fatalf("Definitions() = %#v, want one 2008/create_node_drafts/up migration", first)
	}
	first[0].Version = 99
	first[0].Name = "mutated"
	second := draftmigrations.Definitions()
	if len(second) != 1 || second[0].Version != draftmigrations.NodeDraftsMigrationVersion || second[0].Name != draftmigrations.NodeDraftsMigrationName || &first[0] == &second[0] {
		t.Fatalf("Definitions() shares mutable definition: %#v", second)
	}

	db := openMigrationDB(t)
	defer db.Close()
	report, err := storecore.NewMigrator(db, draftmigrations.Definitions()).Migrate(context.Background())
	if err != nil {
		t.Fatalf("first Migrate() error = %v", err)
	}
	if len(report.Applied) != 1 || report.Applied[0].Version != draftmigrations.NodeDraftsMigrationVersion || report.Applied[0].Name != draftmigrations.NodeDraftsMigrationName || report.CurrentVersion != draftmigrations.NodeDraftsMigrationVersion {
		t.Fatalf("first migration report = %#v", report)
	}

	var tableSQL string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'node_drafts'`).Scan(&tableSQL); err != nil {
		t.Fatalf("observe node_drafts schema: %v", err)
	}
	for _, fragment := range []string{
		"node_id       TEXT PRIMARY KEY",
		"draft_version INTEGER NOT NULL",
		"document      TEXT NOT NULL",
		"created_at    TEXT NOT NULL",
		"updated_at    TEXT NOT NULL",
		"json_valid(document)",
		"json_type(document) = 'object'",
	} {
		if !strings.Contains(tableSQL, fragment) {
			t.Fatalf("node_drafts schema = %q, missing %q", tableSQL, fragment)
		}
	}

	if _, err := db.Exec(`INSERT INTO node_drafts (node_id, draft_version, document, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`, "valid-document", 1, `{"schema_version":"xui-draft/v1"}`, "2026-09-13T00:00:00Z", "2026-09-13T00:00:00Z"); err != nil {
		t.Fatalf("valid JSON object insert: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO node_drafts (node_id, draft_version, document, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`, "invalid-document", 1, `[]`, "2026-09-13T00:00:00Z", "2026-09-13T00:00:00Z"); err == nil {
		t.Fatal("invalid JSON object insert error = nil")
	}

	report, err = storecore.NewMigrator(db, draftmigrations.Definitions()).Migrate(context.Background())
	if err != nil {
		t.Fatalf("idempotent Migrate() error = %v", err)
	}
	if len(report.Applied) != 0 || report.CurrentVersion != draftmigrations.NodeDraftsMigrationVersion {
		t.Fatalf("idempotent report = %#v", report)
	}
}

func TestNodeDraftsMigrationSchemaFailureLeavesNoMetadataRecord(t *testing.T) {
	db := openMigrationDB(t)
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE node_drafts (node_id TEXT PRIMARY KEY, marker TEXT NOT NULL)`); err != nil {
		t.Fatalf("pre-create node_drafts schema: %v", err)
	}

	_, err := storecore.NewMigrator(db, draftmigrations.Definitions()).Migrate(context.Background())
	if err == nil {
		t.Fatal("schema failure error = nil")
	}
	if code, ok := derrors.CodeOf(err); !ok || code != storecore.CodeMigrationFailed {
		t.Fatalf("schema failure code = %q (ok=%v), want %q", code, ok, storecore.CodeMigrationFailed)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, draftmigrations.NodeDraftsMigrationVersion).Scan(&count); err != nil {
		t.Fatalf("observe failed metadata: %v", err)
	}
	if count != 0 {
		t.Fatalf("failed metadata count = %d, want 0", count)
	}
}

func openMigrationDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "controller.db"))
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		t.Fatalf("db.Ping() error = %v", err)
	}
	return db
}
