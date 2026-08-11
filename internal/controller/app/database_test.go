package app

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

func TestOpenControllerDB_OpensConfiguredSQLiteDatabase(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "controller.db")
	db, err := OpenControllerDB(context.Background(), ControllerConfig{
		DatabasePath:        dbPath,
		DatabaseBusyTimeout: 1750 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	health, err := storecore.NewHealthChecker(db).Health(context.Background())
	if err != nil {
		t.Fatalf("Health() error = %v", err)
	}
	if !health.Ready || health.JournalMode != "wal" || health.BusyTimeoutMS != 1750 {
		t.Fatalf("Health() = %#v, want ready wal/1750", health)
	}
	var migrationTableCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE name = 'schema_migrations'`).Scan(&migrationTableCount); err != nil {
		t.Fatalf("inspect schema: %v", err)
	}
	if migrationTableCount != 0 {
		t.Fatal("OpenControllerDB() ran migrations")
	}
}

func TestOpenControllerDB_AppliesBusyTimeoutToReplacementConnections(t *testing.T) {
	db, err := OpenControllerDB(context.Background(), ControllerConfig{
		DatabasePath:        filepath.Join(t.TempDir(), "controller.db"),
		DatabaseBusyTimeout: 1650 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	db.SetConnMaxLifetime(time.Nanosecond)
	time.Sleep(time.Millisecond)
	health, err := storecore.NewHealthChecker(db).Health(context.Background())
	if err != nil {
		t.Fatalf("Health() on replacement connection error = %v", err)
	}
	if health.BusyTimeoutMS != 1650 {
		t.Fatalf("replacement BusyTimeoutMS = %d, want 1650", health.BusyTimeoutMS)
	}
}

func TestOpenControllerDB_EnablesForeignKeysPerConnectionAndAfterReopen(t *testing.T) {
	ctx := context.Background()
	cfg := ControllerConfig{
		DatabasePath:        filepath.Join(t.TempDir(), "controller.db"),
		DatabaseBusyTimeout: time.Second,
	}

	db, err := OpenControllerDB(ctx, cfg)
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}

	firstConn, err := db.Conn(ctx)
	if err != nil {
		_ = db.Close()
		t.Fatalf("acquire first connection: %v", err)
	}
	secondConn, err := db.Conn(ctx)
	if err != nil {
		_ = firstConn.Close()
		_ = db.Close()
		t.Fatalf("acquire second connection: %v", err)
	}
	assertForeignKeysEnabled(t, firstConn, "first connection")
	assertForeignKeysEnabled(t, secondConn, "second connection")
	if err := secondConn.Close(); err != nil {
		t.Fatalf("close second connection: %v", err)
	}
	if err := firstConn.Close(); err != nil {
		t.Fatalf("close first connection: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial database: %v", err)
	}

	reopened, err := OpenControllerDB(ctx, cfg)
	if err != nil {
		t.Fatalf("reopen OpenControllerDB() error = %v", err)
	}
	firstConn, err = reopened.Conn(ctx)
	if err != nil {
		_ = reopened.Close()
		t.Fatalf("acquire reopened first connection: %v", err)
	}
	secondConn, err = reopened.Conn(ctx)
	if err != nil {
		_ = firstConn.Close()
		_ = reopened.Close()
		t.Fatalf("acquire reopened second connection: %v", err)
	}
	assertForeignKeysEnabled(t, firstConn, "reopened first connection")
	assertForeignKeysEnabled(t, secondConn, "reopened second connection")
	if err := secondConn.Close(); err != nil {
		t.Fatalf("close reopened second connection: %v", err)
	}
	if err := firstConn.Close(); err != nil {
		t.Fatalf("close reopened first connection: %v", err)
	}
	if err := reopened.Close(); err != nil {
		t.Fatalf("close reopened database: %v", err)
	}
}

func assertForeignKeysEnabled(t *testing.T, conn *sql.Conn, name string) {
	t.Helper()
	var foreignKeys int
	if err := conn.QueryRowContext(context.Background(), "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
		t.Fatalf("query foreign_keys on %s: %v", name, err)
	}
	if foreignKeys != 1 {
		t.Fatalf("foreign_keys on %s = %d, want 1", name, foreignKeys)
	}
}

func TestOpenControllerDB_RejectsInvalidConfigurationBeforeOpening(t *testing.T) {
	cases := []struct {
		name string
		ctx  context.Context
		cfg  ControllerConfig
		want error
	}{
		{
			name: "nil context",
			cfg: ControllerConfig{
				DatabasePath:        filepath.Join(t.TempDir(), "nil-context.db"),
				DatabaseBusyTimeout: time.Second,
			},
		},
		{
			name: "canceled context",
			ctx: func() context.Context {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				return ctx
			}(),
			cfg: ControllerConfig{
				DatabasePath:        filepath.Join(t.TempDir(), "canceled.db"),
				DatabaseBusyTimeout: time.Second,
			},
			want: context.Canceled,
		},
		{
			name: "empty path",
			ctx:  context.Background(),
			cfg: ControllerConfig{
				DatabaseBusyTimeout: time.Second,
			},
		},
		{
			name: "zero timeout",
			ctx:  context.Background(),
			cfg: ControllerConfig{
				DatabasePath: filepath.Join(t.TempDir(), "zero-timeout.db"),
			},
		},
		{
			name: "sub-millisecond timeout",
			ctx:  context.Background(),
			cfg: ControllerConfig{
				DatabasePath:        filepath.Join(t.TempDir(), "short-timeout.db"),
				DatabaseBusyTimeout: time.Microsecond,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, err := OpenControllerDB(tc.ctx, tc.cfg)
			if db != nil {
				_ = db.Close()
				t.Fatal("OpenControllerDB() DB is non-nil on invalid input")
			}
			assertDBOpenFailure(t, err, "config", tc.want)
			if tc.cfg.DatabasePath != "" {
				if _, statErr := os.Stat(tc.cfg.DatabasePath); !errors.Is(statErr, os.ErrNotExist) {
					t.Fatalf("database path was touched: stat error = %v", statErr)
				}
			}
		})
	}
}

func TestOpenControllerDB_PreservesPathFailure(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "missing", "controller.db")
	db, err := OpenControllerDB(context.Background(), ControllerConfig{
		DatabasePath:        dbPath,
		DatabaseBusyTimeout: time.Second,
	})
	if db != nil {
		_ = db.Close()
		t.Fatal("OpenControllerDB() DB is non-nil on path failure")
	}
	assertDBOpenFailure(t, err, "connect", nil)
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Err == nil {
		t.Fatalf("path failure did not retain driver cause: %v", err)
	}
}

func TestOpenControllerDB_RejectsDatabaseThatCannotEnableWAL(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "delete-mode.db")
	seed, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open seed database: %v", err)
	}
	if _, err := seed.Exec(`CREATE TABLE seed (value TEXT NOT NULL)`); err != nil {
		t.Fatalf("create seed table: %v", err)
	}
	if err := seed.Close(); err != nil {
		t.Fatalf("close seed database: %v", err)
	}

	db, err := OpenControllerDB(context.Background(), ControllerConfig{
		DatabasePath:        "file:" + dbPath + "?mode=ro",
		DatabaseBusyTimeout: time.Second,
	})
	if db != nil {
		_ = db.Close()
		t.Fatal("OpenControllerDB() DB is non-nil when WAL cannot be enabled")
	}
	assertDBOpenFailure(t, err, "journal_mode", nil)
	assertNoOpenDatabaseDescriptors(t, dbPath)
}

func TestOpenControllerDB_EmitsStableReadyEvent(t *testing.T) {
	var output bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	dbPath := filepath.Join(t.TempDir(), "controller.db")
	db, err := OpenControllerDB(context.Background(), ControllerConfig{
		DatabasePath:        dbPath,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	got := output.String()
	if !strings.Contains(got, "msg="+EventAppDBOpen) || !strings.Contains(got, "database_path="+dbPath) {
		t.Fatalf("ready log = %q, want %s and database path", got, EventAppDBOpen)
	}
}

func TestOpenControllerDB_ClosesDatabaseAfterHealthFailure(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "controller.db")
	cfg := ControllerConfig{
		DatabasePath:        dbPath,
		DatabaseBusyTimeout: 1250 * time.Millisecond,
	}
	writable, err := OpenControllerDB(context.Background(), cfg)
	if err != nil {
		t.Fatalf("prepare writable database: %v", err)
	}
	if _, err := writable.Exec(`CREATE TABLE durable_value (value TEXT NOT NULL)`); err != nil {
		t.Fatalf("create durable_value: %v", err)
	}
	if err := writable.Close(); err != nil {
		t.Fatalf("close writable database: %v", err)
	}

	readOnlyCfg := cfg
	readOnlyCfg.DatabasePath = "file:" + dbPath + "?mode=ro"
	db, err := OpenControllerDB(context.Background(), readOnlyCfg)
	if db != nil {
		_ = db.Close()
		t.Fatal("OpenControllerDB() DB is non-nil after Health failure")
	}
	assertDBOpenFailure(t, err, "health", nil)
	if !errors.Is(err, derrors.New(storecore.CodeDBUnhealthy, "")) {
		t.Fatalf("Health cause is not retained: %v", err)
	}
	assertNoOpenDatabaseDescriptors(t, dbPath)
}

func TestOpenControllerDB_CancellationAfterOpenClosesDatabase(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "controller.db")
	cfg := ControllerConfig{
		DatabasePath:        dbPath,
		DatabaseBusyTimeout: 10 * time.Millisecond,
	}
	prepared, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("prepare database: %v", err)
	}
	if _, err := prepared.Exec(`CREATE TABLE seed (value TEXT NOT NULL)`); err != nil {
		t.Fatalf("seed database: %v", err)
	}
	if err := prepared.Close(); err != nil {
		t.Fatalf("close prepared database: %v", err)
	}

	blocker, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open blocker: %v", err)
	}
	blockerConn, err := blocker.Conn(context.Background())
	if err != nil {
		_ = blocker.Close()
		t.Fatalf("reserve blocker connection: %v", err)
	}
	if _, err := blockerConn.ExecContext(context.Background(), "BEGIN EXCLUSIVE"); err != nil {
		_ = blockerConn.Close()
		_ = blocker.Close()
		t.Fatalf("begin blocker transaction: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	db, err := OpenControllerDB(ctx, cfg)
	if db != nil {
		_ = db.Close()
		t.Fatal("OpenControllerDB() DB is non-nil after post-open cancellation")
	}
	assertDBOpenFailure(t, err, "journal_mode", context.DeadlineExceeded)

	if _, rollbackErr := blockerConn.ExecContext(context.Background(), "ROLLBACK"); rollbackErr != nil {
		t.Fatalf("rollback blocker: %v", rollbackErr)
	}
	if err := blockerConn.Close(); err != nil {
		t.Fatalf("close blocker connection: %v", err)
	}
	if err := blocker.Close(); err != nil {
		t.Fatalf("close blocker database: %v", err)
	}
	assertNoOpenDatabaseDescriptors(t, dbPath)
}

func TestOpenControllerDB_ReopenPreservesData(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "controller.db")
	cfg := ControllerConfig{
		DatabasePath:        dbPath,
		DatabaseBusyTimeout: 2100 * time.Millisecond,
	}
	db, err := OpenControllerDB(context.Background(), cfg)
	if err != nil {
		t.Fatalf("first OpenControllerDB() error = %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE durable_value (value TEXT NOT NULL)`); err != nil {
		t.Fatalf("create durable_value: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO durable_value (value) VALUES ('kept')`); err != nil {
		t.Fatalf("insert durable_value: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close first database: %v", err)
	}

	reopened, err := OpenControllerDB(context.Background(), cfg)
	if err != nil {
		t.Fatalf("second OpenControllerDB() error = %v", err)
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

func assertDBOpenFailure(t *testing.T, err error, wantPhase string, wantCause error) {
	t.Helper()
	if err == nil {
		t.Fatal("OpenControllerDB() error = nil")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error type = %T, want *errors.DomainError: %v", err, err)
	}
	if domainErr.Code != CodeDBOpenFailed {
		t.Fatalf("error code = %q, want %q", domainErr.Code, CodeDBOpenFailed)
	}
	if domainErr.Op != "app.OpenControllerDB" {
		t.Fatalf("error op = %q, want app.OpenControllerDB", domainErr.Op)
	}
	wantContext := map[string]string{
		"event": EventAppDBOpen,
		"phase": wantPhase,
	}
	for _, pair := range domainErr.Context {
		delete(wantContext, pair.Key)
	}
	if len(wantContext) != 0 {
		t.Fatalf("error context missing %#v: %#v", wantContext, domainErr.Context)
	}
	if wantCause != nil && !errors.Is(err, wantCause) {
		t.Fatalf("errors.Is(error, %v) = false: %v", wantCause, err)
	}
}
