package clients_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	clientmigrations "github.com/wcyws/xui/migrations/controller/clients"
	_ "modernc.org/sqlite"
)

func TestDefinitionsCreateClientsAndBindingsMigrations(t *testing.T) {
	definitions := clientmigrations.Definitions()
	if len(definitions) != 2 {
		t.Fatalf("Definitions() length = %d, want 2", len(definitions))
	}
	if definitions[0].Version != 2003 || definitions[0].Name != "create_clients" || definitions[0].Up == nil {
		t.Fatalf("Definitions()[0] = %#v, want version 2003/create_clients/up", definitions[0])
	}
	if definitions[1].Version != 2004 || definitions[1].Name != "create_node_client_bindings" || definitions[1].Up == nil {
		t.Fatalf("Definitions()[1] = %#v, want version 2004/create_node_client_bindings/up", definitions[1])
	}

	first := clientmigrations.Definitions()
	first[0].Version = 99
	first[0].Name = "mutated"
	first[1].Version = 98
	first[1].Name = "mutated_bindings"
	second := clientmigrations.Definitions()
	if second[0].Version != 2003 || second[0].Name != "create_clients" {
		t.Fatalf("Definitions() shares mutable definition: %#v", second[0])
	}
	if second[1].Version != 2004 || second[1].Name != "create_node_client_bindings" {
		t.Fatalf("Definitions() shares mutable binding definition: %#v", second[1])
	}
	if &first[0] == &second[0] || &first[1] == &second[1] {
		t.Fatal("Definitions() returned the same backing elements")
	}
}

func TestClientMigrationsCreateUniqueIdentityAndBindingSchemaAndAreIdempotent(t *testing.T) {
	db := openMigrationDB(t)
	defer db.Close()

	report, err := storecore.NewMigrator(db, clientmigrations.Definitions()).Migrate(context.Background())
	if err != nil {
		t.Fatalf("first Migrate() error = %v", err)
	}
	if len(report.Applied) != 2 || report.Applied[0].Version != 2003 || report.Applied[0].Name != "create_clients" ||
		report.Applied[1].Version != 2004 || report.Applied[1].Name != "create_node_client_bindings" || report.CurrentVersion != 2004 {
		t.Fatalf("first migration report = %#v", report)
	}

	var tableSQL string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'clients'`).Scan(&tableSQL); err != nil {
		t.Fatalf("observe clients schema: %v", err)
	}
	for _, fragment := range []string{
		"id                       TEXT PRIMARY KEY",
		"vless_uuid               TEXT NOT NULL UNIQUE",
		"hy2_auth                 TEXT NOT NULL UNIQUE",
		"xray_user_stat_identity  TEXT NOT NULL UNIQUE",
	} {
		if !strings.Contains(tableSQL, fragment) {
			t.Fatalf("clients schema = %q, missing %q", tableSQL, fragment)
		}
	}
	var bindingTableSQL string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'node_client_bindings'`).Scan(&bindingTableSQL); err != nil {
		t.Fatalf("observe node-client binding schema: %v", err)
	}
	for _, fragment := range []string{
		"node_id     TEXT NOT NULL",
		"client_id   TEXT NOT NULL",
		"inbound_ids TEXT NOT NULL",
		"enabled     INTEGER NOT NULL CHECK (enabled IN (0, 1))",
		"PRIMARY KEY (node_id, client_id)",
		"FOREIGN KEY (node_id)",
		"REFERENCES nodes(id)",
		"FOREIGN KEY (client_id)",
		"REFERENCES clients(id)",
		"ON UPDATE RESTRICT",
		"ON DELETE RESTRICT",
	} {
		if !strings.Contains(bindingTableSQL, fragment) {
			t.Fatalf("binding schema = %q, missing %q", bindingTableSQL, fragment)
		}
	}

	report, err = storecore.NewMigrator(db, clientmigrations.Definitions()).Migrate(context.Background())
	if err != nil {
		t.Fatalf("idempotent Migrate() error = %v", err)
	}
	if len(report.Applied) != 0 || report.CurrentVersion != 2004 {
		t.Fatalf("idempotent migration report = %#v", report)
	}
}

func TestClientMigrationSchemaFailureLeavesNoMetadataRecord(t *testing.T) {
	db := openMigrationDB(t)
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE clients (id TEXT PRIMARY KEY, marker TEXT NOT NULL)`); err != nil {
		t.Fatalf("pre-create client schema: %v", err)
	}

	_, err := storecore.NewMigrator(db, clientmigrations.Definitions()).Migrate(context.Background())
	if err == nil {
		t.Fatal("schema failure error = nil")
	}
	if code, ok := derrors.CodeOf(err); !ok || code != storecore.CodeMigrationFailed {
		t.Fatalf("schema failure code = %q (ok=%v), want %q", code, ok, storecore.CodeMigrationFailed)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 2003`).Scan(&count); err != nil {
		t.Fatalf("observe failed metadata: %v", err)
	}
	if count != 0 {
		t.Fatalf("failed migration metadata count = %d, want 0", count)
	}
	var schema string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'clients'`).Scan(&schema); err != nil {
		t.Fatalf("observe pre-existing schema: %v", err)
	}
	if !strings.Contains(schema, "marker") {
		t.Fatalf("pre-existing schema changed: %q", schema)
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
