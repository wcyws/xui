package credentials_test

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/credentials"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
)

func TestCredentialRepositoryDeleteUsesRealCreateReopenAndGet(t *testing.T) {
	db, path := openComposedCredentialDB(t)
	defer db.Close()

	creator := storecredentials.NewRepository(db, storecore.NewTransactor(db))
	target := credentials.SSHCredential{
		ID:              "credential-delete-target",
		Name:            "target-name",
		Kind:            credentials.CredentialKindPrivateKey,
		Username:        "target-user",
		EncryptedSecret: []byte("target-ciphertext"),
	}
	survivor := credentials.SSHCredential{
		ID:              "credential-delete-survivor",
		Name:            "survivor-name",
		Kind:            credentials.CredentialKindPassword,
		Username:        "survivor-user",
		EncryptedSecret: []byte("survivor-ciphertext"),
	}
	createdTarget, err := creator.Create(context.Background(), target)
	if err != nil {
		t.Fatalf("Create(target) error = %v", err)
	}
	createdSurvivor, err := creator.Create(context.Background(), survivor)
	if err != nil {
		t.Fatalf("Create(survivor) error = %v", err)
	}

	runner := &recordingRunner{db: db}
	if err := storecredentials.NewRepository(db, runner).Delete(context.Background(), target.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if runner.calls != 1 {
		t.Fatalf("successful Delete() WithTx calls = %d, want 1", runner.calls)
	}

	_, err = storecredentials.NewRepository(db, nil).Get(context.Background(), target.ID)
	assertGetError(t, err, derrors.CodeNotFound, "lookup", target.ID, sql.ErrNoRows)
	gotSurvivor, err := storecredentials.NewRepository(db, nil).Get(context.Background(), survivor.ID)
	if err != nil {
		t.Fatalf("Get(survivor) after Delete() error = %v", err)
	}
	assertCredentialFields(t, gotSurvivor, createdSurvivor)
	if _, err := db.Exec(`SELECT COUNT(*) FROM ssh_credentials`); err != nil {
		t.Fatalf("caller-owned DB unusable after Delete(): %v", err)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()
	reopenedRepo := storecredentials.NewRepository(reopened, nil)
	_, err = reopenedRepo.Get(context.Background(), target.ID)
	assertGetError(t, err, derrors.CodeNotFound, "lookup", target.ID, sql.ErrNoRows)
	gotSurvivor, err = reopenedRepo.Get(context.Background(), survivor.ID)
	if err != nil {
		t.Fatalf("Get(survivor) after reopen error = %v", err)
	}
	assertCredentialFields(t, gotSurvivor, createdSurvivor)
	if createdTarget.ID == gotSurvivor.ID {
		t.Fatal("Delete() changed the survivor ID to the deleted target")
	}
}

func TestCredentialRepositoryDeleteRejectsInvalidIDsBeforeTransaction(t *testing.T) {
	db, _ := openCredentialDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storecredentials.NewRepository(db, runner)
	for _, tc := range []struct {
		name string
		id   string
	}{
		{name: "empty", id: ""},
		{name: "blank", id: " \t"},
		{name: "leading", id: " credential-delete-invalid"},
		{name: "trailing", id: "credential-delete-invalid "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := repo.Delete(context.Background(), tc.id)
			assertDeleteError(t, err, derrors.CodeInvalid, "credential_id", tc.id, nil)
			if runner.calls != 0 {
				t.Fatalf("invalid Delete() WithTx calls = %d, want 0", runner.calls)
			}
		})
	}

	err := repo.Delete(nil, "credential-delete-invalid-context")
	assertDeleteError(t, err, derrors.CodeInvalid, "context", "credential-delete-invalid-context", nil)
	if runner.calls != 0 {
		t.Fatalf("nil-context Delete() WithTx calls = %d, want 0", runner.calls)
	}
}

func TestCredentialRepositoryDeleteMapsDependenciesAndNotFound(t *testing.T) {
	var nilRepo *storecredentials.Repository
	assertDeleteError(t, nilRepo.Delete(context.Background(), "credential-delete-nil-repo"), derrors.CodeUnavailable, "dependencies", "credential-delete-nil-repo", nil)

	var nilDB *sql.DB
	assertDeleteError(t, storecredentials.NewRepository(nilDB, nil).Delete(context.Background(), "credential-delete-nil-db"), derrors.CodeUnavailable, "dependencies", "credential-delete-nil-db", nil)

	db, _ := openCredentialDB(t)
	defer db.Close()
	var typedNil *recordingRunner
	var tx storecredentials.TxRunner = typedNil
	assertDeleteError(t, storecredentials.NewRepository(db, tx).Delete(context.Background(), "credential-delete-typed-nil"), derrors.CodeUnavailable, "dependencies", "credential-delete-typed-nil", nil)

	runner := &recordingRunner{db: db}
	missingID := "credential-delete-missing"
	err := storecredentials.NewRepository(db, runner).Delete(context.Background(), missingID)
	assertDeleteError(t, err, derrors.CodeNotFound, "delete", missingID, sql.ErrNoRows)
	if runner.calls != 1 {
		t.Fatalf("not-found Delete() WithTx calls = %d, want 1", runner.calls)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM ssh_credentials WHERE id = ?`, missingID).Scan(&count); err != nil {
		t.Fatalf("observe not-found row: %v", err)
	}
	if count != 0 {
		t.Fatalf("not-found row count = %d, want 0", count)
	}
}

func TestCredentialRepositoryDeleteTransactionFailuresPreserveCauseAndOriginalRow(t *testing.T) {
	for _, tc := range []struct {
		mode      string
		cause     error
		wantCause error
		wantPhase string
	}{
		{mode: "begin", cause: errors.New("forced begin failure"), wantPhase: "begin"},
		{mode: "callback", wantCause: sql.ErrTxDone, wantPhase: "delete"},
		{mode: "commit", cause: errors.New("forced commit failure"), wantPhase: "commit"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			db, _ := openCredentialDB(t)
			defer db.Close()
			original := credentials.SSHCredential{
				ID:              "credential-delete-failure-" + tc.mode,
				Name:            "original-name",
				Kind:            credentials.CredentialKindPassword,
				Username:        "original-user",
				EncryptedSecret: []byte("original-ciphertext"),
			}
			creator := storecredentials.NewRepository(db, storecore.NewTransactor(db))
			created, err := creator.Create(context.Background(), original)
			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}

			runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
			err = storecredentials.NewRepository(db, runner).Delete(context.Background(), original.ID)
			wantCause := tc.wantCause
			if wantCause == nil {
				wantCause = tc.cause
			}
			assertDeleteError(t, err, storecredentials.CodeCredentialRepoDeleteFailed, tc.wantPhase, original.ID, wantCause)
			if runner.calls != 1 {
				t.Fatalf("%s Delete() WithTx calls = %d, want 1", tc.mode, runner.calls)
			}

			preserved, err := storecredentials.NewRepository(db, nil).Get(context.Background(), original.ID)
			if err != nil {
				t.Fatalf("Get() after %s failure error = %v", tc.mode, err)
			}
			assertCredentialFields(t, preserved, created)
		})
	}
}

func TestCredentialRepositoryDeleteUsesOneParameterizedStatementAndPreservesRowsAffectedCause(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		state := &deleteDriverState{}
		db := openDeleteDriverDB(t, state)
		err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Delete(context.Background(), "credential-delete-driver")
		if err != nil {
			t.Fatalf("Delete() error = %v", err)
		}
		snapshot := state.snapshot()
		assertDeleteDriverCall(t, snapshot, "credential-delete-driver")
		if snapshot.commitCalls != 1 || snapshot.rollbackCalls != 0 {
			t.Fatalf("transaction calls = %+v, want one commit and no rollback", snapshot)
		}
	})

	t.Run("rows_affected", func(t *testing.T) {
		rowsCause := errors.New("forced rows affected failure")
		state := &deleteDriverState{rowsErr: rowsCause}
		db := openDeleteDriverDB(t, state)
		err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Delete(context.Background(), "credential-delete-rows")
		assertDeleteError(t, err, storecredentials.CodeCredentialRepoDeleteFailed, "delete", "credential-delete-rows", rowsCause)
		snapshot := state.snapshot()
		assertDeleteDriverCall(t, snapshot, "credential-delete-rows")
		if snapshot.commitCalls != 0 || snapshot.rollbackCalls != 1 {
			t.Fatalf("transaction calls = %+v, want one rollback and no commit", snapshot)
		}
	})
}

func TestCredentialRepositoryDeleteDiagnosticsAndLoggingAreSafe(t *testing.T) {
	db, _ := openCredentialDB(t)
	defer db.Close()
	input := credentials.SSHCredential{
		ID:              "credential-delete-safe",
		Name:            "delete-secret-name",
		Kind:            credentials.CredentialKindPrivateKey,
		Username:        "delete-secret-user",
		EncryptedSecret: []byte("delete-secret-ciphertext"),
		CreatedAt:       time.Date(2010, 1, 2, 3, 4, 5, 6, time.UTC),
		UpdatedAt:       time.Date(2011, 2, 3, 4, 5, 6, 7, time.UTC),
	}
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	cause := errors.New("forced safe begin failure")
	err := storecredentials.NewRepository(db, &recordingRunner{db: db, mode: "begin", cause: cause}).Delete(context.Background(), input.ID)
	assertDeleteError(t, err, storecredentials.CodeCredentialRepoDeleteFailed, "begin", input.ID, cause)
	for _, material := range []string{
		input.Name,
		input.Username,
		string(input.EncryptedSecret),
		input.CreatedAt.Format(time.RFC3339Nano),
		input.UpdatedAt.Format(time.RFC3339Nano),
	} {
		if strings.Contains(err.Error(), material) {
			t.Fatalf("Delete() error leaks credential material %q: %q", material, err)
		}
	}

	var logs bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(previousLogger)
	if err := storecredentials.NewRepository(db, &recordingRunner{db: db}).Delete(context.Background(), input.ID); err != nil {
		t.Fatalf("successful Delete() error = %v", err)
	}
	if !strings.Contains(logs.String(), storecredentials.EventCredentialRepoDelete) || !strings.Contains(logs.String(), "phase=commit") || !strings.Contains(logs.String(), "credential_id=credential-delete-safe") {
		t.Fatalf("Delete() log = %q, want safe event/phase/id metadata", logs.String())
	}
	for _, material := range []string{
		input.Name,
		input.Username,
		string(input.EncryptedSecret),
		input.CreatedAt.Format(time.RFC3339Nano),
		input.UpdatedAt.Format(time.RFC3339Nano),
	} {
		if strings.Contains(logs.String(), material) {
			t.Fatalf("Delete() log leaks credential material %q: %q", material, logs.String())
		}
	}
}

func assertCredentialFields(t *testing.T, got, want credentials.SSHCredential) {
	t.Helper()
	if got.ID != want.ID || got.Name != want.Name || got.Kind != want.Kind || got.Username != want.Username || !bytesEqual(got.EncryptedSecret, want.EncryptedSecret) || !got.CreatedAt.Equal(want.CreatedAt) || !got.UpdatedAt.Equal(want.UpdatedAt) {
		t.Fatalf("credential = %#v, want %#v", got, want)
	}
}

func assertDeleteError(t *testing.T, err error, wantCode derrors.Code, wantPhase, credentialID string, cause error) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", wantCode)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want *DomainError", err)
	}
	if domainErr.Code != wantCode {
		t.Fatalf("domain code = %q, want %q", domainErr.Code, wantCode)
	}
	if domainErr.Op != "storecredentials.Repository.Delete" {
		t.Fatalf("domain op = %q, want storecredentials.Repository.Delete", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storecredentials.EventCredentialRepoDelete},
		{Key: "phase", Value: wantPhase},
		{Key: "credential_id", Value: credentialID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if cause != nil {
		if !errors.Is(err, cause) {
			t.Fatalf("error = %v, want cause %v", err, cause)
		}
	} else if domainErr.Err != nil {
		t.Fatalf("domain error cause = %v, want nil", domainErr.Err)
	}
}

type deleteDriverState struct {
	mu sync.Mutex

	execErr       error
	rowsErr       error
	execCalls     int
	beginCalls    int
	commitCalls   int
	rollbackCalls int
	query         string
	args          []driver.NamedValue
}

type deleteDriverSnapshot struct {
	execCalls     int
	beginCalls    int
	commitCalls   int
	rollbackCalls int
	query         string
	args          []driver.NamedValue
}

func (s *deleteDriverState) snapshot() deleteDriverSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return deleteDriverSnapshot{
		execCalls:     s.execCalls,
		beginCalls:    s.beginCalls,
		commitCalls:   s.commitCalls,
		rollbackCalls: s.rollbackCalls,
		query:         s.query,
		args:          append([]driver.NamedValue(nil), s.args...),
	}
}

func assertDeleteDriverCall(t *testing.T, snapshot deleteDriverSnapshot, credentialID string) {
	t.Helper()
	if snapshot.beginCalls != 1 || snapshot.execCalls != 1 {
		t.Fatalf("driver calls = %+v, want one begin and one exec", snapshot)
	}
	if snapshot.query != "DELETE FROM ssh_credentials WHERE id = ?" {
		t.Fatalf("DELETE query = %q, want one parameterized delete", snapshot.query)
	}
	if len(snapshot.args) != 1 || snapshot.args[0].Name != "" || snapshot.args[0].Value != credentialID {
		t.Fatalf("DELETE args = %#v, want one exact credential ID argument %q", snapshot.args, credentialID)
	}
}

var deleteDriverID atomic.Uint64

func openDeleteDriverDB(t *testing.T, state *deleteDriverState) *sql.DB {
	t.Helper()
	driverName := fmt.Sprintf("xui-credentials-delete-%d", deleteDriverID.Add(1))
	sql.Register(driverName, &deleteDriver{state: state})
	db, err := sql.Open(driverName, "")
	if err != nil {
		t.Fatalf("sql.Open(%q) error = %v", driverName, err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

type deleteDriver struct {
	state *deleteDriverState
}

func (d *deleteDriver) Open(string) (driver.Conn, error) {
	return &deleteDriverConn{state: d.state}, nil
}

type deleteDriverConn struct {
	state *deleteDriverState
}

func (*deleteDriverConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("delete test driver does not prepare statements")
}

func (*deleteDriverConn) Close() error { return nil }

func (c *deleteDriverConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *deleteDriverConn) BeginTx(ctx context.Context, _ driver.TxOptions) (driver.Tx, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.state.mu.Lock()
	c.state.beginCalls++
	c.state.mu.Unlock()
	return &deleteDriverTx{state: c.state}, nil
}

func (c *deleteDriverConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.state.mu.Lock()
	c.state.execCalls++
	c.state.query = strings.Join(strings.Fields(query), " ")
	c.state.args = append([]driver.NamedValue(nil), args...)
	execErr := c.state.execErr
	rowsErr := c.state.rowsErr
	c.state.mu.Unlock()
	if execErr != nil {
		return nil, execErr
	}
	return deleteDriverResult{rowsErr: rowsErr}, nil
}

type deleteDriverTx struct {
	state *deleteDriverState
}

func (tx *deleteDriverTx) Commit() error {
	tx.state.mu.Lock()
	tx.state.commitCalls++
	tx.state.mu.Unlock()
	return nil
}

func (tx *deleteDriverTx) Rollback() error {
	tx.state.mu.Lock()
	tx.state.rollbackCalls++
	tx.state.mu.Unlock()
	return nil
}

type deleteDriverResult struct {
	rowsErr error
}

func (deleteDriverResult) LastInsertId() (int64, error) { return 0, nil }

func (result deleteDriverResult) RowsAffected() (int64, error) {
	if result.rowsErr != nil {
		return 0, result.rowsErr
	}
	return 1, nil
}

var _ driver.Driver = (*deleteDriver)(nil)
var _ driver.Conn = (*deleteDriverConn)(nil)
var _ driver.ConnBeginTx = (*deleteDriverConn)(nil)
var _ driver.ExecerContext = (*deleteDriverConn)(nil)
var _ driver.Tx = (*deleteDriverTx)(nil)
var _ driver.Result = deleteDriverResult{}
