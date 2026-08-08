// Package app owns Controller process composition and lifecycle seams.
package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	_ "modernc.org/sqlite"
)

const (
	// EventAppDBOpen is the stable debug event emitted after database readiness.
	EventAppDBOpen = "APP_DB_OPEN"
	// CodeDBOpenFailed identifies a Controller database that could not be opened
	// and proven ready for use.
	CodeDBOpenFailed derrors.Code = "DB_OPEN_FAILED"
)

// ControllerConfig is the minimal PM00-owned configuration consumed while
// opening the Controller database.
type ControllerConfig struct {
	DatabasePath        string
	DatabaseBusyTimeout time.Duration
}

// OpenControllerDB opens and configures the Controller SQLite database, then
// proves the resulting connection policy through the store-core health seam.
func OpenControllerDB(ctx context.Context, cfg ControllerConfig) (*sql.DB, error) {
	if ctx == nil {
		return nil, dbOpenFailure("config", cfg, errors.New("context must not be nil"))
	}
	if err := ctx.Err(); err != nil {
		return nil, dbOpenFailure("config", cfg, err)
	}
	if strings.TrimSpace(cfg.DatabasePath) == "" {
		return nil, dbOpenFailure("config", cfg, errors.New("database path must not be empty"))
	}
	if cfg.DatabaseBusyTimeout.Milliseconds() <= 0 {
		return nil, dbOpenFailure("config", cfg, errors.New("database busy timeout must be at least one millisecond"))
	}

	db, err := sql.Open("sqlite", cfg.DatabasePath)
	if err != nil {
		return nil, dbOpenFailure("open", cfg, err)
	}
	// SQLite PRAGMA busy_timeout is connection-local. A single pooled
	// connection keeps the configured policy true for every caller of this DB.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	closeOnFailure := func(phase string, cause error) (*sql.DB, error) {
		if closeErr := db.Close(); closeErr != nil {
			cause = errors.Join(cause, fmt.Errorf("close database after %s failure: %w", phase, closeErr))
		}
		return nil, dbOpenFailure(phase, cfg, cause)
	}

	conn, err := db.Conn(ctx)
	if err != nil {
		return closeOnFailure("connect", err)
	}
	var journalMode string
	if err := conn.QueryRowContext(ctx, "PRAGMA journal_mode = WAL").Scan(&journalMode); err != nil {
		_ = conn.Close()
		return closeOnFailure("journal_mode", err)
	}
	if _, err := conn.ExecContext(ctx, fmt.Sprintf("PRAGMA busy_timeout = %d", cfg.DatabaseBusyTimeout.Milliseconds())); err != nil {
		_ = conn.Close()
		return closeOnFailure("busy_timeout", err)
	}
	if err := conn.Close(); err != nil {
		return closeOnFailure("configure_close", err)
	}

	if _, err := storecore.NewHealthChecker(db).Health(ctx); err != nil {
		return closeOnFailure("health", err)
	}

	slog.InfoContext(ctx, EventAppDBOpen, "database_path", cfg.DatabasePath)
	return db, nil
}

func dbOpenFailure(phase string, cfg ControllerConfig, cause error) error {
	if cause == nil {
		cause = errors.New("unknown database open failure")
	}
	return derrors.New(CodeDBOpenFailed, "controller database open failed").
		WithOp("app.OpenControllerDB").
		WithContext(
			"event", EventAppDBOpen,
			"phase", phase,
			"database_path", cfg.DatabasePath,
		).
		WithWrap(cause)
}
