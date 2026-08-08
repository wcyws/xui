package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"
)

// Transactor runs one caller-provided function inside one explicitly injected
// database transaction. It does not open databases, retry transactions, or
// create nested transaction scopes.
type Transactor struct {
	db *sql.DB
}

// NewTransactor constructs a transaction runner for db.
func NewTransactor(db *sql.DB) *Transactor {
	return &Transactor{db: db}
}

var transactorID atomic.Uint64

// WithTx begins one transaction, invokes fn, and commits only when fn returns
// nil and its context is still active. Any failed function or canceled
// context is rolled back. A panic is rolled back and repanicked unchanged.
func (t *Transactor) WithTx(ctx context.Context, fn func(*sql.Tx) error) (err error) {
	started := time.Now()
	txID := nextTransactorID()
	logContext := ctx
	if logContext == nil {
		logContext = context.Background()
	}
	defer func() {
		slog.Default().LogAttrs(
			logContext,
			slog.LevelInfo,
			"controller transaction completed",
			slog.String("tx_id", txID),
			slog.Duration("duration", time.Since(started)),
		)
	}()

	if ctx == nil {
		return errors.New("core.Transactor.WithTx: context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if t == nil || t.db == nil {
		return errors.New("core.Transactor.WithTx: database must not be nil")
	}
	if fn == nil {
		return errors.New("core.Transactor.WithTx: function must not be nil")
	}

	tx, err := t.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("core.Transactor.WithTx: begin transaction: %w", err)
	}

	defer func() {
		if panicValue := recover(); panicValue != nil {
			_ = tx.Rollback()
			panic(panicValue)
		}
	}()

	if err := ctx.Err(); err != nil {
		return rollbackTransactorTransaction(tx, err)
	}

	if err := fn(tx); err != nil {
		if contextErr := ctx.Err(); contextErr != nil && !errors.Is(err, contextErr) {
			err = errors.Join(err, contextErr)
		}
		return rollbackTransactorTransaction(tx, err)
	}
	if err := ctx.Err(); err != nil {
		return rollbackTransactorTransaction(tx, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("core.Transactor.WithTx: commit transaction: %w", err)
	}
	return nil
}

func nextTransactorID() string {
	return fmt.Sprintf("tx-%d", transactorID.Add(1))
}

func rollbackTransactorTransaction(tx *sql.Tx, cause error) error {
	rollbackErr := tx.Rollback()
	if rollbackErr == nil {
		return cause
	}
	return errors.Join(
		cause,
		fmt.Errorf("core.Transactor.WithTx: rollback transaction: %w", rollbackErr),
	)
}
