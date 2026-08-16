package core

import (
	"database/sql"
	"errors"
	"fmt"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// EventStateTransaction identifies the stable Node transaction diagnostic.
	EventStateTransaction = "NODE_STATE_TX"

	// CodeStateTransactionFailed identifies a failed Node state transaction.
	CodeStateTransactionFailed derrors.Code = "node.state_transaction_failed"

	stateTransactionOp = "core.WithStateTx"
)

// WithStateTx runs fn in one short transaction on the caller-owned db. It does
// not open, migrate, close, or otherwise configure db.
func WithStateTx(db *sql.DB, fn func(*sql.Tx) error) error {
	if db == nil {
		return stateTransactionFailure("begin", errors.New("database must not be nil"))
	}
	if fn == nil {
		return stateTransactionFailure("callback", errors.New("transaction callback must not be nil"))
	}

	tx, err := db.Begin()
	if err != nil {
		return stateTransactionFailure("begin", err)
	}
	defer func() {
		if panicValue := recover(); panicValue != nil {
			_ = tx.Rollback()
			panic(panicValue)
		}
	}()

	if err := fn(tx); err != nil {
		return rollbackStateTransaction(tx, err)
	}
	if err := tx.Commit(); err != nil {
		return stateTransactionFailure("commit", err)
	}
	return nil
}

func rollbackStateTransaction(tx *sql.Tx, primary error) error {
	if rollbackErr := tx.Rollback(); rollbackErr != nil {
		primary = errors.Join(primary, fmt.Errorf("rollback transaction: %w", rollbackErr))
	}
	return stateTransactionFailure("callback", primary)
}

func stateTransactionFailure(phase string, cause error) error {
	return derrors.New(CodeStateTransactionFailed, "node state transaction failed").
		WithOp(stateTransactionOp).
		WithContext("event", EventStateTransaction, "phase", phase).
		WithWrap(cause)
}
