package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	_ "modernc.org/sqlite"
)

func TestHealthChecker_ReportsConfiguredSQLiteHealthAndLeavesDatabaseUntouched(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "controller.db")
	db := openHealthTestDB(t, dbPath)
	configureHealthConnection(t, db, true, 2500)

	if _, err := db.Exec(`CREATE TABLE business_probe (id INTEGER PRIMARY KEY, value TEXT NOT NULL)`); err != nil {
		t.Fatalf("create business_probe: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO business_probe (id, value) VALUES (1, 'keep me')`); err != nil {
		t.Fatalf("insert business_probe: %v", err)
	}

	wantSchema := healthSchemaSnapshot(t, db, "sqlite_master")
	wantTempSchema := healthSchemaSnapshot(t, db, "sqlite_temp_master")
	wantBusiness := healthBusinessRows(t, db)
	wantUserVersion := healthUserVersion(t, db)

	got, err := NewHealthChecker(db).Health(context.Background())
	if err != nil {
		t.Fatalf("Health() error = %v", err)
	}
	if !got.Ready {
		t.Fatalf("Health() = %#v, want Ready=true", got)
	}
	if got.JournalMode != "wal" {
		t.Fatalf("JournalMode = %q, want wal", got.JournalMode)
	}
	if got.BusyTimeoutMS != 2500 {
		t.Fatalf("BusyTimeoutMS = %d, want 2500", got.BusyTimeoutMS)
	}

	if gotSchema := healthSchemaSnapshot(t, db, "sqlite_master"); !reflect.DeepEqual(gotSchema, wantSchema) {
		t.Fatalf("sqlite_master changed: got %#v, want %#v", gotSchema, wantSchema)
	}
	if gotTempSchema := healthSchemaSnapshot(t, db, "sqlite_temp_master"); !reflect.DeepEqual(gotTempSchema, wantTempSchema) {
		t.Fatalf("sqlite_temp_master changed: got %#v, want %#v", gotTempSchema, wantTempSchema)
	}
	if gotBusiness := healthBusinessRows(t, db); !reflect.DeepEqual(gotBusiness, wantBusiness) {
		t.Fatalf("business data changed: got %#v, want %#v", gotBusiness, wantBusiness)
	}
	if gotUserVersion := healthUserVersion(t, db); gotUserVersion != wantUserVersion {
		t.Fatalf("user_version changed: got %d, want %d", gotUserVersion, wantUserVersion)
	}
	if healthSchemaHasName(t, db, "sqlite_master", "schema_migrations") {
		t.Fatal("Health() created schema_migrations")
	}
}

func TestHealthChecker_SucceedsAfterDatabaseReopen(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "controller.db")
	db := openHealthTestDB(t, dbPath)
	configureHealthConnection(t, db, true, 1800)
	if _, err := NewHealthChecker(db).Health(context.Background()); err != nil {
		t.Fatalf("initial Health() error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}

	reopened := openHealthTestDB(t, dbPath)
	configureHealthConnection(t, reopened, true, 1800)
	got, err := NewHealthChecker(reopened).Health(context.Background())
	if err != nil {
		t.Fatalf("reopened Health() error = %v", err)
	}
	if !got.Ready || got.JournalMode != "wal" || got.BusyTimeoutMS != 1800 {
		t.Fatalf("reopened Health() = %#v, want ready wal/1800", got)
	}
}

func TestHealthChecker_RejectsUnhealthyDatabaseStates(t *testing.T) {
	t.Run("journal_mode_not_wal", func(t *testing.T) {
		db := openHealthTestDB(t, filepath.Join(t.TempDir(), "controller.db"))
		configureHealthConnection(t, db, false, 1000)

		got, err := NewHealthChecker(db).Health(context.Background())
		assertHealthFailure(t, got, err, "journal_mode")
		if got.JournalMode == "wal" {
			t.Fatal("JournalMode = wal, want configured non-WAL database")
		}
	})

	t.Run("busy_timeout_zero", func(t *testing.T) {
		db := openHealthTestDB(t, filepath.Join(t.TempDir(), "controller.db"))
		configureHealthConnection(t, db, true, 0)

		got, err := NewHealthChecker(db).Health(context.Background())
		assertHealthFailure(t, got, err, "busy_timeout")
		if got.JournalMode != "wal" {
			t.Fatalf("JournalMode = %q, want wal before busy_timeout failure", got.JournalMode)
		}
		if got.BusyTimeoutMS != 0 {
			t.Fatalf("BusyTimeoutMS = %d, want 0", got.BusyTimeoutMS)
		}
	})

	t.Run("read_only", func(t *testing.T) {
		dbPath := filepath.Join(t.TempDir(), "controller.db")
		writable := openHealthTestDB(t, dbPath)
		configureHealthConnection(t, writable, true, 2200)
		if _, err := writable.Exec(`CREATE TABLE business_probe (value TEXT NOT NULL)`); err != nil {
			t.Fatalf("create business_probe: %v", err)
		}
		if err := writable.Close(); err != nil {
			t.Fatalf("close writable DB: %v", err)
		}

		readOnly := openHealthReadOnlyTestDB(t, dbPath)
		configureHealthConnection(t, readOnly, false, 2200)
		got, err := NewHealthChecker(readOnly).Health(context.Background())
		assertHealthFailure(t, got, err, "read_write")
	})

	t.Run("closed", func(t *testing.T) {
		db := openHealthTestDB(t, filepath.Join(t.TempDir(), "controller.db"))
		if err := db.Close(); err != nil {
			t.Fatalf("close DB: %v", err)
		}

		got, err := NewHealthChecker(db).Health(context.Background())
		assertHealthFailure(t, got, err, "ping")
	})
}

func TestHealthChecker_PreCanceledContextDoesNotOpenDatabase(t *testing.T) {
	cases := []struct {
		name string
		ctx  context.Context
		want error
	}{
		{
			name: "canceled",
			ctx: func() context.Context {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return ctx
			}(),
			want: context.Canceled,
		},
		{
			name: "deadline_exceeded",
			ctx: func() context.Context {
				ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
				cancel()
				return ctx
			}(),
			want: context.DeadlineExceeded,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dbPath := filepath.Join(t.TempDir(), "must-not-be-created.db")
			db, err := sql.Open("sqlite", dbPath)
			if err != nil {
				t.Fatalf("sql.Open(%q): %v", dbPath, err)
			}
			db.SetMaxOpenConns(1)
			t.Cleanup(func() { _ = db.Close() })

			got, err := NewHealthChecker(db).Health(tc.ctx)
			assertHealthFailure(t, got, err, "ping")
			if !errors.Is(err, tc.want) {
				t.Fatalf("Health() error = %v, want errors.Is(..., %v)", err, tc.want)
			}
			if _, statErr := os.Stat(dbPath); !errors.Is(statErr, fs.ErrNotExist) {
				t.Fatalf("database stat error = %v, want fs.ErrNotExist", statErr)
			}
		})
	}
}

func TestHealthChecker_RejectsNilInputs(t *testing.T) {
	cases := []struct {
		name string
		call func() (DBHealth, error)
	}{
		{
			name: "nil_context",
			call: func() (DBHealth, error) {
				return NewHealthChecker(nil).Health(nil)
			},
		},
		{
			name: "nil_checker",
			call: func() (DBHealth, error) {
				var checker *HealthChecker
				return checker.Health(context.Background())
			},
		},
		{
			name: "nil_database",
			call: func() (DBHealth, error) {
				return NewHealthChecker(nil).Health(context.Background())
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.call()
			assertHealthFailure(t, got, err, "ping")
		})
	}
}

func TestHealthFailureKeepsOuterCodeWhenCauseIsDomainError(t *testing.T) {
	cause := derrors.Invalid("probe rejected", "sqlite.probe")
	err := healthFailure("read_write", cause)

	var outer *derrors.DomainError
	if !errors.As(err, &outer) {
		t.Fatalf("healthFailure() error = %T, want *DomainError", err)
	}
	if outer.Code != CodeDBUnhealthy {
		t.Fatalf("outer code = %q, want %q", outer.Code, CodeDBUnhealthy)
	}
	if !healthErrorHasContext(outer, "phase", "read_write") {
		t.Fatalf("outer context = %#v, want phase=read_write", outer.Context)
	}
	if !errors.Is(err, cause) {
		t.Fatalf("errors.Is(healthFailure(), cause) = false, want true")
	}
	var inner *derrors.DomainError
	if !errors.As(errors.Unwrap(err), &inner) {
		t.Fatalf("unwrapped cause = %T, want *DomainError", errors.Unwrap(err))
	}
	if inner.Code != derrors.CodeInvalid {
		t.Fatalf("inner code = %q, want %q", inner.Code, derrors.CodeInvalid)
	}
}

type healthSchemaObject struct {
	ObjectType string
	Name       string
	TableName  string
	SQL        string
}

type healthBusinessRow struct {
	ID    int
	Value string
}

func openHealthTestDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	return openHealthTestDBWithDSN(t, path)
}

func openHealthReadOnlyTestDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	return openHealthTestDBWithDSN(t, "file:"+path+"?mode=ro")
}

func openHealthTestDBWithDSN(t *testing.T, dsn string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("sql.Open(%q): %v", dsn, err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func configureHealthConnection(t *testing.T, db *sql.DB, wal bool, busyTimeoutMS int) {
	t.Helper()
	conn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatalf("db.Conn(): %v", err)
	}
	if wal {
		var mode string
		if err := conn.QueryRowContext(context.Background(), "PRAGMA journal_mode = WAL").Scan(&mode); err != nil {
			t.Fatalf("configure journal_mode=WAL: %v", err)
		}
		if mode != "wal" {
			t.Fatalf("configured journal_mode = %q, want wal", mode)
		}
	}
	if _, err := conn.ExecContext(context.Background(), fmt.Sprintf("PRAGMA busy_timeout = %d", busyTimeoutMS)); err != nil {
		t.Fatalf("configure busy_timeout=%d: %v", busyTimeoutMS, err)
	}
	if err := conn.Close(); err != nil {
		t.Fatalf("close configured connection: %v", err)
	}
}

func healthSchemaSnapshot(t *testing.T, db *sql.DB, schema string) []healthSchemaObject {
	t.Helper()
	rows, err := db.Query(`SELECT type, name, tbl_name, COALESCE(sql, '') FROM ` + schema + ` ORDER BY type, name`)
	if err != nil {
		t.Fatalf("query %s: %v", schema, err)
	}
	defer rows.Close()

	var objects []healthSchemaObject
	for rows.Next() {
		var object healthSchemaObject
		if err := rows.Scan(&object.ObjectType, &object.Name, &object.TableName, &object.SQL); err != nil {
			t.Fatalf("scan %s: %v", schema, err)
		}
		objects = append(objects, object)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read %s: %v", schema, err)
	}
	return objects
}

func healthBusinessRows(t *testing.T, db *sql.DB) []healthBusinessRow {
	t.Helper()
	rows, err := db.Query(`SELECT id, value FROM business_probe ORDER BY id`)
	if err != nil {
		t.Fatalf("query business_probe: %v", err)
	}
	defer rows.Close()

	var result []healthBusinessRow
	for rows.Next() {
		var row healthBusinessRow
		if err := rows.Scan(&row.ID, &row.Value); err != nil {
			t.Fatalf("scan business_probe: %v", err)
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read business_probe: %v", err)
	}
	return result
}

func healthUserVersion(t *testing.T, db *sql.DB) int {
	t.Helper()
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		t.Fatalf("query user_version: %v", err)
	}
	return version
}

func healthSchemaHasName(t *testing.T, db *sql.DB, schema, name string) bool {
	t.Helper()
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM `+schema+` WHERE name = ?`, name).Scan(&count); err != nil {
		t.Fatalf("check %s name %q: %v", schema, name, err)
	}
	return count != 0
}

func assertHealthFailure(t *testing.T, got DBHealth, err error, phase string) *derrors.DomainError {
	t.Helper()
	if err == nil {
		t.Fatalf("Health() = %#v, error = nil; want phase %q failure", got, phase)
	}
	if got.Ready {
		t.Fatalf("Health() = %#v, want Ready=false", got)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("Health() error = %T, want *DomainError", err)
	}
	if domainErr.Code != CodeDBUnhealthy {
		t.Fatalf("Health() error code = %q, want %q", domainErr.Code, CodeDBUnhealthy)
	}
	if !healthErrorHasContext(domainErr, "phase", phase) {
		t.Fatalf("Health() error context = %#v, want phase=%q", domainErr.Context, phase)
	}
	if domainErr.Err == nil {
		t.Fatal("Health() DomainError.Err = nil, want preserved cause")
	}
	return domainErr
}

func healthErrorHasContext(err *derrors.DomainError, key, value string) bool {
	for _, pair := range err.Context {
		if pair.Key == key && pair.Value == value {
			return true
		}
	}
	return false
}
