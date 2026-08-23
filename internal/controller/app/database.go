// Package app owns Controller process composition and lifecycle seams.
package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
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

// ControllerConfig is the PM00-owned configuration shared by the process
// configuration loader and Controller database opener.
type ControllerConfig struct {
	DatabasePath         string
	DatabaseBusyTimeout  time.Duration
	HTTPEnabled          bool
	HTTPBindAddress      string
	HTTPPort             int
	HTTPSEnabled         bool
	HTTPSBindAddress     string
	HTTPSPort            int
	HTTPSCertificateFile string
	HTTPSPrivateKeyFile  string
	SecretKeyFile        string
	SecretKeyValue       string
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

	db, err := sql.Open("sqlite", sqliteDSN(cfg.DatabasePath, cfg.DatabaseBusyTimeout.Milliseconds()))
	if err != nil {
		return nil, dbOpenFailure("open", cfg, err)
	}

	closeOnFailure := func(phase string, cause error) (*sql.DB, error) {
		if contextErr := ctx.Err(); contextErr != nil && !errors.Is(cause, contextErr) {
			cause = errors.Join(contextErr, cause)
		}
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
	if err := conn.Close(); err != nil {
		return closeOnFailure("configure_close", err)
	}

	if _, err := storecore.NewHealthChecker(db).Health(ctx); err != nil {
		return closeOnFailure("health", err)
	}

	slog.InfoContext(ctx, EventAppDBOpen, "database_path", cfg.DatabasePath)
	return db, nil
}

func sqliteDSN(path string, busyTimeoutMS int64) string {
	separator := "?"
	if strings.Contains(path, "?") {
		separator = "&"
	}
	pragma := url.QueryEscape("busy_timeout=" + strconv.FormatInt(busyTimeoutMS, 10))
	foreignKeys := url.QueryEscape("foreign_keys=ON")
	return path + separator + "_pragma=" + pragma + "&_pragma=" + foreignKeys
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
