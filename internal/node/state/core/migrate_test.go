package core

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	_ "modernc.org/sqlite"
)

func TestMigrateStateDB_FreshDatabaseAppliesV1AndCreatesOnlyMetadataTables(t *testing.T) {
	db := openMigrationTestDB(t)

	report, err := MigrateStateDB(db)
	if err != nil {
		t.Fatalf("MigrateStateDB() error = %v", err)
	}
	if len(report.Applied) != 1 {
		t.Fatalf("Applied = %#v, want one migration", report.Applied)
	}
	if got := report.Applied[0]; got.Version != 1 || got.Name != "create_node_meta" {
		t.Fatalf("Applied[0] = %#v, want version 1/create_node_meta", got)
	}
	if report.CurrentVersion != 1 {
		t.Fatalf("CurrentVersion = %d, want 1", report.CurrentVersion)
	}

	if got := migrationTableNames(t, db); len(got) != 2 || got[0] != "node_meta" || got[1] != "schema_migrations" {
		t.Fatalf("fresh user tables = %#v, want [node_meta schema_migrations]", got)
	}
}

func TestMigrateStateDB_SecondRunIsNoOp(t *testing.T) {
	db := openMigrationTestDB(t)

	if _, err := MigrateStateDB(db); err != nil {
		t.Fatalf("first MigrateStateDB() error = %v", err)
	}

	report, err := MigrateStateDB(db)
	if err != nil {
		t.Fatalf("second MigrateStateDB() error = %v", err)
	}
	if len(report.Applied) != 0 {
		t.Fatalf("second Applied = %#v, want empty", report.Applied)
	}
	if report.CurrentVersion != 1 {
		t.Fatalf("second CurrentVersion = %d, want 1", report.CurrentVersion)
	}
}

func TestMigrateStateDB_ReopenPreservesVersionAndNodeMetaData(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "state.db")
	first := openMigrationTestDBAt(t, dbPath)
	if _, err := MigrateStateDB(first); err != nil {
		t.Fatalf("first MigrateStateDB() error = %v", err)
	}
	if _, err := first.Exec(`INSERT INTO node_meta (key, value) VALUES ('manual.key', 'kept')`); err != nil {
		t.Fatalf("insert manual node_meta row: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close first database: %v", err)
	}

	reopened := openMigrationTestDBAt(t, dbPath)
	report, err := MigrateStateDB(reopened)
	if err != nil {
		t.Fatalf("reopened MigrateStateDB() error = %v", err)
	}
	if len(report.Applied) != 0 || report.CurrentVersion != 1 {
		t.Fatalf("reopened report = %#v, want no-op/current 1", report)
	}

	var value string
	if err := reopened.QueryRow(`SELECT value FROM node_meta WHERE key = 'manual.key'`).Scan(&value); err != nil {
		t.Fatalf("read manual node_meta row: %v", err)
	}
	if value != "kept" {
		t.Fatalf("manual node_meta value = %q, want kept", value)
	}
	if got := migrationTableNames(t, reopened); len(got) != 2 || got[0] != "node_meta" || got[1] != "schema_migrations" {
		t.Fatalf("reopened user tables = %#v, want [node_meta schema_migrations]", got)
	}
}

func TestMigrateStateDB_RejectsRecordedVersionWithDifferentName(t *testing.T) {
	db := openMigrationTestDB(t)
	if _, err := db.Exec(`
		CREATE TABLE schema_migrations (
			version INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		INSERT INTO schema_migrations (version, name) VALUES (1, 'different_name');
	`); err != nil {
		t.Fatalf("seed conflicting migration metadata: %v", err)
	}

	_, err := MigrateStateDB(db)
	if err == nil {
		t.Fatal("MigrateStateDB() error = nil, want version/name conflict")
	}
	assertNodeMigrationCode(t, err, CodeMigrationConflict)
	if tableExists(t, db, "node_meta") {
		t.Fatal("node_meta exists after version/name conflict")
	}
}

func TestMigrateStateDB_RollsBackSchemaAndMetadataOnFailureAndCanRetry(t *testing.T) {
	db := openMigrationTestDB(t)
	if _, err := db.Exec(`
		CREATE TABLE schema_migrations (
			version INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TRIGGER reject_node_migration_record
		BEFORE INSERT ON schema_migrations
		BEGIN
			SELECT RAISE(ABORT, 'forced migration metadata failure');
		END;
	`); err != nil {
		t.Fatalf("seed failing migration metadata: %v", err)
	}

	report, err := MigrateStateDB(db)
	if err == nil {
		t.Fatal("MigrateStateDB() error = nil, want migration failure")
	}
	if len(report.Applied) != 0 || report.CurrentVersion != 0 {
		t.Fatalf("failed report = %#v, want no applied/current 0", report)
	}
	var migrationErr *MigrationError
	if !errors.As(err, &migrationErr) {
		t.Fatalf("error type = %T, want *MigrationError", err)
	}
	if migrationErr.Version != 1 || migrationErr.Name != "create_node_meta" {
		t.Fatalf("MigrationError = %+v, want version 1/create_node_meta", migrationErr)
	}
	if !strings.Contains(err.Error(), "forced migration metadata failure") {
		t.Fatalf("error = %q, want trigger cause", err)
	}
	assertNodeMigrationCause(t, err)
	if tableExists(t, db, "node_meta") {
		t.Fatal("node_meta exists after failed migration rollback")
	}
	if got := countAppliedMigration(t, db, 1); got != 0 {
		t.Fatalf("version 1 metadata rows after rollback = %d, want 0", got)
	}

	if _, err := db.Exec(`DROP TRIGGER reject_node_migration_record`); err != nil {
		t.Fatalf("remove failing migration trigger: %v", err)
	}
	retry, err := MigrateStateDB(db)
	if err != nil {
		t.Fatalf("retry MigrateStateDB() error = %v", err)
	}
	if len(retry.Applied) != 1 || retry.Applied[0].Version != 1 || retry.Applied[0].Name != "create_node_meta" || retry.CurrentVersion != 1 {
		t.Fatalf("retry report = %#v, want v1/create_node_meta/current 1", retry)
	}
}

func TestMigrateStateDB_RejectsNilAndClosedDatabaseWithNodeCause(t *testing.T) {
	_, err := MigrateStateDB(nil)
	if err == nil {
		t.Fatal("MigrateStateDB(nil) error = nil")
	}
	assertNodeMigrationCause(t, err)

	db := openMigrationTestDB(t)
	if err := db.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}
	_, err = MigrateStateDB(db)
	if err == nil {
		t.Fatal("MigrateStateDB(closed) error = nil")
	}
	assertNodeMigrationCause(t, err)
}

func openMigrationTestDB(t *testing.T) *sql.DB {
	t.Helper()
	return openMigrationTestDBAt(t, filepath.Join(t.TempDir(), "state.db"))
}

func openMigrationTestDBAt(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("sql.Open(%q): %v", path, err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func migrationTableNames(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.Query(`
		SELECT name
		FROM sqlite_master
		WHERE type = 'table' AND name NOT LIKE 'sqlite_%'
		ORDER BY name
	`)
	if err != nil {
		t.Fatalf("list migration tables: %v", err)
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan migration table: %v", err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read migration tables: %v", err)
	}
	return names
}

func tableExists(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&count); err != nil {
		t.Fatalf("check table %q: %v", name, err)
	}
	return count == 1
}

func countAppliedMigration(t *testing.T, db *sql.DB, version int) int {
	t.Helper()
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, version).Scan(&count); err != nil {
		t.Fatalf("count migration version %d: %v", version, err)
	}
	return count
}

func assertNodeMigrationCode(t *testing.T, err error, want derrors.Code) {
	t.Helper()
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error type = %T, want *DomainError: %v", err, err)
	}
	if domainErr.Code != want {
		t.Fatalf("error code = %q, want %q", domainErr.Code, want)
	}
}

func assertNodeMigrationCause(t *testing.T, err error) {
	t.Helper()
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error type = %T, want *DomainError: %v", err, err)
	}
	if !strings.HasPrefix(string(domainErr.Code), "node.") {
		t.Fatalf("error code = %q, want Node namespace", domainErr.Code)
	}
	if domainErr.Err == nil {
		t.Fatalf("error did not retain cause: %v", err)
	}
	if strings.TrimSpace(fmt.Sprint(domainErr.Err)) == "" {
		t.Fatalf("retained cause is empty: %v", err)
	}
}
