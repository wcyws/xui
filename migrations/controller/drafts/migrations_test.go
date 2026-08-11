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
	if len(first) != 1 {
		t.Fatalf("Definitions() length = %d, want 1", len(first))
	}
	if first[0].Version != 3002 || first[0].Name != "create_node_drafts" || first[0].Up == nil {
		t.Fatalf("Definitions()[0] = %#v, want version 3002/create_node_drafts/up", first[0])
	}
	first[0].Version = 99
	first[0].Name = "mutated"
	second := draftmigrations.Definitions()
	if second[0].Version != 3002 || second[0].Name != "create_node_drafts" {
		t.Fatalf("Definitions() shares mutable definition: %#v", second[0])
	}
	if &first[0] == &second[0] {
		t.Fatal("Definitions() returned the same backing element")
	}
}

func TestDraftMigrationCreatesNodeDraftsTable(t *testing.T) {
	db := openMigrationDB(t)
	defer db.Close()

	report, err := storecore.NewMigrator(db, draftmigrations.Definitions()).Migrate(context.Background())
	if err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	if len(report.Applied) != 1 || report.Applied[0].Version != 3002 || report.Applied[0].Name != "create_node_drafts" {
		t.Fatalf("migration report = %#v", report)
	}
	var tableCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name IN ('schema_migrations', 'node_drafts')`).Scan(&tableCount); err != nil {
		t.Fatalf("observe migration tables: %v", err)
	}
	if tableCount != 2 {
		t.Fatalf("migration table count = %d, want 2", tableCount)
	}
	var version int
	var name string
	if err := db.QueryRow(`SELECT version, name FROM schema_migrations`).Scan(&version, &name); err != nil {
		t.Fatalf("observe metadata: %v", err)
	}
	if version != 3002 || name != "create_node_drafts" {
		t.Fatalf("metadata = (%d, %q), want (3002, create_node_drafts)", version, name)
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
