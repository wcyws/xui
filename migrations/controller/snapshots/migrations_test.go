package snapshots_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	credentialmigrations "github.com/wcyws/xui/migrations/controller/credentials"
	nodemigrations "github.com/wcyws/xui/migrations/controller/nodes"
	snapshotmigrations "github.com/wcyws/xui/migrations/controller/snapshots"
	_ "modernc.org/sqlite"
)

func TestDefinitionsCreateNodeSnapshotsMigrationAndAreIdempotent(t *testing.T) {
	first := snapshotmigrations.Definitions()
	if len(first) != 2 || first[0].Version != 2007 || first[0].Name != "create_node_snapshots" || first[0].Up == nil {
		t.Fatalf("Definitions() = %#v, want 2007/create_node_snapshots and 3007/create_node_observations", first)
	}
	if first[1].Version != 3007 || first[1].Name != "create_node_observations" || first[1].Up == nil {
		t.Fatal(first[1])
	}
	first[0].Version = 99
	first[0].Name = "mutated"
	second := snapshotmigrations.Definitions()
	if second[0].Version != 2007 || second[0].Name != "create_node_snapshots" || &first[0] == &second[0] {
		t.Fatalf("Definitions() shares mutable definition: %#v", second)
	}

	db := openMigrationDB(t)
	defer db.Close()
	migrations := append(credentialmigrations.Definitions(), nodemigrations.Definitions()...)
	migrations = append(migrations, snapshotmigrations.Definitions()...)
	report, err := storecore.NewMigrator(db, migrations).Migrate(context.Background())
	if err != nil {
		t.Fatalf("first Migrate() error = %v", err)
	}
	if len(report.Applied) != 6 || report.Applied[3].Version != 2007 || report.Applied[3].Name != "create_node_snapshots" || report.CurrentVersion != 3007 {
		t.Fatalf("first migration report = %#v, want 3007/create_node_observations as current", report)
	}

	var observationSQL string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE name='node_observations'`).Scan(&observationSQL); err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{"node_id TEXT PRIMARY KEY", "received_at TEXT NOT NULL", "raw BLOB NOT NULL", "REFERENCES nodes(id) ON UPDATE RESTRICT ON DELETE RESTRICT"} {
		if !strings.Contains(observationSQL, fragment) {
			t.Fatal("complete schema missing", fragment, observationSQL)
		}
	}
	var tableSQL string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'node_snapshots'`).Scan(&tableSQL); err != nil {
		t.Fatalf("observe node_snapshots schema: %v", err)
	}
	for _, fragment := range []string{
		"node_id     TEXT PRIMARY KEY",
		"state       TEXT NOT NULL CHECK (state IN ('ready', 'not_ready', 'offline'))",
		"observed_at TEXT NOT NULL",
		"FOREIGN KEY (node_id)",
		"REFERENCES nodes(id)",
		"ON UPDATE RESTRICT",
		"ON DELETE CASCADE",
	} {
		if !strings.Contains(tableSQL, fragment) {
			t.Fatalf("node_snapshots schema = %q, missing %q", tableSQL, fragment)
		}
	}
	var columnCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('node_snapshots')`).Scan(&columnCount); err != nil {
		t.Fatalf("observe node_snapshots columns: %v", err)
	}
	if columnCount != 3 {
		t.Fatalf("node_snapshots column count = %d, want 3", columnCount)
	}

	report, err = storecore.NewMigrator(db, migrations).Migrate(context.Background())
	if err != nil {
		t.Fatalf("idempotent Migrate() error = %v", err)
	}
	if len(report.Applied) != 0 || report.CurrentVersion != 3007 {
		t.Fatalf("idempotent migration report = %#v, want no-op/current 3007", report)
	}
}

func TestMigrationSchemaFailureRollsBackMetadataRecord(t *testing.T) {
	db := openMigrationDB(t)
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE node_snapshots (node_id TEXT PRIMARY KEY, marker TEXT NOT NULL)`); err != nil {
		t.Fatalf("pre-create node_snapshots schema: %v", err)
	}

	_, err := storecore.NewMigrator(db, snapshotmigrations.Definitions()).Migrate(context.Background())
	if err == nil {
		t.Fatal("Migrate() error = nil, want schema failure")
	}
	if code, ok := derrors.CodeOf(err); !ok || code != storecore.CodeMigrationFailed {
		t.Fatalf("schema failure code = %q (ok=%v), want %q", code, ok, storecore.CodeMigrationFailed)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 2007`).Scan(&count); err != nil {
		t.Fatalf("observe failed migration metadata: %v", err)
	}
	if count != 0 {
		t.Fatalf("failed migration metadata count = %d, want 0", count)
	}
	var tableSQL string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'node_snapshots'`).Scan(&tableSQL); err != nil {
		t.Fatalf("observe pre-existing node_snapshots schema: %v", err)
	}
	if !strings.Contains(tableSQL, "marker TEXT NOT NULL") {
		t.Fatalf("pre-existing node_snapshots schema changed: %q", tableSQL)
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
