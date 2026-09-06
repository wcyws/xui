package tasks_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	taskmigrations "github.com/wcyws/xui/migrations/controller/tasks"
	_ "modernc.org/sqlite"
)

func TestDefinitionsCreateTasksMigration(t *testing.T) {
	first := taskmigrations.Definitions()
	if len(first) != 1 || first[0].Version != 2006 || first[0].Name != "create_tasks" || first[0].Up == nil {
		t.Fatalf("Definitions() = %#v, want one 2006/create_tasks/up migration", first)
	}
	first[0].Version = 99
	first[0].Name = "mutated"
	second := taskmigrations.Definitions()
	if second[0].Version != 2006 || second[0].Name != "create_tasks" || &first[0] == &second[0] {
		t.Fatalf("Definitions() shares mutable definition: %#v", second)
	}
}

func TestTaskMigrationCreatesSchemaAndIsIdempotent(t *testing.T) {
	db := openMigrationDB(t)
	defer db.Close()

	report, err := storecore.NewMigrator(db, taskmigrations.Definitions()).Migrate(context.Background())
	if err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	if len(report.Applied) != 1 || report.Applied[0].Version != 2006 || report.Applied[0].Name != "create_tasks" || report.CurrentVersion != 2006 {
		t.Fatalf("migration report = %#v", report)
	}

	var tableSQL string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'tasks'`).Scan(&tableSQL); err != nil {
		t.Fatalf("observe tasks schema: %v", err)
	}
	for _, fragment := range []string{
		"id         TEXT PRIMARY KEY",
		"kind       TEXT NOT NULL",
		"node_id    TEXT",
		"payload    TEXT NOT NULL",
		"status     TEXT NOT NULL",
		"phase      TEXT NOT NULL",
		"progress   INTEGER NOT NULL",
		"created_at TEXT NOT NULL",
		"updated_at TEXT NOT NULL",
	} {
		if !strings.Contains(tableSQL, fragment) {
			t.Fatalf("tasks schema = %q, missing %q", tableSQL, fragment)
		}
	}

	report, err = storecore.NewMigrator(db, taskmigrations.Definitions()).Migrate(context.Background())
	if err != nil {
		t.Fatalf("idempotent Migrate() error = %v", err)
	}
	if len(report.Applied) != 0 || report.CurrentVersion != 2006 {
		t.Fatalf("idempotent report = %#v", report)
	}
}

func TestTaskMigrationSchemaFailureLeavesNoMetadataRecord(t *testing.T) {
	db := openMigrationDB(t)
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE tasks (id TEXT PRIMARY KEY, marker TEXT NOT NULL)`); err != nil {
		t.Fatalf("pre-create task schema: %v", err)
	}

	_, err := storecore.NewMigrator(db, taskmigrations.Definitions()).Migrate(context.Background())
	if err == nil {
		t.Fatal("schema failure error = nil")
	}
	if code, ok := derrors.CodeOf(err); !ok || code != storecore.CodeMigrationFailed {
		t.Fatalf("schema failure code = %q (ok=%v), want %q", code, ok, storecore.CodeMigrationFailed)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 2006`).Scan(&count); err != nil {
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
