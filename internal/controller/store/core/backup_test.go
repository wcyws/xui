package core_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	clientsmigrations "github.com/wcyws/xui/migrations/controller/clients"
	credentialsmigrations "github.com/wcyws/xui/migrations/controller/credentials"
	nodesmigrations "github.com/wcyws/xui/migrations/controller/nodes"
	_ "modernc.org/sqlite"
)

func TestBackupControllerDB_CapturesCurrentWALSnapshot(t *testing.T) {
	ctx := context.Background()
	sourcePath := filepath.Join(t.TempDir(), "controller.db")
	source := openBackupTestDB(t, sourcePath)
	configureBackupWAL(t, source)

	if _, err := storecore.NewMigrator(source, currentControllerMigrations()).Migrate(ctx); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	checkpointBackupWAL(t, source)

	const beforeID = "client-before-backup"
	insertBackupClient(t, source, beforeID)
	assertWALContainsCommittedChanges(t, sourcePath)

	rawCopyPath := filepath.Join(t.TempDir(), "raw-copy.db")
	copyBackupFile(t, sourcePath, rawCopyPath)
	rawCopy := openBackupTestDB(t, rawCopyPath)
	if got := backupClientCount(t, rawCopy, beforeID); got != 0 {
		t.Fatalf("raw database-file copy client count = %d, want 0 for WAL-only row", got)
	}

	destinationPath := filepath.Join(t.TempDir(), "snapshot.db")
	logBuffer := captureBackupLogs(t)
	info, err := storecore.BackupControllerDB(ctx, source, destinationPath)
	if err != nil {
		t.Fatalf("BackupControllerDB() error = %v", err)
	}
	if info.Path != destinationPath {
		t.Fatalf("BackupInfo.Path = %q, want %q", info.Path, destinationPath)
	}
	if !bytes.Contains(logBuffer.Bytes(), []byte("DB_BACKUP_DONE")) {
		t.Fatalf("backup log = %q, want DB_BACKUP_DONE", logBuffer.String())
	}

	const afterID = "client-after-backup"
	insertBackupClient(t, source, afterID)
	if err := source.PingContext(ctx); err != nil {
		t.Fatalf("source PingContext() after backup = %v", err)
	}
	if got := backupClientCount(t, source, afterID); got != 1 {
		t.Fatalf("source client count after backup = %d, want 1", got)
	}

	destination := openBackupTestDB(t, destinationPath)
	assertCurrentMigrationSnapshot(t, destination)
	if got := backupClientCount(t, destination, beforeID); got != 1 {
		t.Fatalf("snapshot client count before backup = %d, want 1", got)
	}
	if got := backupClientCount(t, destination, afterID); got != 0 {
		t.Fatalf("snapshot client count after backup = %d, want 0", got)
	}
}

func TestBackupControllerDB_RejectsDestinationsWithoutDamagingSource(t *testing.T) {
	ctx := context.Background()
	source := openBackupTestDB(t, filepath.Join(t.TempDir(), "controller.db"))
	configureBackupWAL(t, source)
	if _, err := source.Exec(`CREATE TABLE source_probe (value TEXT NOT NULL)`); err != nil {
		t.Fatalf("create source_probe: %v", err)
	}
	if _, err := source.Exec(`INSERT INTO source_probe (value) VALUES ('initial')`); err != nil {
		t.Fatalf("insert initial source row: %v", err)
	}

	logBuffer := captureBackupLogs(t)
	existingPath := filepath.Join(t.TempDir(), "existing.db")
	existingBytes := []byte("destination must remain byte-for-byte unchanged")
	if err := os.WriteFile(existingPath, existingBytes, 0o600); err != nil {
		t.Fatalf("write existing destination: %v", err)
	}

	if _, err := storecore.BackupControllerDB(ctx, source, existingPath); err == nil {
		t.Fatal("BackupControllerDB(existing) error = nil, want conflict")
	} else {
		assertBackupDomainCode(t, err, storecore.CodeBackupConflict)
		if !errors.Is(err, fs.ErrExist) {
			t.Fatalf("BackupControllerDB(existing) error = %v, want errors.Is(..., fs.ErrExist)", err)
		}
		var pathErr *os.PathError
		if !errors.As(err, &pathErr) {
			t.Fatalf("BackupControllerDB(existing) error = %T, want *os.PathError cause", err)
		}
	}
	if got, err := os.ReadFile(existingPath); err != nil {
		t.Fatalf("read existing destination: %v", err)
	} else if !bytes.Equal(got, existingBytes) {
		t.Fatalf("existing destination changed from %q to %q", existingBytes, got)
	}
	if bytes.Contains(logBuffer.Bytes(), []byte("DB_BACKUP_DONE")) {
		t.Fatal("existing-destination failure emitted DB_BACKUP_DONE")
	}
	assertSourceProbeUsable(t, source, "after-existing-destination-failure")

	logBuffer.Reset()
	invalidPath := filepath.Join(t.TempDir(), "missing-parent", "snapshot.db")
	if _, err := storecore.BackupControllerDB(ctx, source, invalidPath); err == nil {
		t.Fatal("BackupControllerDB(invalid) error = nil, want invalid-destination error")
	} else {
		assertBackupDomainCode(t, err, storecore.CodeBackupInvalid)
		if !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("BackupControllerDB(invalid) error = %v, want errors.Is(..., fs.ErrNotExist)", err)
		}
		var pathErr *os.PathError
		if !errors.As(err, &pathErr) {
			t.Fatalf("BackupControllerDB(invalid) error = %T, want *os.PathError cause", err)
		}
	}
	if _, err := os.Stat(invalidPath); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("invalid destination stat error = %v, want fs.ErrNotExist", err)
	}
	if bytes.Contains(logBuffer.Bytes(), []byte("DB_BACKUP_DONE")) {
		t.Fatal("invalid-destination failure emitted DB_BACKUP_DONE")
	}
	assertSourceProbeUsable(t, source, "after-invalid-destination-failure")
}

func TestBackupControllerDB_RemovesDestinationWhenSourceCannotBeOpened(t *testing.T) {
	source := openBackupTestDB(t, filepath.Join(t.TempDir(), "controller.db"))
	if err := source.Close(); err != nil {
		t.Fatalf("close source: %v", err)
	}

	destinationPath := filepath.Join(t.TempDir(), "partial.db")
	if _, err := storecore.BackupControllerDB(context.Background(), source, destinationPath); err == nil {
		t.Fatal("BackupControllerDB(closed source) error = nil, want failure")
	} else {
		assertBackupDomainCode(t, err, storecore.CodeBackupFailed)
		if !strings.Contains(err.Error(), "sql: database is closed") {
			t.Fatalf("BackupControllerDB(closed source) error = %v, want closed-source cause", err)
		}
	}
	if _, err := os.Stat(destinationPath); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("partial destination stat error = %v, want fs.ErrNotExist", err)
	}
}

func currentControllerMigrations() []storecore.Migration {
	var migrations []storecore.Migration
	migrations = append(migrations, credentialsmigrations.Definitions()...)
	migrations = append(migrations, nodesmigrations.Definitions()...)
	migrations = append(migrations, clientsmigrations.Definitions()...)
	return migrations
}

func openBackupTestDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("sql.Open(%q): %v", path, err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func configureBackupWAL(t *testing.T, db *sql.DB) {
	t.Helper()
	conn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatalf("db.Conn(): %v", err)
	}
	defer conn.Close()

	var mode string
	if err := conn.QueryRowContext(context.Background(), "PRAGMA journal_mode = WAL").Scan(&mode); err != nil {
		t.Fatalf("configure journal_mode=WAL: %v", err)
	}
	if mode != "wal" {
		t.Fatalf("configured journal_mode = %q, want wal", mode)
	}
	if _, err := conn.ExecContext(context.Background(), "PRAGMA wal_autocheckpoint = 0"); err != nil {
		t.Fatalf("configure wal_autocheckpoint=0: %v", err)
	}
}

func checkpointBackupWAL(t *testing.T, db *sql.DB) {
	t.Helper()
	conn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatalf("db.Conn(): %v", err)
	}
	defer conn.Close()

	var busy, log, checkpointed int
	if err := conn.QueryRowContext(context.Background(), "PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &log, &checkpointed); err != nil {
		t.Fatalf("checkpoint WAL: %v", err)
	}
	if busy != 0 {
		t.Fatalf("checkpoint WAL busy = %d, want 0", busy)
	}
	if _, err := conn.ExecContext(context.Background(), "PRAGMA wal_autocheckpoint = 0"); err != nil {
		t.Fatalf("reconfigure wal_autocheckpoint=0: %v", err)
	}
}

func insertBackupClient(t *testing.T, db *sql.DB, id string) {
	t.Helper()
	_, err := db.Exec(`
		INSERT INTO clients (
			id, name, email, vless_uuid, hy2_auth, xray_user_stat_identity,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, id, id+"@example.test", id+"-vless", id+"-hy2", id+"-stat", "2026-09-01T00:00:00Z", "2026-09-01T00:00:00Z")
	if err != nil {
		t.Fatalf("insert client %q: %v", id, err)
	}
}

func backupClientCount(t *testing.T, db *sql.DB, id string) int {
	t.Helper()
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM clients WHERE id = ?`, id).Scan(&count); err != nil {
		t.Fatalf("count client %q: %v", id, err)
	}
	return count
}

func assertCurrentMigrationSnapshot(t *testing.T, db *sql.DB) {
	t.Helper()
	rows, err := db.Query(`SELECT version, name FROM schema_migrations ORDER BY version`)
	if err != nil {
		t.Fatalf("query schema_migrations: %v", err)
	}
	defer rows.Close()

	want := []struct {
		version int
		name    string
	}{
		{credentialsmigrations.SSHCredentialsMigrationVersion, credentialsmigrations.SSHCredentialsMigrationName},
		{nodesmigrations.NodesMigrationVersion, nodesmigrations.NodesMigrationName},
		{clientsmigrations.ClientsMigrationVersion, clientsmigrations.ClientsMigrationName},
		{clientsmigrations.NodeClientBindingsMigrationVersion, clientsmigrations.NodeClientBindingsMigrationName},
		{nodesmigrations.NodeSSHHostKeysMigrationVersion, nodesmigrations.NodeSSHHostKeysMigrationName},
	}
	for i, expected := range want {
		if !rows.Next() {
			t.Fatalf("schema_migrations ended at row %d, want %#v", i, want)
		}
		var version int
		var name string
		if err := rows.Scan(&version, &name); err != nil {
			t.Fatalf("scan schema_migrations row %d: %v", i, err)
		}
		if version != expected.version || name != expected.name {
			t.Fatalf("schema_migrations row %d = (%d, %q), want (%d, %q)", i, version, name, expected.version, expected.name)
		}
	}
	if rows.Next() {
		t.Fatal("schema_migrations contains more rows than current migrations")
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read schema_migrations: %v", err)
	}
}

func assertSourceProbeUsable(t *testing.T, db *sql.DB, value string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO source_probe (value) VALUES (?)`, value); err != nil {
		t.Fatalf("source write %q: %v", value, err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM source_probe`).Scan(&count); err != nil {
		t.Fatalf("source read after %q: %v", value, err)
	}
	if count < 2 {
		t.Fatalf("source row count after %q = %d, want at least 2", value, count)
	}
}

func assertWALContainsCommittedChanges(t *testing.T, sourcePath string) {
	t.Helper()
	info, err := os.Stat(sourcePath + "-wal")
	if err != nil {
		t.Fatalf("stat source WAL: %v", err)
	}
	if info.Size() == 0 {
		t.Fatal("source WAL is empty, want committed WAL-only changes")
	}
}

func copyBackupFile(t *testing.T, sourcePath, destinationPath string) {
	t.Helper()
	source, err := os.Open(sourcePath)
	if err != nil {
		t.Fatalf("open raw-copy source: %v", err)
	}
	defer source.Close()
	destination, err := os.OpenFile(destinationPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		t.Fatalf("create raw-copy destination: %v", err)
	}
	if _, err := io.Copy(destination, source); err != nil {
		destination.Close()
		t.Fatalf("copy raw database file: %v", err)
	}
	if err := destination.Close(); err != nil {
		t.Fatalf("close raw-copy destination: %v", err)
	}
}

func captureBackupLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	previous := slog.Default()
	buffer := new(bytes.Buffer)
	slog.SetDefault(slog.New(slog.NewTextHandler(buffer, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return buffer
}

func assertBackupDomainCode(t *testing.T, err error, want derrors.Code) {
	t.Helper()
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %T, want *DomainError", err)
	}
	if domainErr.Code != want {
		t.Fatalf("error code = %q, want %q", domainErr.Code, want)
	}
}
