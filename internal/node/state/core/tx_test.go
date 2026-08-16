package core

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

func TestWithStateTx_SuccessCommitsAtomicallyVisibleState(t *testing.T) {
	db, path := openStateTxTestDB(t)
	observer := openStateTxObserver(t, path)
	createStateTxValuesTable(t, db)

	const (
		key   = "node.id"
		value = "node-1"
	)
	if err := WithStateTx(db, func(tx *sql.Tx) error {
		if _, err := tx.Exec(
			`INSERT INTO state_tx_values (key, value) VALUES (?, ?)`,
			key,
			value,
		); err != nil {
			return err
		}

		var visibleValue string
		if err := tx.QueryRow(
			`SELECT value FROM state_tx_values WHERE key = ?`,
			key,
		).Scan(&visibleValue); err != nil {
			return err
		}
		if visibleValue != value {
			return fmt.Errorf("transaction value = %q, want %q", visibleValue, value)
		}

		var outsideCount int
		if err := observer.QueryRow(
			`SELECT COUNT(*) FROM state_tx_values WHERE key = ?`,
			key,
		).Scan(&outsideCount); err != nil {
			return err
		}
		if outsideCount != 0 {
			return fmt.Errorf("uncommitted row visible outside transaction: count=%d", outsideCount)
		}
		return nil
	}); err != nil {
		t.Fatalf("WithStateTx() error = %v", err)
	}

	var got string
	if err := observer.QueryRow(
		`SELECT value FROM state_tx_values WHERE key = ?`,
		key,
	).Scan(&got); err != nil {
		t.Fatalf("read committed value: %v", err)
	}
	if got != value {
		t.Fatalf("committed value = %q, want %q", got, value)
	}
}

func TestWithStateTx_CallbackFailureRollsBackAndRetainsCauses(t *testing.T) {
	db, _ := openStateTxTestDB(t)
	createStateTxValuesTable(t, db)
	callbackCause := &stateTxCallbackError{message: "callback cause"}

	err := WithStateTx(db, func(tx *sql.Tx) error {
		if _, err := tx.Exec(
			`INSERT INTO state_tx_values (key, value) VALUES (?, ?)`,
			"rollback-key",
			"not-visible",
		); err != nil {
			return err
		}
		return fmt.Errorf("callback wrapper: %w", callbackCause)
	})
	assertStateTransactionError(t, err, "callback")
	if !errors.Is(err, callbackCause) {
		t.Fatalf("errors.Is(err, callbackCause) = false: %v", err)
	}
	var gotCallbackCause *stateTxCallbackError
	if !errors.As(err, &gotCallbackCause) || gotCallbackCause != callbackCause {
		t.Fatalf("errors.As(err, *stateTxCallbackError) = %v, got %v", gotCallbackCause != nil, gotCallbackCause)
	}

	var count int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM state_tx_values WHERE key = ?`,
		"rollback-key",
	).Scan(&count); err != nil {
		t.Fatalf("read rolled-back row: %v", err)
	}
	if count != 0 {
		t.Fatalf("rolled-back row count = %d, want 0", count)
	}

	if _, err := db.Exec(
		`INSERT INTO state_tx_values (key, value) VALUES (?, ?)`,
		"after-callback-failure",
		"usable",
	); err != nil {
		t.Fatalf("caller-owned DB after callback failure: %v", err)
	}
}

func TestWithStateTx_CallbackRollbackFailureRetainsBothCauses(t *testing.T) {
	db, _ := openStateTxTestDB(t)
	createStateTxValuesTable(t, db)
	callbackCause := &stateTxCallbackError{message: "callback cause"}

	err := WithStateTx(db, func(tx *sql.Tx) error {
		if err := tx.Rollback(); err != nil {
			t.Fatalf("tx.Rollback() in callback: %v", err)
		}
		return callbackCause
	})
	assertStateTransactionError(t, err, "callback")
	if !errors.Is(err, callbackCause) {
		t.Fatalf("errors.Is(err, callbackCause) = false: %v", err)
	}
	if !errors.Is(err, sql.ErrTxDone) {
		t.Fatalf("errors.Is(err, sql.ErrTxDone) = false: %v", err)
	}

	if _, err := db.Exec(
		`INSERT INTO state_tx_values (key, value) VALUES (?, ?)`,
		"after-rollback-failure",
		"usable",
	); err != nil {
		t.Fatalf("caller-owned DB after rollback failure: %v", err)
	}
}

func TestWithStateTx_PanicRollsBackAndPreservesValue(t *testing.T) {
	db, _ := openStateTxTestDB(t)
	createStateTxValuesTable(t, db)
	panicValue := &stateTxPanic{message: "panic sentinel"}

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = WithStateTx(db, func(tx *sql.Tx) error {
			if _, err := tx.Exec(
				`INSERT INTO state_tx_values (key, value) VALUES (?, ?)`,
				"panic-key",
				"rolled-back",
			); err != nil {
				t.Fatalf("insert before panic: %v", err)
			}
			panic(panicValue)
		})
	}()

	if recovered != panicValue {
		t.Fatalf("recovered panic = %v, want original value %v", recovered, panicValue)
	}

	var count int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM state_tx_values WHERE key = ?`,
		"panic-key",
	).Scan(&count); err != nil {
		t.Fatalf("read rolled-back row: %v", err)
	}
	if count != 0 {
		t.Fatalf("rolled-back row count = %d, want 0", count)
	}

	if _, err := db.Exec(
		`INSERT INTO state_tx_values (key, value) VALUES (?, ?)`,
		"after-panic",
		"usable",
	); err != nil {
		t.Fatalf("caller-owned DB after panic: %v", err)
	}
}

func TestWithStateTx_CommitFailureLeavesNoPartialWriteAndDBRemainsUsable(t *testing.T) {
	db, _ := openStateTxTestDB(t)
	if _, err := db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		t.Fatalf("enable foreign keys: %v", err)
	}
	var foreignKeys int
	if err := db.QueryRow(`PRAGMA foreign_keys`).Scan(&foreignKeys); err != nil {
		t.Fatalf("read foreign_keys pragma: %v", err)
	}
	if foreignKeys != 1 {
		t.Fatalf("foreign_keys = %d, want 1", foreignKeys)
	}
	if _, err := db.Exec(`
		CREATE TABLE state_tx_parent (id INTEGER PRIMARY KEY);
		CREATE TABLE state_tx_child (
			id INTEGER PRIMARY KEY,
			parent_id INTEGER NOT NULL,
			FOREIGN KEY(parent_id) REFERENCES state_tx_parent(id)
				DEFERRABLE INITIALLY DEFERRED
		);`); err != nil {
		t.Fatalf("create deferred-constraint fixture: %v", err)
	}

	err := WithStateTx(db, func(tx *sql.Tx) error {
		_, err := tx.Exec(
			`INSERT INTO state_tx_child (id, parent_id) VALUES (?, ?)`,
			1,
			404,
		)
		return err
	})
	assertStateTransactionError(t, err, "commit")
	if errors.Is(err, sql.ErrTxDone) {
		t.Fatalf("commit error unexpectedly includes synthetic sql.ErrTxDone: %v", err)
	}
	if !strings.Contains(strings.ToLower(err.Error()), "foreign") {
		t.Fatalf("commit error = %q, want retained foreign-key cause", err)
	}

	var childCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM state_tx_child`).Scan(&childCount); err != nil {
		t.Fatalf("read rolled-back child rows: %v", err)
	}
	if childCount != 0 {
		t.Fatalf("rolled-back child count = %d, want 0", childCount)
	}

	if _, err := db.Exec(`INSERT INTO state_tx_parent (id) VALUES (?)`, 404); err != nil {
		t.Fatalf("caller-owned DB parent write after commit failure: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO state_tx_child (id, parent_id) VALUES (?, ?)`, 2, 404); err != nil {
		t.Fatalf("caller-owned DB child write after commit failure: %v", err)
	}
}

func TestWithStateTx_BeginFailureRetainsCause(t *testing.T) {
	db, _ := openStateTxTestDB(t)
	if err := db.Close(); err != nil {
		t.Fatalf("close test DB: %v", err)
	}

	called := false
	err := WithStateTx(db, func(*sql.Tx) error {
		called = true
		return nil
	})
	assertStateTransactionError(t, err, "begin")
	if called {
		t.Fatal("callback called after begin failure")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Err == nil {
		t.Fatalf("begin error cause = %v, want retained cause", domainErr)
	}
}

type stateTxCallbackError struct {
	message string
}

func (e *stateTxCallbackError) Error() string {
	return e.message
}

type stateTxPanic struct {
	message string
}

func (e *stateTxPanic) String() string {
	return e.message
}

func assertStateTransactionError(t *testing.T, err error, phase string) *derrors.DomainError {
	t.Helper()
	if err == nil {
		t.Fatal("error = nil, want transaction failure")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("errors.As(err, *DomainError) = false: %v", err)
	}
	if domainErr.Code != CodeStateTransactionFailed {
		t.Fatalf("error code = %q, want %q", domainErr.Code, CodeStateTransactionFailed)
	}
	if domainErr.Op != stateTransactionOp {
		t.Fatalf("error op = %q, want %q", domainErr.Op, stateTransactionOp)
	}
	if domainErr.Err == nil {
		t.Fatalf("error cause = nil, want primary cause")
	}
	if got := transactionErrorContext(domainErr, "event"); got != EventStateTransaction {
		t.Fatalf("error event = %q, want %q", got, EventStateTransaction)
	}
	if got := transactionErrorContext(domainErr, "phase"); got != phase {
		t.Fatalf("error phase = %q, want %q", got, phase)
	}
	return domainErr
}

func transactionErrorContext(err *derrors.DomainError, key string) string {
	for _, pair := range err.Context {
		if pair.Key == key {
			return pair.Value
		}
	}
	return ""
}

func openStateTxTestDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "state.db")
	db, err := OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB(%q): %v", path, err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	return db, path
}

func openStateTxObserver(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB observer(%q): %v", path, err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func createStateTxValuesTable(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(`
		CREATE TABLE state_tx_values (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)`); err != nil {
		t.Fatalf("create state transaction fixture: %v", err)
	}
}
