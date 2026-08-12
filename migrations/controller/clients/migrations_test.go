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
	if len(first) != 2 {
		t.Fatalf("Definitions() length = %d, want 2", len(first))
	}
	if first[0].Version != 3001 || first[0].Name != "create_global_clients" || first[0].Up == nil {
		t.Fatalf("Definitions()[0] = %#v, want version 3001/create_global_clients/up", first[0])
	}
	if first[1].Version != 3005 || first[1].Name != "create_node_client_bindings" || first[1].Up == nil {
		t.Fatalf("Definitions()[1] = %#v, want version 3005/create_node_client_bindings/up", first[1])
	}
	first[0].Version = 99
	first[0].Name = "mutated"
	first[1].Version = 98
	first[1].Name = "mutated-too"
	second := clientmigrations.Definitions()
	if second[0].Version != 3001 || second[0].Name != "create_global_clients" {
		t.Fatalf("Definitions() shares mutable definition: %#v", second[0])
	}
	if second[1].Version != 3005 || second[1].Name != "create_node_client_bindings" {
		t.Fatalf("Definitions() shares mutable definition: %#v", second[1])
	}
	if &first[0] == &second[0] || &first[1] == &second[1] {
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
	if len(report.Applied) != 2 {
		t.Fatalf("migration report applied length = %d, want 2", len(report.Applied))
	}
	if report.Applied[0].Version != 3001 || report.Applied[0].Name != "create_global_clients" {
		t.Fatalf("migration report[0] = %#v, want 3001/create_global_clients", report.Applied[0])
	}
	if report.Applied[1].Version != 3005 || report.Applied[1].Name != "create_node_client_bindings" {
		t.Fatalf("migration report[1] = %#v, want 3005/create_node_client_bindings", report.Applied[1])
	}
	var tableCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name IN ('schema_migrations', 'global_clients', 'node_client_bindings')`).Scan(&tableCount); err != nil {
		t.Fatalf("observe migration tables: %v", err)
	}
	if tableCount != 3 {
		t.Fatalf("migration table count = %d, want 3", tableCount)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM global_clients`).Scan(&tableCount); err != nil {
		t.Fatalf("global_clients not queryable after Up: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_client_bindings`).Scan(&tableCount); err != nil {
		t.Fatalf("node_client_bindings not queryable after Up: %v", err)
	}
	var appliedCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&appliedCount); err != nil {
		t.Fatalf("observe metadata: %v", err)
	}
	if appliedCount != 2 {
		t.Fatalf("schema_migrations row count = %d, want 2", appliedCount)
	}
	for _, want := range []struct {
		version int
		name    string
	}{
		{3001, "create_global_clients"},
		{3005, "create_node_client_bindings"},
	} {
		var version int
		var name string
		if err := db.QueryRow(`SELECT version, name FROM schema_migrations WHERE version = ?`, want.version).Scan(&version, &name); err != nil {
			t.Fatalf("observe metadata for %d: %v", want.version, err)
		}
		if version != want.version || name != want.name {
			t.Fatalf("metadata = (%d, %q), want (%d, %q)", version, name, want.version, want.name)
		}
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
