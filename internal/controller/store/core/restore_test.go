package core_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	core "github.com/wcyws/xui/internal/controller/store/core"
)

func TestControllerRestoreRetainsOriginalOnRealReopenFailure(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	path := filepath.Join(root, "controller.db")
	cfg := app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second}
	db, err := app.OpenControllerDB(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE marker(value TEXT);INSERT INTO marker VALUES('original')`); err != nil {
		t.Fatal(err)
	}
	copyPath := filepath.Join(root, "original-snapshot.db")
	if _, err := core.BackupControllerDB(ctx, db, copyPath); err != nil {
		t.Fatal(err)
	}
	candidate := filepath.Join(root, "candidate.db")
	if _, err := core.BackupControllerDB(ctx, db, candidate); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	retained := filepath.Join(root, "retained")
	if err := os.Mkdir(retained, 0700); err != nil {
		t.Fatal(err)
	}
	if err := core.RestoreControllerDB(path, candidate, retained); err != nil {
		t.Fatal(err)
	}
	// A real filesystem conflict makes SQLite's normal WAL open fail. This
	// verifies original-file recovery without replacing Open with a fake.
	if err := os.Mkdir(path+"-wal", 0700); err != nil {
		t.Fatal(err)
	}
	if reopened, err := app.OpenControllerDB(ctx, cfg); err == nil {
		reopened.Close()
		t.Fatal("WAL-directory conflict did not fail the real reopen")
	}
	if err := core.RecoverControllerDB(path, copyPath, retained); err != nil {
		t.Fatal(err)
	}
	db, err = app.OpenControllerDB(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var value string
	if err := db.QueryRow(`SELECT value FROM marker`).Scan(&value); err != nil || value != "original" {
		t.Fatalf("original data: %q %v", value, err)
	}
	for _, file := range []string{copyPath, filepath.Join(retained, "previous.db"), filepath.Join(retained, "failed.db"), filepath.Join(retained, "failed.db-wal")} {
		if _, err := os.Stat(file); err != nil {
			t.Fatalf("original/failure material lost: %s %v", file, err)
		}
	}
}
