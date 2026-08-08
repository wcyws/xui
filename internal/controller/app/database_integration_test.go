package app_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
)

// TestControllerCallerCanOpenAndUseDatabase proves the process-composition
// caller can consume the public C00-F02 seam without internal package access.
func TestControllerCallerCanOpenAndUseDatabase(t *testing.T) {
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        filepath.Join(t.TempDir(), "controller.db"),
		DatabaseBusyTimeout: 900 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if _, err := db.Exec(`CREATE TABLE caller_probe (id INTEGER PRIMARY KEY)`); err != nil {
		t.Fatalf("caller database use: %v", err)
	}
}
