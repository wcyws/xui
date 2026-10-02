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
	if len(first) != 3 || first[0].Version != draftmigrations.NodeDraftsMigrationVersion || first[0].Name != draftmigrations.NodeDraftsMigrationName || first[0].Up == nil || first[1].Version != draftmigrations.NodeRevisionsMigrationVersion || first[1].Name != draftmigrations.NodeRevisionsMigrationName || first[1].Up == nil {
		t.Fatalf("Definitions() = %#v, want 2008/create_node_drafts and 2009/create_node_revisions up migrations", first)
	}
	first[0].Version = 99
	first[0].Name = "mutated"
	first[1].Version = 98
	first[1].Name = "mutated-too"
	second := draftmigrations.Definitions()
	if len(second) != 3 || second[0].Version != draftmigrations.NodeDraftsMigrationVersion || second[0].Name != draftmigrations.NodeDraftsMigrationName || second[1].Version != draftmigrations.NodeRevisionsMigrationVersion || second[1].Name != draftmigrations.NodeRevisionsMigrationName || &first[0] == &second[0] || &first[1] == &second[1] {
		t.Fatalf("Definitions() shares mutable definition: %#v", second)
	}

	db := openMigrationDB(t)
	defer db.Close()
	report, err := storecore.NewMigrator(db, draftmigrations.Definitions()).Migrate(context.Background())
	if err != nil {
		t.Fatalf("first Migrate() error = %v", err)
	}
	if len(report.Applied) != 3 || report.Applied[0].Version != draftmigrations.NodeDraftsMigrationVersion || report.Applied[0].Name != draftmigrations.NodeDraftsMigrationName || report.Applied[1].Version != draftmigrations.NodeRevisionsMigrationVersion || report.Applied[1].Name != draftmigrations.NodeRevisionsMigrationName || report.CurrentVersion != draftmigrations.NodeAppliedRevisionMigrationVersion {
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

	var revisionTableSQL string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'node_revisions'`).Scan(&revisionTableSQL); err != nil {
		t.Fatalf("observe node_revisions schema: %v", err)
	}
	for _, fragment := range []string{
		"revision_id TEXT PRIMARY KEY",
		"node_id     TEXT NOT NULL",
		"frozen      TEXT NOT NULL",
		"created_at  TEXT NOT NULL",
		"json_valid(frozen)",
		"json_type(frozen) = 'object'",
	} {
		if !strings.Contains(revisionTableSQL, fragment) {
			t.Fatalf("node_revisions schema = %q, missing %q", revisionTableSQL, fragment)
		}
	}

	if _, err := db.Exec(`INSERT INTO node_drafts (node_id, draft_version, document, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`, "valid-document", 1, `{"schema_version":"xui-draft/v1"}`, "2026-09-13T00:00:00Z", "2026-09-13T00:00:00Z"); err != nil {
		t.Fatalf("valid JSON object insert: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO node_drafts (node_id, draft_version, document, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`, "invalid-document", 1, `[]`, "2026-09-13T00:00:00Z", "2026-09-13T00:00:00Z"); err == nil {
		t.Fatal("invalid JSON object insert error = nil")
	}
	if _, err := db.Exec(`INSERT INTO node_revisions (revision_id, node_id, frozen, created_at) VALUES (?, ?, ?, ?)`, "revision-1", "node-1", `{"Draft":{}}`, "2026-09-13T00:00:00Z"); err != nil {
		t.Fatalf("valid frozen object insert: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO node_revisions (revision_id, node_id, frozen, created_at) VALUES (?, ?, ?, ?)`, "revision-invalid", "node-1", `[]`, "2026-09-13T00:00:00Z"); err == nil {
		t.Fatal("invalid frozen object insert error = nil")
	}

	report, err = storecore.NewMigrator(db, draftmigrations.Definitions()).Migrate(context.Background())
	if err != nil {
		t.Fatalf("idempotent Migrate() error = %v", err)
	}
	if len(report.Applied) != 0 || report.CurrentVersion != draftmigrations.NodeAppliedRevisionMigrationVersion {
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

func TestAppliedRevisionMigrationUpgradesExistingDraft(t *testing.T) {
	db := openMigrationDB(t)
	defer db.Close()
	ctx := context.Background()
	if _, err := storecore.NewMigrator(db, draftmigrations.Definitions()[:2]).Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO node_drafts VALUES ('existing', 7, '{"schema_version":"xui-draft/v1"}', 'created', 'edited')`); err != nil {
		t.Fatal(err)
	}
	report, err := storecore.NewMigrator(db, draftmigrations.Definitions()).Migrate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Applied) != 1 || report.CurrentVersion != draftmigrations.NodeAppliedRevisionMigrationVersion {
		t.Fatal("upgrade did not append exactly one migration")
	}
	var version int
	var document, created, edited, applied string
	if err := db.QueryRow(`SELECT draft_version, document, created_at, updated_at, last_applied_revision FROM node_drafts WHERE node_id = 'existing'`).Scan(&version, &document, &created, &edited, &applied); err != nil {
		t.Fatal(err)
	}
	if version != 7 || document != `{"schema_version":"xui-draft/v1"}` || created != "created" || edited != "edited" || applied != "" {
		t.Fatal("upgrade changed existing Draft or fabricated applied")
	}
}
