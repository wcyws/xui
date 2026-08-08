// Package core owns the Node-local state database boundary.
package core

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
	_ "modernc.org/sqlite"
)

const (
	// EventNodeDBOpen is the stable debug event emitted after database readiness.
	EventNodeDBOpen = "NODE_DB_OPEN"

	// CodeDBOpenFailed identifies a Node state database that could not be
	// opened and proven ready for use.
	CodeDBOpenFailed derrors.Code = "node.db_open_failed"

	stateDBBusyTimeout   = 5 * time.Second
	stateDBBusyTimeoutMS = int64(stateDBBusyTimeout / time.Millisecond)
)

// OpenStateDB opens and configures the Node-local SQLite database, then proves
// the resulting connection policy before returning it to the caller.
func OpenStateDB(path string) (*sql.DB, error) {
	if strings.TrimSpace(path) == "" {
		return nil, stateDBOpenFailure("config", path, errors.New("database path must not be empty"))
	}

	db, err := sql.Open("sqlite", stateSQLiteDSN(path))
	if err != nil {
		if db != nil {
			_ = db.Close()
		}
		return nil, stateDBOpenFailure("open", path, err)
	}

	closeDatabaseOnFailure := func(phase string, cause error) (*sql.DB, error) {
		if closeErr := db.Close(); closeErr != nil {
			cause = errors.Join(cause, fmt.Errorf("close database after %s failure: %w", phase, closeErr))
		}
		return nil, stateDBOpenFailure(phase, path, cause)
	}

	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return closeDatabaseOnFailure("connect", err)
	}

	closeConnectionOnFailure := func(phase string, cause error) (*sql.DB, error) {
		if closeErr := conn.Close(); closeErr != nil {
			cause = errors.Join(cause, fmt.Errorf("close connection after %s failure: %w", phase, closeErr))
		}
		return closeDatabaseOnFailure(phase, cause)
	}

	if err := conn.PingContext(ctx); err != nil {
		return closeConnectionOnFailure("ping", err)
	}

	var journalMode string
	if err := conn.QueryRowContext(ctx, "PRAGMA journal_mode = WAL").Scan(&journalMode); err != nil {
		return closeConnectionOnFailure("journal_mode", err)
	}
	journalMode = strings.ToLower(strings.TrimSpace(journalMode))
	if journalMode != "wal" {
		return closeConnectionOnFailure(
			"journal_mode",
			fmt.Errorf("journal_mode=%q, want wal", journalMode),
		)
	}

	var busyTimeoutMS int64
	if err := conn.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&busyTimeoutMS); err != nil {
		return closeConnectionOnFailure("busy_timeout", err)
	}
	if busyTimeoutMS != stateDBBusyTimeoutMS {
		return closeConnectionOnFailure(
			"busy_timeout",
			fmt.Errorf("busy_timeout=%d, want %d", busyTimeoutMS, stateDBBusyTimeoutMS),
		)
	}

	if err := conn.Close(); err != nil {
		return closeDatabaseOnFailure("configure_close", err)
	}

	slog.Info(EventNodeDBOpen, "path", path)
	return db, nil
}

func stateSQLiteDSN(path string) string {
	separator := "?"
	if strings.Contains(path, "?") {
		separator = "&"
	}
	pragma := url.QueryEscape("busy_timeout=" + strconv.FormatInt(stateDBBusyTimeoutMS, 10))
	return path + separator + "_pragma=" + pragma
}

func stateDBOpenFailure(phase, path string, cause error) error {
	if cause == nil {
		cause = errors.New("unknown node database open failure")
	}
	return derrors.New(CodeDBOpenFailed, "node state database open failed").
		WithOp("core.OpenStateDB").
		WithContext(
			"event", EventNodeDBOpen,
			"phase", phase,
			"path", path,
		).
		WithWrap(cause)
}
