package drafts_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	storecore "github.com/wcyws/xui/internal/controller/store/core"
	draftmigrations "github.com/wcyws/xui/migrations/controller/drafts"
	_ "modernc.org/sqlite"
)

func TestDefinitionsAreFreshAndFreezeDraftMigration(t *testing.T) {
	first := draftmigrations.Definitions()
	if len(first) != 3 {
		t.Fatalf("Definitions() length = %d, want 3", len(first))
	}
	if first[0].Version != 3002 || first[0].Name != "create_node_drafts" || first[0].Up == nil {
		t.Fatalf("Definitions()[0] = %#v, want version 3002/create_node_drafts/up", first[0])
	}
	if first[1].Version != 3003 || first[1].Name != "create_node_revisions" || first[1].Up == nil {
		t.Fatalf("Definitions()[1] = %#v, want version 3003/create_node_revisions/up", first[1])
	}
	if first[2].Version != 3004 || first[2].Name != "add_node_drafts_last_applied_revision" || first[2].Up == nil {
		t.Fatalf("Definitions()[2] = %#v, want version 3004/add_node_drafts_last_applied_revision/up", first[2])
	}
	first[0].Version = 99
	first[0].Name = "mutated"
	first[1].Version = 99
	first[1].Name = "mutated"
	first[2].Version = 99
	first[2].Name = "mutated"
	second := draftmigrations.Definitions()
	if second[0].Version != 3002 || second[0].Name != "create_node_drafts" {
		t.Fatalf("Definitions() shares mutable definition[0]: %#v", second[0])
	}
	if second[1].Version != 3003 || second[1].Name != "create_node_revisions" {
		t.Fatalf("Definitions() shares mutable definition[1]: %#v", second[1])
	}
	if second[2].Version != 3004 || second[2].Name != "add_node_drafts_last_applied_revision" {
		t.Fatalf("Definitions() shares mutable definition[2]: %#v", second[2])
	}
	if &first[0] == &second[0] || &first[1] == &second[1] || &first[2] == &second[2] {
		t.Fatal("Definitions() returned the same backing element")
	}
}

func TestDraftMigrationCreatesNodeDraftsAndNodeRevisionsTables(t *testing.T) {
	db := openMigrationDB(t)
	defer db.Close()

	report, err := storecore.NewMigrator(db, draftmigrations.Definitions()).Migrate(context.Background())
	if err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	if len(report.Applied) != 3 {
		t.Fatalf("migration report applied length = %d, want 3", len(report.Applied))
	}
	if report.Applied[0].Version != 3002 || report.Applied[0].Name != "create_node_drafts" {
		t.Fatalf("report.Applied[0] = %#v, want 3002/create_node_drafts", report.Applied[0])
	}
	if report.Applied[1].Version != 3003 || report.Applied[1].Name != "create_node_revisions" {
		t.Fatalf("report.Applied[1] = %#v, want 3003/create_node_revisions", report.Applied[1])
	}
	if report.Applied[2].Version != 3004 || report.Applied[2].Name != "add_node_drafts_last_applied_revision" {
		t.Fatalf("report.Applied[2] = %#v, want 3004/add_node_drafts_last_applied_revision", report.Applied[2])
	}
	var tableCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name IN ('schema_migrations', 'node_drafts', 'node_revisions')`).Scan(&tableCount); err != nil {
		t.Fatalf("observe migration tables: %v", err)
	}
	if tableCount != 3 {
		t.Fatalf("migration table count = %d, want 3", tableCount)
	}
	// schema_migrations stores one row per applied migration. Verify all rows
	// are present and that the highest version is the applied-revision migration.
	var rowCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&rowCount); err != nil {
		t.Fatalf("observe metadata rows: %v", err)
	}
	if rowCount != 3 {
		t.Fatalf("schema_migrations row count = %d, want 3", rowCount)
	}
	for _, expected := range []struct {
		version int
		name    string
	}{
		{3002, "create_node_drafts"},
		{3003, "create_node_revisions"},
		{3004, "add_node_drafts_last_applied_revision"},
	} {
		var gotName string
		if err := db.QueryRow(`SELECT name FROM schema_migrations WHERE version = ?`, expected.version).Scan(&gotName); err != nil {
			t.Fatalf("observe metadata for version %d: %v", expected.version, err)
		}
		if gotName != expected.name {
			t.Fatalf("schema_migrations version %d name = %q, want %q", expected.version, gotName, expected.name)
		}
	}
	var latestVersion int
	var latestName string
	if err := db.QueryRow(`SELECT version, name FROM schema_migrations ORDER BY version DESC LIMIT 1`).Scan(&latestVersion, &latestName); err != nil {
		t.Fatalf("observe latest metadata: %v", err)
	}
	if latestVersion != 3004 || latestName != "add_node_drafts_last_applied_revision" {
		t.Fatalf("latest metadata = (%d, %q), want (3004, add_node_drafts_last_applied_revision)", latestVersion, latestName)
	}
}

func openMigrationDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "controller.db"))
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		t.Fatalf("db.Ping() error = %v", err)
	}
	return db
}
