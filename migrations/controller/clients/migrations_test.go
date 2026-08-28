package clients_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	storecore "github.com/wcyws/xui/internal/controller/store/core"
	clientmigrations "github.com/wcyws/xui/migrations/controller/clients"
	_ "modernc.org/sqlite"
)

func TestDefinitionsAreFreshAndFreezeClientMigration(t *testing.T) {
	first := clientmigrations.Definitions()
	if len(first) != 1 {
		t.Fatalf("Definitions() length = %d, want 1", len(first))
	}
	if first[0].Version != 3001 || first[0].Name != "create_global_clients" || first[0].Up == nil {
		t.Fatalf("Definitions()[0] = %#v, want version 3001/create_global_clients/up", first[0])
	}
	first[0].Version = 99
	first[0].Name = "mutated"
	second := clientmigrations.Definitions()
	if second[0].Version != 3001 || second[0].Name != "create_global_clients" {
		t.Fatalf("Definitions() shares mutable definition: %#v", second[0])
	}
	if &first[0] == &second[0] {
		t.Fatal("Definitions() returned the same backing element")
	}
}

func TestClientMigrationUpCreatesGlobalClientsTable(t *testing.T) {
	db := openClientMigrationDB(t)
	defer db.Close()

	report, err := storecore.NewMigrator(db, clientmigrations.Definitions()).Migrate(context.Background())
	if err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	if len(report.Applied) != 1 || report.Applied[0].Version != 3001 || report.Applied[0].Name != "create_global_clients" {
		t.Fatalf("migration report = %#v", report)
	}
	var tableCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name IN ('schema_migrations', 'global_clients')`).Scan(&tableCount); err != nil {
		t.Fatalf("observe migration tables: %v", err)
	}
	if tableCount != 2 {
		t.Fatalf("migration table count = %d, want 2", tableCount)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM global_clients`).Scan(&tableCount); err != nil {
		t.Fatalf("global_clients not queryable after Up: %v", err)
	}
	var version int
	var name string
	if err := db.QueryRow(`SELECT version, name FROM schema_migrations`).Scan(&version, &name); err != nil {
		t.Fatalf("observe metadata: %v", err)
	}
	if version != 3001 || name != "create_global_clients" {
		t.Fatalf("metadata = (%d, %q), want (3001, create_global_clients)", version, name)
	}
}

func openClientMigrationDB(t *testing.T) *sql.DB {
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
