package tasks_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	taskmigrations "github.com/wcyws/xui/migrations/controller/tasks"
	_ "modernc.org/sqlite"
)

func TestDefinitionsCreateTasksMigration(t *testing.T) {
	first := taskmigrations.Definitions()
	if len(first) != 2 || first[0].Version != 2006 || first[0].Name != "create_tasks" || first[0].Up == nil || first[1].Version != 3008 || first[1].Name != "create_task_logs" || first[1].Up == nil {
		t.Fatalf("Definitions() = %#v, want original 2006 and forward 3008", first)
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
	if len(report.Applied) != 2 || report.Applied[0].Version != 2006 || report.Applied[0].Name != "create_tasks" || report.CurrentVersion != 3008 {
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
	if len(report.Applied) != 0 || report.CurrentVersion != 3008 {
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

func TestTaskLogsForwardMigrationPreservesExistingTaskAndIdentity(t *testing.T) {
	db := openMigrationDB(t)
	defer db.Close()
	old := taskmigrations.Definitions()[:1]
	if _, err := storecore.NewMigrator(db, old).Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO tasks VALUES(' exact old ','old.kind',NULL,' {"opaque":"原件"} ','running','old-phase',41,'2026-01-01T00:00:00Z','2026-02-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	read := func(query string) []any {
		rows, err := db.Query(query)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		columns, _ := rows.Columns()
		if !rows.Next() {
			t.Fatal("missing old row")
		}
		values := make([]any, len(columns))
		destinations := make([]any, len(columns))
		for i := range values {
			destinations[i] = &values[i]
		}
		if err := rows.Scan(destinations...); err != nil {
			t.Fatal(err)
		}
		return values
	}
	beforeTask := read(`SELECT * FROM tasks`)
	beforeIdentity := read(`SELECT * FROM schema_migrations WHERE version=2006`)
	beforeSQL := read(`SELECT sql FROM sqlite_master WHERE name='tasks'`)
	report, err := storecore.NewMigrator(db, taskmigrations.Definitions()).Migrate(context.Background())
	if err != nil || len(report.Applied) != 1 || report.CurrentVersion != 3008 {
		t.Fatal(report, err)
	}
	if !reflect.DeepEqual(beforeTask, read(`SELECT * FROM tasks`)) || !reflect.DeepEqual(beforeIdentity, read(`SELECT * FROM schema_migrations WHERE version=2006`)) || !reflect.DeepEqual(beforeSQL, read(`SELECT sql FROM sqlite_master WHERE name='tasks'`)) {
		t.Fatal("forward migration rewrote original data, SQL or metadata")
	}
	var logs int
	if err := db.QueryRow(`SELECT COUNT(*) FROM task_logs`).Scan(&logs); err != nil || logs != 0 {
		t.Fatal("historical logs backfilled", logs, err)
	}
}
