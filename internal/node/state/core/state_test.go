package core

import (
	"bytes"
	"database/sql"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

func TestOpenStateDB_OpensFreshSQLiteWithWALAndExactBusyTimeout(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "state.db")
	db, err := OpenStateDB(dbPath)
	if err != nil {
		t.Fatalf("OpenStateDB(%q) error = %v", dbPath, err)
	}
	t.Cleanup(func() { _ = db.Close() })

	var journalMode string
	if err := db.QueryRow(`PRAGMA journal_mode`).Scan(&journalMode); err != nil {
		t.Fatalf("read journal_mode: %v", err)
	}
	if journalMode != "wal" {
		t.Fatalf("journal_mode = %q, want wal", journalMode)
	}

	var busyTimeoutMS int
	if err := db.QueryRow(`PRAGMA busy_timeout`).Scan(&busyTimeoutMS); err != nil {
		t.Fatalf("read busy_timeout: %v", err)
	}
	if busyTimeoutMS != 5000 {
		t.Fatalf("busy_timeout = %d, want 5000", busyTimeoutMS)
	}

	var schemaObjectCount int
	if err := db.QueryRow(`
		SELECT COUNT(*)
		FROM sqlite_master
		WHERE type IN ('table', 'index', 'view', 'trigger')
	`).Scan(&schemaObjectCount); err != nil {
		t.Fatalf("inspect fresh schema: %v", err)
	}
	if schemaObjectCount != 0 {
		t.Fatalf("fresh schema object count = %d, want 0", schemaObjectCount)
	}
}

func TestOpenStateDB_AppliesBusyTimeoutToReplacementConnection(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "state.db")
	db, err := OpenStateDB(dbPath)
	if err != nil {
		t.Fatalf("OpenStateDB(%q) error = %v", dbPath, err)
	}
	t.Cleanup(func() { _ = db.Close() })

	before := db.Stats().MaxIdleClosed
	db.SetMaxIdleConns(0)
	if after := db.Stats().MaxIdleClosed; after <= before {
		t.Fatalf("MaxIdleClosed after evicting initial connection = %d, want > %d", after, before)
	}

	var busyTimeoutMS int
	if err := db.QueryRow(`PRAGMA busy_timeout`).Scan(&busyTimeoutMS); err != nil {
		t.Fatalf("read replacement busy_timeout: %v", err)
	}
	if busyTimeoutMS != 5000 {
		t.Fatalf("replacement busy_timeout = %d, want 5000", busyTimeoutMS)
	}
}

func TestOpenStateDB_ReopenPreservesCallerData(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "state.db")
	first, err := OpenStateDB(dbPath)
	if err != nil {
		t.Fatalf("first OpenStateDB(%q) error = %v", dbPath, err)
	}
	if _, err := first.Exec(`CREATE TABLE durable_value (value TEXT NOT NULL)`); err != nil {
		_ = first.Close()
		t.Fatalf("create durable_value: %v", err)
	}
	if _, err := first.Exec(`INSERT INTO durable_value (value) VALUES ('kept')`); err != nil {
		_ = first.Close()
		t.Fatalf("insert durable_value: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close first database: %v", err)
	}

	reopened, err := OpenStateDB(dbPath)
	if err != nil {
		t.Fatalf("second OpenStateDB(%q) error = %v", dbPath, err)
	}
	t.Cleanup(func() { _ = reopened.Close() })

	var got string
	if err := reopened.QueryRow(`SELECT value FROM durable_value`).Scan(&got); err != nil {
		t.Fatalf("read durable_value: %v", err)
	}
	if got != "kept" {
		t.Fatalf("durable value = %q, want kept", got)
	}
}

func TestOpenStateDB_EmitsStableReadyEvent(t *testing.T) {
	var output bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	dbPath := filepath.Join(t.TempDir(), "state.db")
	db, err := OpenStateDB(dbPath)
	if err != nil {
		t.Fatalf("OpenStateDB(%q) error = %v", dbPath, err)
	}
	t.Cleanup(func() { _ = db.Close() })

	got := output.String()
	if !strings.Contains(got, "msg="+EventNodeDBOpen) || !strings.Contains(got, "path="+dbPath) {
		t.Fatalf("ready log = %q, want %s and database path", got, EventNodeDBOpen)
	}
}

func TestOpenStateDB_RejectsMissingParentAndClosesNewDatabase(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "missing", "state.db")
	db, err := OpenStateDB(dbPath)
	if db != nil {
		_ = db.Close()
		t.Fatal("OpenStateDB() returned a database on path failure")
	}
	assertStateDBOpenFailure(t, err, dbPath, "connect")
	assertNoOpenDatabaseDescriptors(t, dbPath)
}

func TestOpenStateDB_RejectsUnwritableParentAndClosesNewDatabase(t *testing.T) {
	parent := filepath.Join(t.TempDir(), "unwritable")
	if err := os.Mkdir(parent, 0o555); err != nil {
		t.Fatalf("mkdir unwritable parent: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o700) })
	dbPath := filepath.Join(parent, "state.db")

	db, err := OpenStateDB(dbPath)
	if db != nil {
		_ = db.Close()
		t.Fatal("OpenStateDB() returned a database on unwritable path failure")
	}
	assertStateDBOpenFailure(t, err, dbPath, "connect")
	assertNoOpenDatabaseDescriptors(t, dbPath)
}

func TestOpenStateDB_ClosesDatabaseAfterWALFailure(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "state.db")
	seed, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open seed database: %v", err)
	}
	if _, err := seed.Exec(`CREATE TABLE seed (value TEXT NOT NULL)`); err != nil {
		_ = seed.Close()
		t.Fatalf("create seed table: %v", err)
	}
	if err := seed.Close(); err != nil {
		t.Fatalf("close seed database: %v", err)
	}

	readOnlyPath := "file:" + dbPath + "?mode=ro"
	db, err := OpenStateDB(readOnlyPath)
	if db != nil {
		_ = db.Close()
		t.Fatal("OpenStateDB() returned a database when WAL could not be enabled")
	}
	assertStateDBOpenFailure(t, err, readOnlyPath, "journal_mode")
	assertNoOpenDatabaseDescriptors(t, dbPath)
}

func TestOpenStateDB_RejectsEmptyPathWithoutTouchingStorage(t *testing.T) {
	db, err := OpenStateDB("   ")
	if db != nil {
		_ = db.Close()
		t.Fatal("OpenStateDB() returned a database for an empty path")
	}
	assertStateDBOpenFailure(t, err, "   ", "config")
}

func assertStateDBOpenFailure(t *testing.T, err error, path, wantPhase string) *derrors.DomainError {
	t.Helper()
	if err == nil {
		t.Fatal("OpenStateDB() error = nil")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error type = %T, want *errors.DomainError: %v", err, err)
	}
	if domainErr.Code != CodeDBOpenFailed {
		t.Fatalf("error code = %q, want %q", domainErr.Code, CodeDBOpenFailed)
	}
	if domainErr.Op != "core.OpenStateDB" {
		t.Fatalf("error op = %q, want core.OpenStateDB", domainErr.Op)
	}
	wantContext := map[string]string{
		"event": EventNodeDBOpen,
		"phase": wantPhase,
		"path":  path,
	}
	for _, pair := range domainErr.Context {
		delete(wantContext, pair.Key)
		if pair.Key == "path" && pair.Value != path {
			t.Fatalf("path context = %q, want %q", pair.Value, path)
		}
	}
	if len(wantContext) != 0 {
		t.Fatalf("error context missing %#v: %#v", wantContext, domainErr.Context)
	}
	if domainErr.Err == nil {
		t.Fatalf("error did not retain underlying cause: %v", err)
	}
	return domainErr
}

func assertNoOpenDatabaseDescriptors(t *testing.T, dbPath string) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("file-descriptor resource check requires /proc on Linux")
	}
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Fatalf("read /proc/self/fd: %v", err)
	}
	for _, entry := range entries {
		target, err := os.Readlink(filepath.Join("/proc/self/fd", entry.Name()))
		if err != nil {
			continue
		}
		if strings.HasPrefix(target, dbPath) {
			t.Fatalf("database resource remains open after failure: fd %s -> %s", entry.Name(), target)
		}
	}
}
