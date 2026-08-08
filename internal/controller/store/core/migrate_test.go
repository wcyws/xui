package core

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	_ "modernc.org/sqlite"
)

func TestMigrator_MigrateAppliesInVersionOrderAndIsIdempotent(t *testing.T) {
	db := openTestDB(t, filepath.Join(t.TempDir(), "controller.db"))

	migrations := []Migration{
		{
			Version: 2,
			Name:    "insert_second",
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(`INSERT INTO migration_probe (value) VALUES ('second')`)
				return err
			},
		},
		{
			Version: 1,
			Name:    "create_probe",
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(`CREATE TABLE migration_probe (value TEXT NOT NULL)`)
				return err
			},
		},
	}

	report, err := NewMigrator(db, migrations).Migrate(context.Background())
	if err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	if want := []AppliedMigration{{Version: 1, Name: "create_probe"}, {Version: 2, Name: "insert_second"}}; !reflect.DeepEqual(report.Applied, want) {
		t.Fatalf("Applied = %#v, want %#v", report.Applied, want)
	}
	if report.CurrentVersion != 2 {
		t.Fatalf("CurrentVersion = %d, want 2", report.CurrentVersion)
	}

	var value string
	if err := db.QueryRow(`SELECT value FROM migration_probe`).Scan(&value); err != nil {
		t.Fatalf("read migration_probe: %v", err)
	}
	if value != "second" {
		t.Fatalf("migration_probe value = %q, want %q", value, "second")
	}

	report, err = NewMigrator(db, migrations).Migrate(context.Background())
	if err != nil {
		t.Fatalf("second Migrate() error = %v", err)
	}
	if len(report.Applied) != 0 {
		t.Fatalf("second Applied = %#v, want empty", report.Applied)
	}
	if report.CurrentVersion != 2 {
		t.Fatalf("second CurrentVersion = %d, want 2", report.CurrentVersion)
	}
}

func TestMigrator_MigrationFailureRollsBackCurrentItemAndPreservesContext(t *testing.T) {
	db := openTestDB(t, filepath.Join(t.TempDir(), "controller.db"))
	failure := errors.New("migration boom")

	migrations := []Migration{
		{
			Version: 1,
			Name:    "create_probe",
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(`CREATE TABLE migration_probe (value TEXT NOT NULL)`)
				return err
			},
		},
		{
			Version: 2,
			Name:    "failing_insert",
			Up: func(tx *sql.Tx) error {
				if _, err := tx.Exec(`INSERT INTO migration_probe (value) VALUES ('rolled back')`); err != nil {
					return err
				}
				return failure
			},
		},
	}

	report, err := NewMigrator(db, migrations).Migrate(context.Background())
	if err == nil {
		t.Fatal("Migrate() error = nil, want failure")
	}
	if !errors.Is(err, failure) {
		t.Fatalf("Migrate() error = %v, want wrapped failure", err)
	}
	var migrationErr *MigrationError
	if !errors.As(err, &migrationErr) {
		t.Fatalf("Migrate() error type = %T, want *MigrationError", err)
	}
	if migrationErr.Version != 2 || migrationErr.Name != "failing_insert" {
		t.Fatalf("MigrationError = %+v, want version 2/name failing_insert", migrationErr)
	}
	if !strings.Contains(err.Error(), "migration boom") {
		t.Fatalf("Migrate() error = %q, want cause text", err)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("Migrate() error = %T, want PM00 DomainError in chain", err)
	}
	if !hasContext(domainErr, "version", "2") || !hasContext(domainErr, "name", "failing_insert") {
		t.Fatalf("DomainError.Context = %#v, want version/name", domainErr.Context)
	}
	if len(report.Applied) != 1 || report.Applied[0].Version != 1 || report.CurrentVersion != 1 {
		t.Fatalf("failure report = %#v, want v1 applied/current", report)
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM migration_probe`).Scan(&count); err != nil {
		t.Fatalf("count migration_probe rows: %v", err)
	}
	if count != 0 {
		t.Fatalf("migration_probe rows = %d, want 0 after rollback", count)
	}
	if count = countApplied(t, db, 2); count != 0 {
		t.Fatalf("schema_migrations version 2 count = %d, want 0", count)
	}

	fixed := append([]Migration(nil), migrations[:1]...)
	fixed = append(fixed, Migration{
		Version: 2,
		Name:    "failing_insert",
		Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(`INSERT INTO migration_probe (value) VALUES ('committed')`)
			return err
		},
	})
	retry, err := NewMigrator(db, fixed).Migrate(context.Background())
	if err != nil {
		t.Fatalf("retry Migrate() error = %v", err)
	}
	if len(retry.Applied) != 1 || retry.Applied[0].Version != 2 || retry.CurrentVersion != 2 {
		t.Fatalf("retry report = %#v, want v2 applied/current", retry)
	}
}

func TestMigrator_RejectsDuplicateOrInvalidVersionsBeforeWriting(t *testing.T) {
	t.Run("duplicate", func(t *testing.T) {
		db := openTestDB(t, filepath.Join(t.TempDir(), "controller.db"))
		called := false
		migrations := []Migration{
			{Version: 1, Name: "one", Up: func(*sql.Tx) error { called = true; return nil }},
			{Version: 1, Name: "another_one", Up: func(*sql.Tx) error { called = true; return nil }},
		}

		_, err := NewMigrator(db, migrations).Migrate(context.Background())
		if err == nil {
			t.Fatal("Migrate() error = nil, want duplicate-version error")
		}
		assertDomainCode(t, err, CodeMigrationConflict)
		if called {
			t.Fatal("migration Up called for invalid list")
		}
		if metadataTableExists(t, db) {
			t.Fatal("schema_migrations exists after duplicate rejection")
		}
	})

	t.Run("non-positive", func(t *testing.T) {
		db := openTestDB(t, filepath.Join(t.TempDir(), "controller.db"))
		called := false
		migrations := []Migration{{Version: 0, Name: "zero", Up: func(*sql.Tx) error { called = true; return nil }}}

		_, err := NewMigrator(db, migrations).Migrate(context.Background())
		if err == nil {
			t.Fatal("Migrate() error = nil, want invalid-version error")
		}
		assertDomainCode(t, err, CodeMigrationInvalid)
		if called {
			t.Fatal("migration Up called for invalid list")
		}
		if metadataTableExists(t, db) {
			t.Fatal("schema_migrations exists after invalid-version rejection")
		}
	})
}

func TestMigrator_RespectsCancellationAndPersistsAcrossReopen(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "controller.db")
	db := openTestDB(t, dbPath)
	migrations := []Migration{{
		Version: 1,
		Name:    "create_probe",
		Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(`CREATE TABLE migration_probe (value TEXT NOT NULL)`)
			return err
		},
	}}

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := NewMigrator(db, migrations).Migrate(canceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled Migrate() error = %v, want context.Canceled", err)
	}
	if metadataTableExists(t, db) {
		t.Fatal("schema_migrations exists after canceled migration")
	}

	if _, err := NewMigrator(db, migrations).Migrate(context.Background()); err != nil {
		t.Fatalf("initial Migrate() error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close first DB: %v", err)
	}

	reopened := openTestDB(t, dbPath)
	report, err := NewMigrator(reopened, migrations).Migrate(context.Background())
	if err != nil {
		t.Fatalf("reopened Migrate() error = %v", err)
	}
	if len(report.Applied) != 0 || report.CurrentVersion != 1 {
		t.Fatalf("reopened report = %#v, want no-op/current 1", report)
	}
}

func openTestDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("sql.Open(%q): %v", path, err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func metadataTableExists(t *testing.T, db *sql.DB) bool {
	t.Helper()
	var name string
	err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'schema_migrations'`).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return false
	}
	if err != nil {
		t.Fatalf("inspect schema_migrations: %v", err)
	}
	return name == "schema_migrations"
}

func countApplied(t *testing.T, db *sql.DB, version int) int {
	t.Helper()
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, version).Scan(&count); err != nil {
		t.Fatalf("count schema_migrations version %d: %v", version, err)
	}
	return count
}

func hasContext(err *derrors.DomainError, key, value string) bool {
	for _, pair := range err.Context {
		if pair.Key == key && pair.Value == value {
			return true
		}
	}
	return false
}

func assertDomainCode(t *testing.T, err error, want derrors.Code) {
	t.Helper()
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %T, want *DomainError", err)
	}
	if domainErr.Code != want {
		t.Fatalf("error code = %q, want %q", domainErr.Code, want)
	}
}
