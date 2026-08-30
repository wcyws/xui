package nodes_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	credentialmigrations "github.com/wcyws/xui/migrations/controller/credentials"
	nodemigrations "github.com/wcyws/xui/migrations/controller/nodes"
	_ "modernc.org/sqlite"
)

func TestDefinitionsCreateNodesMigration(t *testing.T) {
	definitions := nodemigrations.Definitions()
	if len(definitions) != 2 {
		t.Fatalf("Definitions() length = %d, want 2", len(definitions))
	}
	if definitions[0].Version != 2002 || definitions[0].Name != "create_nodes" || definitions[0].Up == nil {
		t.Fatalf("Definitions()[0] = %#v, want version 2002/create_nodes/up", definitions[0])
	}
	if definitions[1].Version != 2005 || definitions[1].Name != "create_node_ssh_host_keys" || definitions[1].Up == nil {
		t.Fatalf("Definitions()[1] = %#v, want version 2005/create_node_ssh_host_keys/up", definitions[1])
	}

	db := openMigrationDB(t)
	defer db.Close()
	migrations := append(credentialmigrations.Definitions(), definitions...)
	report, err := storecore.NewMigrator(db, migrations).Migrate(context.Background())
	if err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	if len(report.Applied) != 3 || report.Applied[1].Version != 2002 || report.Applied[1].Name != "create_nodes" || report.Applied[2].Version != 2005 || report.Applied[2].Name != "create_node_ssh_host_keys" {
		t.Fatalf("migration report = %#v, want credentials, nodes, then host keys", report)
	}

	var tableSQL string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'nodes'`).Scan(&tableSQL); err != nil {
		t.Fatalf("observe nodes schema: %v", err)
	}
	for _, fragment := range []string{
		"id            TEXT PRIMARY KEY",
		"credential_id TEXT NOT NULL",
		"CHECK (ssh_port BETWEEN 1 AND 65535)",
		"REFERENCES ssh_credentials(id)",
		"ON UPDATE RESTRICT",
		"ON DELETE RESTRICT",
	} {
		if !strings.Contains(tableSQL, fragment) {
			t.Fatalf("nodes schema = %q, missing %q", tableSQL, fragment)
		}
	}

	var indexCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = 'idx_nodes_credential_id'`).Scan(&indexCount); err != nil {
		t.Fatalf("observe credential index: %v", err)
	}
	if indexCount != 1 {
		t.Fatalf("credential index count = %d, want 1", indexCount)
	}

	var hostKeyTableSQL string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'node_ssh_host_keys'`).Scan(&hostKeyTableSQL); err != nil {
		t.Fatalf("observe node host-key schema: %v", err)
	}
	for _, fragment := range []string{
		"node_id       TEXT PRIMARY KEY",
		"algorithm     TEXT NOT NULL",
		"public_key    BLOB NOT NULL",
		"fingerprint   TEXT NOT NULL",
		"first_seen_at TEXT NOT NULL",
		"updated_at    TEXT NOT NULL",
		"REFERENCES nodes(id)",
		"ON DELETE CASCADE",
	} {
		if !strings.Contains(hostKeyTableSQL, fragment) {
			t.Fatalf("node host-key schema = %q, missing %q", hostKeyTableSQL, fragment)
		}
	}
}

func TestControllerProductionCompositionConsumesNodeHostKeyMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	defer db.Close()
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}

	var version int
	var name string
	if err := db.QueryRow(`SELECT version, name FROM schema_migrations WHERE version = 2005`).Scan(&version, &name); err != nil {
		t.Fatalf("observe production migration 2005: %v", err)
	}
	if version != nodemigrations.NodeSSHHostKeysMigrationVersion || name != nodemigrations.NodeSSHHostKeysMigrationName {
		t.Fatalf("production migration = %d/%q, want %d/%q", version, name, nodemigrations.NodeSSHHostKeysMigrationVersion, nodemigrations.NodeSSHHostKeysMigrationName)
	}
	var tableCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'node_ssh_host_keys'`).Scan(&tableCount); err != nil {
		t.Fatalf("observe production host-key table: %v", err)
	}
	if tableCount != 1 {
		t.Fatalf("production host-key table count = %d, want 1", tableCount)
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
