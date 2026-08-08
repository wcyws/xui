package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// CodeDBUnhealthy identifies a Controller database that cannot satisfy the
	// required SQLite readiness checks.
	CodeDBUnhealthy derrors.Code = "controller.db_unhealthy"
)

// DBHealth is the observed readiness state of the Controller SQLite database.
type DBHealth struct {
	Ready         bool
	JournalMode   string
	BusyTimeoutMS int
}

// HealthChecker checks one explicitly injected Controller database.
type HealthChecker struct {
	db *sql.DB
}

// NewHealthChecker constructs a health checker for db.
func NewHealthChecker(db *sql.DB) *HealthChecker {
	return &HealthChecker{db: db}
}

// Health verifies the liveness and write-read-rollback behavior of the
// Controller SQLite database on one reserved database connection.
func (h *HealthChecker) Health(ctx context.Context) (DBHealth, error) {
	var health DBHealth

	if ctx == nil {
		return health, healthFailure("ping", errors.New("context must not be nil"))
	}
	if err := ctx.Err(); err != nil {
		return health, healthFailure("ping", err)
	}
	if h == nil || h.db == nil {
		return health, healthFailure("ping", errors.New("database must not be nil"))
	}

	conn, err := h.db.Conn(ctx)
	if err != nil {
		return health, healthFailure("ping", err)
	}
	defer conn.Close()

	if err := conn.PingContext(ctx); err != nil {
		return health, healthFailure("ping", err)
	}

	if err := conn.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&health.JournalMode); err != nil {
		return health, healthFailure("journal_mode", err)
	}
	health.JournalMode = strings.ToLower(strings.TrimSpace(health.JournalMode))
	if health.JournalMode != "wal" {
		return health, healthFailure(
			"journal_mode",
			fmt.Errorf("journal_mode=%q, want wal", health.JournalMode),
		)
	}

	if err := conn.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&health.BusyTimeoutMS); err != nil {
		return health, healthFailure("busy_timeout", err)
	}
	if health.BusyTimeoutMS <= 0 {
		return health, healthFailure(
			"busy_timeout",
			fmt.Errorf("busy_timeout=%d, want a positive timeout", health.BusyTimeoutMS),
		)
	}

	if err := healthReadWriteProbe(ctx, conn); err != nil {
		return health, healthFailure("read_write", err)
	}

	health.Ready = true
	return health, nil
}

func healthReadWriteProbe(ctx context.Context, conn *sql.Conn) (err error) {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		rollbackErr := tx.Rollback()
		if rollbackErr == nil || errors.Is(rollbackErr, sql.ErrTxDone) {
			return
		}
		if err == nil {
			err = rollbackErr
			return
		}
		err = errors.Join(err, rollbackErr)
	}()

	var currentUserVersion int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&currentUserVersion); err != nil {
		return err
	}
	probeUserVersion := 1
	if currentUserVersion == probeUserVersion {
		probeUserVersion = 2
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", probeUserVersion)); err != nil {
		return err
	}

	var observedUserVersion int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&observedUserVersion); err != nil {
		return err
	}
	if observedUserVersion != probeUserVersion {
		return fmt.Errorf("health probe user_version=%d, want %d", observedUserVersion, probeUserVersion)
	}
	return nil
}

func healthFailure(phase string, cause error) error {
	if cause == nil {
		cause = errors.New("unknown database health failure")
	}
	return derrors.New(CodeDBUnhealthy, "controller database is unhealthy").
		WithOp("core.HealthChecker.Health").
		WithContext("phase", phase).
		WithWrap(cause)
}
