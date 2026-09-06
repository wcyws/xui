package backup_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/wcyws/xui/internal/controller/backup"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	_ "modernc.org/sqlite"
)

func TestControllerBackupControllerPassesExactInputsAndKeepsSuccessfulArtifact(t *testing.T) {
	ctx := context.WithValue(context.Background(), backupContextKey("request"), "value")
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	root := t.TempDir()
	var calls int
	var gotContext context.Context
	var gotDB *sql.DB
	var gotDestination string

	provider := func(gotCtx context.Context, gotDBInput *sql.DB, destination string) (storecore.BackupInfo, error) {
		calls++
		gotContext = gotCtx
		gotDB = gotDBInput
		gotDestination = destination
		writeSQLiteSnapshot(t, destination)
		return storecore.BackupInfo{Path: destination}, nil
	}

	artifact, err := backup.NewController(db, root, backup.Provider(provider)).BackupController(ctx)
	if err != nil {
		t.Fatalf("BackupController() error = %v", err)
	}
	if calls != 1 {
		t.Fatalf("provider calls = %d, want 1", calls)
	}
	if gotContext != ctx {
		t.Fatalf("provider context = %p, want exact %p", gotContext, ctx)
	}
	if gotDB != db {
		t.Fatalf("provider DB = %p, want exact %p", gotDB, db)
	}
	if gotDestination == "" || artifact.Path != gotDestination {
		t.Fatalf("artifact path = %q, provider destination = %q", artifact.Path, gotDestination)
	}
	if artifact.Filename != "controller-backup.db" {
		t.Fatalf("artifact filename = %q, want stable controller-backup.db", artifact.Filename)
	}
	if artifact.MediaType != "application/vnd.sqlite3" {
		t.Fatalf("artifact media type = %q, want application/vnd.sqlite3", artifact.MediaType)
	}
	info, err := os.Stat(artifact.Path)
	if err != nil {
		t.Fatalf("artifact stat error = %v", err)
	}
	if info.Size() == 0 {
		t.Fatal("artifact is empty")
	}
	if _, err := os.Stat(filepath.Dir(artifact.Path)); err != nil {
		t.Fatalf("successful temporary directory stat error = %v", err)
	}

	if err := os.RemoveAll(filepath.Dir(artifact.Path)); err != nil {
		t.Fatalf("consumer cleanup error = %v", err)
	}
	if _, err := os.Stat(artifact.Path); !os.IsNotExist(err) {
		t.Fatalf("artifact after consumer cleanup error = %v, want not exists", err)
	}
}

func TestControllerBackupControllerReturnsProviderFailureAndRemovesTemporaryDirectory(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	root := t.TempDir()
	providerCause := &providerFailure{message: "provider failure"}
	var calls int
	var destination string
	provider := func(_ context.Context, _ *sql.DB, gotDestination string) (storecore.BackupInfo, error) {
		calls++
		destination = gotDestination
		if err := os.WriteFile(gotDestination, []byte("partial snapshot"), 0o600); err != nil {
			t.Fatalf("write partial snapshot: %v", err)
		}
		return storecore.BackupInfo{}, fmt.Errorf("backup provider: %w", providerCause)
	}

	artifact, err := backup.NewController(db, root, backup.Provider(provider)).BackupController(context.Background())
	if err == nil {
		t.Fatal("BackupController() error = nil, want provider failure")
	}
	if !errors.Is(err, providerCause) {
		t.Fatalf("error = %v, want errors.Is(providerCause)", err)
	}
	var gotCause *providerFailure
	if !errors.As(err, &gotCause) || gotCause != providerCause {
		t.Fatalf("error = %v, want providerFailure cause %p", err, providerCause)
	}
	if artifact != (backup.Artifact{}) {
		t.Fatalf("artifact = %#v, want zero Artifact", artifact)
	}
	if calls != 1 {
		t.Fatalf("provider calls = %d, want 1", calls)
	}
	if destination == "" {
		t.Fatal("provider destination is empty")
	}
	if _, err := os.Stat(filepath.Dir(destination)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("failed temporary directory stat error = %v, want fs.ErrNotExist", err)
	}
}

func TestControllerBackupControllerRejectsUnreadableNoOpProvider(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	root := t.TempDir()
	var destination string
	provider := func(_ context.Context, _ *sql.DB, gotDestination string) (storecore.BackupInfo, error) {
		destination = gotDestination
		if err := os.WriteFile(gotDestination, []byte("SQLite format 3\x00"), 0o600); err != nil {
			t.Fatalf("write fake provider output: %v", err)
		}
		return storecore.BackupInfo{Path: gotDestination}, nil
	}

	artifact, err := backup.NewController(db, root, backup.Provider(provider)).BackupController(context.Background())
	if err == nil {
		t.Fatal("BackupController() error = nil, want non-SQLite output failure")
	}
	if artifact != (backup.Artifact{}) {
		t.Fatalf("artifact = %#v, want zero Artifact", artifact)
	}
	if destination == "" {
		t.Fatal("provider destination is empty")
	}
	if _, err := os.Stat(filepath.Dir(destination)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("invalid temporary directory stat error = %v, want fs.ErrNotExist", err)
	}
}

func TestControllerBackupControllerUsesRealProviderAndUniqueTemporaryDirectories(t *testing.T) {
	ctx := context.Background()
	sourcePath := filepath.Join(t.TempDir(), "controller.db")
	db, err := sql.Open("sqlite", sourcePath)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.ExecContext(ctx, `CREATE TABLE provider_probe (value TEXT NOT NULL)`); err != nil {
		t.Fatalf("create provider_probe error = %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO provider_probe (value) VALUES ('real-provider')`); err != nil {
		t.Fatalf("insert provider_probe error = %v", err)
	}

	controller := backup.NewController(db, t.TempDir(), backup.Provider(storecore.BackupControllerDB))
	first, err := controller.BackupController(ctx)
	if err != nil {
		t.Fatalf("first BackupController() error = %v", err)
	}
	second, err := controller.BackupController(ctx)
	if err != nil {
		t.Fatalf("second BackupController() error = %v", err)
	}
	firstDirectory := filepath.Dir(first.Path)
	secondDirectory := filepath.Dir(second.Path)
	if firstDirectory == secondDirectory {
		t.Fatalf("backup directories = %q and %q, want unique directories", firstDirectory, secondDirectory)
	}
	if first.Filename != second.Filename || first.MediaType != second.MediaType {
		t.Fatalf("artifact metadata changed: first=%#v second=%#v", first, second)
	}

	snapshot, err := sql.Open("sqlite", first.Path)
	if err != nil {
		t.Fatalf("open first snapshot error = %v", err)
	}
	t.Cleanup(func() { _ = snapshot.Close() })
	var value string
	if err := snapshot.QueryRowContext(ctx, `SELECT value FROM provider_probe`).Scan(&value); err != nil {
		t.Fatalf("query first snapshot error = %v", err)
	}
	if value != "real-provider" {
		t.Fatalf("snapshot provider_probe value = %q, want real-provider", value)
	}
}

func writeSQLiteSnapshot(t *testing.T, path string) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("provider sql.Open() error = %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE provider_probe (value TEXT NOT NULL)`); err != nil {
		_ = db.Close()
		t.Fatalf("provider create table error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("provider database close error = %v", err)
	}
}

type backupContextKey string

type providerFailure struct {
	message string
}

func (e *providerFailure) Error() string { return e.message }
