package core

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	_ "modernc.org/sqlite"
)

func TestTransactor_WithTxCommitsSQLiteAndPersistsAfterReopen(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "controller.db")
	db := openWithTxSQLiteDB(t, dbPath)
	if _, err := db.Exec(`CREATE TABLE entries (id INTEGER PRIMARY KEY, value TEXT NOT NULL UNIQUE)`); err != nil {
		t.Fatalf("create entries: %v", err)
	}

	err := NewTransactor(db).WithTx(context.Background(), func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO entries (id, value) VALUES (1, 'committed')`)
		return err
	})
	if err != nil {
		t.Fatalf("WithTx() error = %v", err)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened := openWithTxSQLiteDB(t, dbPath)
	var value string
	if err := reopened.QueryRow(`SELECT value FROM entries WHERE id = 1`).Scan(&value); err != nil {
		t.Fatalf("read committed row after reopen: %v", err)
	}
	if value != "committed" {
		t.Fatalf("committed value = %q, want %q", value, "committed")
	}
}

func TestTransactor_WithTxRollsBackFunctionErrorAndPreservesNotFoundCause(t *testing.T) {
	db := openWithTxSQLiteDB(t, filepath.Join(t.TempDir(), "controller.db"))
	if _, err := db.Exec(`CREATE TABLE entries (id INTEGER PRIMARY KEY, value TEXT NOT NULL)`); err != nil {
		t.Fatalf("create entries: %v", err)
	}
	cause := derrors.NotFound("entry does not exist", "core.test")

	err := NewTransactor(db).WithTx(context.Background(), func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO entries (id, value) VALUES (1, 'rolled back')`); err != nil {
			return err
		}
		return cause
	})
	if err == nil {
		t.Fatal("WithTx() error = nil, want function failure")
	}
	if !errors.Is(err, cause) {
		t.Fatalf("WithTx() error = %v, want original cause", err)
	}
	if !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("WithTx() error = %v, want not-found code", err)
	}
	var gotCause *derrors.DomainError
	if !errors.As(err, &gotCause) || gotCause != cause {
		t.Fatalf("WithTx() cause = %#v, want original %#v", gotCause, cause)
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM entries`).Scan(&count); err != nil {
		t.Fatalf("count rolled-back rows: %v", err)
	}
	if count != 0 {
		t.Fatalf("rolled-back row count = %d, want 0", count)
	}
}

func TestTransactor_WithTxRollsBackSQLiteUniqueConstraintError(t *testing.T) {
	db := openWithTxSQLiteDB(t, filepath.Join(t.TempDir(), "controller.db"))
	if _, err := db.Exec(`CREATE TABLE entries (id INTEGER PRIMARY KEY, value TEXT NOT NULL UNIQUE)`); err != nil {
		t.Fatalf("create entries: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO entries (id, value) VALUES (1, 'taken')`); err != nil {
		t.Fatalf("insert initial row: %v", err)
	}

	var cause error
	err := NewTransactor(db).WithTx(context.Background(), func(tx *sql.Tx) error {
		_, cause = tx.Exec(`INSERT INTO entries (id, value) VALUES (2, 'taken')`)
		return cause
	})
	if err == nil {
		t.Fatal("WithTx() error = nil, want unique constraint failure")
	}
	if cause == nil || !errors.Is(err, cause) {
		t.Fatalf("WithTx() error = %v, want original SQLite cause %v", err, cause)
	}
	if !strings.Contains(strings.ToLower(err.Error()), "unique") {
		t.Fatalf("WithTx() error = %q, want unique constraint detail", err)
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM entries`).Scan(&count); err != nil {
		t.Fatalf("count entries: %v", err)
	}
	if count != 1 {
		t.Fatalf("entry count = %d, want 1 after rollback", count)
	}
}

func TestTransactor_WithTxRejectsInvalidInputsBeforeBegin(t *testing.T) {
	state := &withTxDriverState{}
	db := openWithTxControlledDB(t, state)

	canceled, cancel := context.WithCancel(context.Background())
	cancel()

	cases := []struct {
		name string
		call func() error
		want error
	}{
		{
			name: "nil_context",
			call: func() error {
				return NewTransactor(db).WithTx(nil, func(*sql.Tx) error { return nil })
			},
		},
		{
			name: "canceled_context",
			call: func() error {
				return NewTransactor(db).WithTx(canceled, func(*sql.Tx) error { return nil })
			},
			want: context.Canceled,
		},
		{
			name: "nil_receiver",
			call: func() error {
				var transactor *Transactor
				return transactor.WithTx(context.Background(), func(*sql.Tx) error { return nil })
			},
		},
		{
			name: "nil_database",
			call: func() error {
				return NewTransactor(nil).WithTx(context.Background(), func(*sql.Tx) error { return nil })
			},
		},
		{
			name: "nil_function",
			call: func() error {
				return NewTransactor(db).WithTx(context.Background(), nil)
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			if err == nil {
				t.Fatal("WithTx() error = nil, want validation failure")
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatalf("WithTx() error = %v, want errors.Is(..., %v)", err, tc.want)
			}
		})
	}

	if got := state.snapshot(); got.beginCalls != 0 {
		t.Fatalf("BeginTx calls = %d, want 0 for invalid inputs", got.beginCalls)
	}
}

func TestTransactor_WithTxObservesBeginFailureWithoutRetry(t *testing.T) {
	beginErr := errors.New("begin failed")
	state := &withTxDriverState{beginErr: beginErr}
	db := openWithTxControlledDB(t, state)

	err := NewTransactor(db).WithTx(context.Background(), func(*sql.Tx) error {
		t.Fatal("function called after BeginTx failure")
		return nil
	})
	if err == nil || !errors.Is(err, beginErr) {
		t.Fatalf("WithTx() error = %v, want begin cause", err)
	}
	if !strings.Contains(err.Error(), "begin") {
		t.Fatalf("WithTx() error = %q, want begin operation context", err)
	}
	if got := state.snapshot(); got.beginCalls != 1 || got.commitCalls != 0 || got.rollbackCalls != 0 {
		t.Fatalf("driver calls = %+v, want one begin and no commit/rollback", got)
	}
}

func TestTransactor_WithTxObservesCommitFailureWithoutRetry(t *testing.T) {
	commitErr := errors.New("commit failed")
	state := &withTxDriverState{commitErr: commitErr}
	db := openWithTxControlledDB(t, state)

	err := NewTransactor(db).WithTx(context.Background(), func(*sql.Tx) error { return nil })
	if err == nil || !errors.Is(err, commitErr) {
		t.Fatalf("WithTx() error = %v, want commit cause", err)
	}
	if !strings.Contains(err.Error(), "commit") {
		t.Fatalf("WithTx() error = %q, want commit operation context", err)
	}
	if got := state.snapshot(); got.beginCalls != 1 || got.commitCalls != 1 || got.rollbackCalls != 0 {
		t.Fatalf("driver calls = %+v, want one begin/commit and no rollback", got)
	}
}

func TestTransactor_WithTxJoinsFunctionAndRollbackFailures(t *testing.T) {
	functionErr := errors.New("function failed")
	rollbackErr := errors.New("rollback failed")
	state := &withTxDriverState{rollbackErr: rollbackErr}
	db := openWithTxControlledDB(t, state)

	err := NewTransactor(db).WithTx(context.Background(), func(*sql.Tx) error { return functionErr })
	if err == nil {
		t.Fatal("WithTx() error = nil, want function failure")
	}
	if !errors.Is(err, functionErr) || !errors.Is(err, rollbackErr) {
		t.Fatalf("WithTx() error = %v, want both function and rollback causes", err)
	}
	if got := state.snapshot(); got.beginCalls != 1 || got.commitCalls != 0 || got.rollbackCalls != 1 {
		t.Fatalf("driver calls = %+v, want one begin/rollback and no commit", got)
	}
}

func TestTransactor_WithTxRollsBackAndRepanicsOriginalPanicValue(t *testing.T) {
	rollbackErr := errors.New("rollback failed")
	state := &withTxDriverState{rollbackErr: rollbackErr}
	db := openWithTxControlledDB(t, state)
	panicValue := &struct{ message string }{message: "original panic"}

	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = NewTransactor(db).WithTx(context.Background(), func(*sql.Tx) error {
			panic(panicValue)
		})
	}()

	if recovered != panicValue {
		t.Fatalf("recovered panic = %#v, want original %#v", recovered, panicValue)
	}
	if got := state.snapshot(); got.beginCalls != 1 || got.commitCalls != 0 || got.rollbackCalls != 1 {
		t.Fatalf("driver calls = %+v, want one begin/rollback and no commit", got)
	}
}

func TestTransactor_WithTxMakesCancellationVisibleAtTransactionBoundaries(t *testing.T) {
	t.Run("begin", func(t *testing.T) {
		state := &withTxDriverState{}
		db := openWithTxControlledDB(t, state)
		ctx, cancel := context.WithCancel(context.Background())
		state.beginHook = func(beginContext context.Context) error {
			cancel()
			return beginContext.Err()
		}

		err := NewTransactor(db).WithTx(ctx, func(*sql.Tx) error {
			t.Fatal("function called after canceled begin")
			return nil
		})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("WithTx() error = %v, want context.Canceled", err)
		}
		if got := state.snapshot(); got.beginCalls != 1 || got.commitCalls != 0 {
			t.Fatalf("driver calls = %+v, want one begin and no commit", got)
		}
	})

	t.Run("function_return", func(t *testing.T) {
		state := &withTxDriverState{}
		db := openWithTxControlledDB(t, state)
		ctx, cancel := context.WithCancel(context.Background())

		err := NewTransactor(db).WithTx(ctx, func(*sql.Tx) error {
			cancel()
			return ctx.Err()
		})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("WithTx() error = %v, want context.Canceled", err)
		}
		if got := state.snapshot(); got.beginCalls != 1 || got.commitCalls != 0 || got.rollbackCalls != 1 {
			t.Fatalf("driver calls = %+v, want one begin/rollback and no commit", got)
		}
	})

	t.Run("commit_boundary", func(t *testing.T) {
		state := &withTxDriverState{}
		db := openWithTxControlledDB(t, state)
		ctx, cancel := context.WithCancel(context.Background())

		err := NewTransactor(db).WithTx(ctx, func(*sql.Tx) error {
			cancel()
			return nil
		})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("WithTx() error = %v, want context.Canceled", err)
		}
		if got := state.snapshot(); got.beginCalls != 1 || got.commitCalls != 0 || got.rollbackCalls != 1 {
			t.Fatalf("driver calls = %+v, want one begin/rollback and no commit", got)
		}
	})
}

func TestTransactor_WithTxLogsUniqueTransactionIDAndDuration(t *testing.T) {
	state := &withTxDriverState{}
	db := openWithTxControlledDB(t, state)
	handler := &withTxLogHandler{}
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(handler))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	transactor := NewTransactor(db)
	for i := 0; i < 2; i++ {
		if err := transactor.WithTx(context.Background(), func(*sql.Tx) error { return nil }); err != nil {
			t.Fatalf("WithTx() error = %v", err)
		}
	}

	records := handler.snapshot()
	if len(records) != 2 {
		t.Fatalf("log records = %d, want 2", len(records))
	}
	if records[0].txID == "" || records[1].txID == "" {
		t.Fatalf("log tx_ids = %#v, want non-empty values", records)
	}
	if records[0].txID == records[1].txID {
		t.Fatalf("log tx_ids = %q and %q, want unique values", records[0].txID, records[1].txID)
	}
	if records[0].duration < 0 || records[1].duration < 0 {
		t.Fatalf("log durations = %#v, want non-negative monotonic elapsed durations", records)
	}
}

func openWithTxSQLiteDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("sql.Open(%q): %v", path, err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

type withTxDriverState struct {
	mu sync.Mutex

	beginErr    error
	commitErr   error
	rollbackErr error
	beginHook   func(context.Context) error

	beginCalls    int
	commitCalls   int
	rollbackCalls int
}

type withTxDriverCallCounts struct {
	beginCalls    int
	commitCalls   int
	rollbackCalls int
}

func (s *withTxDriverState) begin(ctx context.Context) (driver.Tx, error) {
	s.mu.Lock()
	s.beginCalls++
	hook := s.beginHook
	beginErr := s.beginErr
	s.mu.Unlock()

	if hook != nil {
		if err := hook(ctx); err != nil {
			return nil, err
		}
	}
	if beginErr != nil {
		return nil, beginErr
	}
	return &withTxDriverTx{state: s}, nil
}

func (s *withTxDriverState) commit() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.commitCalls++
	return s.commitErr
}

func (s *withTxDriverState) rollback() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rollbackCalls++
	return s.rollbackErr
}

func (s *withTxDriverState) snapshot() withTxDriverCallCounts {
	s.mu.Lock()
	defer s.mu.Unlock()
	return withTxDriverCallCounts{
		beginCalls:    s.beginCalls,
		commitCalls:   s.commitCalls,
		rollbackCalls: s.rollbackCalls,
	}
}

type withTxDriver struct {
	state *withTxDriverState
}

func (d *withTxDriver) Open(string) (driver.Conn, error) {
	return &withTxDriverConn{state: d.state}, nil
}

type withTxDriverConn struct {
	state *withTxDriverState
}

func (*withTxDriverConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("withtx controlled driver does not prepare statements")
}

func (*withTxDriverConn) Close() error { return nil }

func (c *withTxDriverConn) Begin() (driver.Tx, error) {
	return c.state.begin(context.Background())
}

func (c *withTxDriverConn) BeginTx(ctx context.Context, _ driver.TxOptions) (driver.Tx, error) {
	return c.state.begin(ctx)
}

type withTxDriverTx struct {
	state *withTxDriverState
}

func (tx *withTxDriverTx) Commit() error { return tx.state.commit() }

func (tx *withTxDriverTx) Rollback() error { return tx.state.rollback() }

var withTxDriverID atomic.Uint64

func openWithTxControlledDB(t *testing.T, state *withTxDriverState) *sql.DB {
	t.Helper()
	driverName := fmt.Sprintf("core-withtx-controlled-%d", withTxDriverID.Add(1))
	sql.Register(driverName, &withTxDriver{state: state})
	db, err := sql.Open(driverName, "")
	if err != nil {
		t.Fatalf("sql.Open(%q): %v", driverName, err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

type withTxLogRecord struct {
	txID     string
	duration time.Duration
}

type withTxLogHandler struct {
	mu      sync.Mutex
	records []withTxLogRecord
}

func (*withTxLogHandler) Enabled(context.Context, slog.Level) bool { return true }

func (h *withTxLogHandler) Handle(_ context.Context, record slog.Record) error {
	var captured withTxLogRecord
	record.Attrs(func(attr slog.Attr) bool {
		switch attr.Key {
		case "tx_id":
			captured.txID = attr.Value.String()
		case "duration":
			captured.duration = attr.Value.Duration()
		}
		return true
	})
	h.mu.Lock()
	h.records = append(h.records, captured)
	h.mu.Unlock()
	return nil
}

func (h *withTxLogHandler) WithAttrs([]slog.Attr) slog.Handler { return h }

func (h *withTxLogHandler) WithGroup(string) slog.Handler { return h }

func (h *withTxLogHandler) snapshot() []withTxLogRecord {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]withTxLogRecord(nil), h.records...)
}
