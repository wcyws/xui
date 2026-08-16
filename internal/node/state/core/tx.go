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

	if err := fn(tx); err != nil {
		return rollbackStateTransaction(tx, "callback", err)
	}
	if err := tx.Commit(); err != nil {
		return rollbackStateTransaction(tx, "commit", err)
	}
	return nil
}

func rollbackStateTransaction(tx *sql.Tx, phase string, primary error) error {
	if rollbackErr := tx.Rollback(); rollbackErr != nil {
		primary = errors.Join(primary, fmt.Errorf("rollback transaction: %w", rollbackErr))
	}
	return stateTransactionFailure(phase, primary)
}

func stateTransactionFailure(phase string, cause error) error {
	if cause == nil {
		cause = errors.New("unknown node state transaction failure")
	}
	return derrors.New(CodeStateTransactionFailed, "node state transaction failed").
		WithOp(stateTransactionOp).
		WithContext("event", EventStateTransaction, "phase", phase).
		WithWrap(cause)
}
