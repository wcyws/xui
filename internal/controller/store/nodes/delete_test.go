package nodes_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
)

func TestRepositoryDeletePersistsTargetOnlyAndPreservesCredential(t *testing.T) {
	db, path := openNodeDB(t)
	credential := seedNodeListCredential(t, db, "credential-delete-shared")
	creator := storenodes.NewRepository(db, storecore.NewTransactor(db))
	target := nodes.Node{
		ID:           "node-delete-target",
		Alias:        "target",
		Host:         "target.internal",
		SSHPort:      22,
		CredentialID: credential.ID,
	}
	survivor := nodes.Node{
		ID:           "node-delete-survivor",
		Alias:        "survivor",
		Host:         "survivor.internal",
		SSHPort:      2222,
		CredentialID: credential.ID,
	}
	if _, err := creator.Create(context.Background(), target); err != nil {
		t.Fatalf("Create(target) error = %v", err)
	}
	createdSurvivor, err := creator.Create(context.Background(), survivor)
	if err != nil {
		t.Fatalf("Create(survivor) error = %v", err)
	}

	runner := &countingRunner{runner: storecore.NewTransactor(db)}
	if err := storenodes.NewRepository(db, runner).Delete(context.Background(), target.ID); err != nil {
		t.Fatalf("Delete(target) error = %v", err)
	}
	if runner.calls != 1 {
		t.Fatalf("Delete(target) WithTx calls = %d, want 1", runner.calls)
	}

	_, err = storenodes.NewRepository(db, nil).Get(context.Background(), target.ID)
	assertNodeGetError(t, err, derrors.CodeNotFound, "lookup", target.ID, sql.ErrNoRows)
	gotSurvivor, err := storenodes.NewRepository(db, nil).Get(context.Background(), survivor.ID)
	if err != nil {
		t.Fatalf("Get(survivor) after Delete() error = %v", err)
	}
	if !reflect.DeepEqual(gotSurvivor, createdSurvivor) {
		t.Fatalf("survivor after Delete() = %#v, want %#v", gotSurvivor, createdSurvivor)
	}
	assertCredentialExists(t, db, credential.ID)
	if _, err := db.Exec(`SELECT 1`); err != nil {
		t.Fatalf("caller-owned DB unusable after Delete(): %v", err)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := openReopenedNodeDB(path)
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()

	_, err = storenodes.NewRepository(reopened, nil).Get(context.Background(), target.ID)
	assertNodeGetError(t, err, derrors.CodeNotFound, "lookup", target.ID, sql.ErrNoRows)
	gotSurvivor, err = storenodes.NewRepository(reopened, nil).Get(context.Background(), survivor.ID)
	if err != nil {
		t.Fatalf("Get(survivor) after reopen error = %v", err)
	}
	if !reflect.DeepEqual(gotSurvivor, createdSurvivor) {
		t.Fatalf("survivor after reopen = %#v, want %#v", gotSurvivor, createdSurvivor)
	}
	assertCredentialExists(t, reopened, credential.ID)
}

func TestRepositoryDeleteRejectsInvalidInputsAndDependencies(t *testing.T) {
	db, _ := openNodeDB(t)
	defer db.Close()
	runner := &countingRunner{runner: storecore.NewTransactor(db)}
	repo := storenodes.NewRepository(db, runner)
	for _, tc := range []struct {
		name string
		id   string
	}{
		{name: "empty", id: ""},
		{name: "blank", id: " \t"},
		{name: "leading", id: " node-delete-invalid"},
		{name: "trailing", id: "node-delete-invalid "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := repo.Delete(context.Background(), tc.id)
			assertNodeDeleteError(t, err, derrors.CodeInvalid, "node_id", tc.id, nil)
			if runner.calls != 0 {
				t.Fatalf("invalid Delete() WithTx calls = %d, want 0", runner.calls)
			}
		})
	}

	err := repo.Delete(nil, "node-delete-nil-context")
	assertNodeDeleteError(t, err, derrors.CodeInvalid, "context", "node-delete-nil-context", nil)
	if runner.calls != 0 {
		t.Fatalf("nil-context Delete() WithTx calls = %d, want 0", runner.calls)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = repo.Delete(ctx, "node-delete-canceled")
	assertNodeDeleteError(t, err, storenodes.CodeNodeRepoDeleteFailed, "context", "node-delete-canceled", context.Canceled)
	if runner.calls != 0 {
		t.Fatalf("canceled Delete() WithTx calls = %d, want 0", runner.calls)
	}

	var nilRepo *storenodes.Repository
	assertNodeDeleteError(t, nilRepo.Delete(context.Background(), "node-delete-nil-repo"), derrors.CodeUnavailable, "dependencies", "node-delete-nil-repo", nil)
	var nilDB *sql.DB
	assertNodeDeleteError(t, storenodes.NewRepository(nilDB, runner).Delete(context.Background(), "node-delete-nil-db"), derrors.CodeUnavailable, "dependencies", "node-delete-nil-db", nil)
	var typedNilRunner *countingRunner
	var tx storenodes.TxRunner = typedNilRunner
	assertNodeDeleteError(t, storenodes.NewRepository(db, tx).Delete(context.Background(), "node-delete-typed-nil"), derrors.CodeUnavailable, "dependencies", "node-delete-typed-nil", nil)
}

func TestRepositoryDeleteMapsMissingNodeToNotFound(t *testing.T) {
	db, _ := openNodeDB(t)
	defer db.Close()
	runner := &countingRunner{runner: storecore.NewTransactor(db)}
	const missingID = "node-delete-missing"

	err := storenodes.NewRepository(db, runner).Delete(context.Background(), missingID)
	assertNodeDeleteError(t, err, derrors.CodeNotFound, "delete", missingID, sql.ErrNoRows)
	if runner.calls != 1 {
		t.Fatalf("not-found Delete() WithTx calls = %d, want 1", runner.calls)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM nodes WHERE id = ?`, missingID).Scan(&count); err != nil {
		t.Fatalf("observe missing node: %v", err)
	}
	if count != 0 {
		t.Fatalf("missing node count = %d, want 0", count)
	}
}

func TestRepositoryDeleteTransactionFailuresPreserveCauseAndOriginalRow(t *testing.T) {
	for _, tc := range []struct {
		name      string
		mode      string
		cause     error
		wantPhase string
		wantCause error
	}{
		{name: "begin", mode: "begin", cause: errors.New("forced begin failure"), wantPhase: "begin"},
		{name: "callback", mode: "nil_callback", wantPhase: "callback"},
		{name: "exec", mode: "exec", wantPhase: "exec"},
		{name: "commit", mode: "commit", cause: errors.New("forced commit failure"), wantPhase: "commit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := openNodeDB(t)
			defer db.Close()
			credential := seedNodeListCredential(t, db, "credential-delete-failure-"+tc.name)
			original := nodes.Node{
				ID:           "node-delete-failure-" + tc.name,
				Alias:        "original",
				Host:         "original.internal",
				SSHPort:      22,
				CredentialID: credential.ID,
			}
			created, err := storenodes.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), original)
			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}

			runner := &deleteFailureRunner{db: db, mode: tc.mode, cause: tc.cause}
			err = storenodes.NewRepository(db, runner).Delete(context.Background(), original.ID)
			wantCause := tc.wantCause
			if wantCause == nil {
				wantCause = tc.cause
			}
			assertNodeDeleteError(t, err, storenodes.CodeNodeRepoDeleteFailed, tc.wantPhase, original.ID, wantCause)
			if tc.name == "callback" || tc.name == "exec" {
				if runner.callbackCause == nil {
					t.Fatalf("%s callback cause = nil, want concrete cause", tc.name)
				}
				if !errors.Is(err, runner.callbackCause) {
					t.Fatalf("%s Delete() error = %v, want captured callback cause %v", tc.name, err, runner.callbackCause)
				}
				var domainErr *derrors.DomainError
				if !errors.As(err, &domainErr) || domainErr.Err == nil {
					t.Fatalf("%s Delete() error = %v, want concrete wrapped cause", tc.name, err)
				}
			}
			if runner.calls != 1 {
				t.Fatalf("%s Delete() WithTx calls = %d, want 1", tc.name, runner.calls)
			}

			preserved, err := storenodes.NewRepository(db, nil).Get(context.Background(), original.ID)
			if err != nil {
				t.Fatalf("Get() after %s failure error = %v", tc.name, err)
			}
			if !reflect.DeepEqual(preserved, created) {
				t.Fatalf("row after %s failure = %#v, want %#v", tc.name, preserved, created)
			}
		})
	}
}

func TestRepositoryDeleteUsesOneParameterizedStatementAndPreservesRowsAffectedCause(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		state := &nodeDeleteDriverState{rowsAffected: 1}
		db := openNodeDeleteDriverDB(t, state)
		err := storenodes.NewRepository(db, storecore.NewTransactor(db)).Delete(context.Background(), "node-delete-driver")
		if err != nil {
			t.Fatalf("Delete() error = %v", err)
		}
		snapshot := state.snapshot()
		assertNodeDeleteDriverCall(t, snapshot, "node-delete-driver")
		if snapshot.commitCalls != 1 || snapshot.rollbackCalls != 0 {
			t.Fatalf("transaction calls = %+v, want one commit and no rollback", snapshot)
		}
	})

	t.Run("rows_affected", func(t *testing.T) {
		rowsCause := errors.New("forced rows affected failure")
		state := &nodeDeleteDriverState{rowsAffected: 1, rowsErr: rowsCause}
		db := openNodeDeleteDriverDB(t, state)
		err := storenodes.NewRepository(db, storecore.NewTransactor(db)).Delete(context.Background(), "node-delete-rows")
		assertNodeDeleteError(t, err, storenodes.CodeNodeRepoDeleteFailed, "rows_affected", "node-delete-rows", rowsCause)
		snapshot := state.snapshot()
		assertNodeDeleteDriverCall(t, snapshot, "node-delete-rows")
		if snapshot.commitCalls != 0 || snapshot.rollbackCalls != 1 {
			t.Fatalf("transaction calls = %+v, want one rollback and no commit", snapshot)
		}
	})
}

func assertCredentialExists(t *testing.T, db *sql.DB, credentialID string) {
	t.Helper()
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM ssh_credentials WHERE id = ?`, credentialID).Scan(&count); err != nil {
		t.Fatalf("observe credential %q: %v", credentialID, err)
	}
	if count != 1 {
		t.Fatalf("credential %q count = %d, want 1", credentialID, count)
	}
}

func assertNodeDeleteError(t *testing.T, err error, wantCode derrors.Code, wantPhase, nodeID string, cause error) {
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
	if domainErr.Op != "storenodes.Repository.Delete" {
		t.Fatalf("domain op = %q, want storenodes.Repository.Delete", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storenodes.EventNodeRepoDelete},
		{Key: "phase", Value: wantPhase},
		{Key: "node_id", Value: nodeID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if cause != nil && !errors.Is(err, cause) {
		t.Fatalf("error = %v, want cause %v", err, cause)
	}
}

type deleteFailureRunner struct {
	db            *sql.DB
	mode          string
	cause         error
	callbackCause error
	calls         int
}

func (r *deleteFailureRunner) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	r.calls++
	if r.mode == "begin" {
		return r.cause
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if r.mode == "nil_callback" {
		_ = tx.Rollback()
		r.callbackCause = fn(nil)
		return r.callbackCause
	}
	if r.mode == "exec" {
		if _, err := tx.ExecContext(ctx, `DROP TABLE nodes`); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	callbackErr := fn(tx)
	if callbackErr != nil {
		r.callbackCause = callbackErr
		_ = tx.Rollback()
		return callbackErr
	}
	if r.mode == "commit" {
		_ = tx.Rollback()
		return r.cause
	}
	return tx.Commit()
}

var nodeDeleteDriverID atomic.Uint64

type nodeDeleteDriverState struct {
	query         string
	args          []driver.NamedValue
	execCalls     int
	beginCalls    int
	commitCalls   int
	rollbackCalls int
	rowsAffected  int64
	execErr       error
	rowsErr       error
}

type nodeDeleteDriverSnapshot struct {
	query         string
	args          []driver.NamedValue
	execCalls     int
	beginCalls    int
	commitCalls   int
	rollbackCalls int
}

func (s *nodeDeleteDriverState) snapshot() nodeDeleteDriverSnapshot {
	return nodeDeleteDriverSnapshot{
		query:         s.query,
		args:          append([]driver.NamedValue(nil), s.args...),
		execCalls:     s.execCalls,
		beginCalls:    s.beginCalls,
		commitCalls:   s.commitCalls,
		rollbackCalls: s.rollbackCalls,
	}
}

type nodeDeleteDriver struct {
	state *nodeDeleteDriverState
}

func (d nodeDeleteDriver) Open(string) (driver.Conn, error) {
	return &nodeDeleteDriverConn{state: d.state}, nil
}

type nodeDeleteDriverConn struct {
	state *nodeDeleteDriverState
}

func (*nodeDeleteDriverConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("node delete test driver does not prepare statements")
}

func (*nodeDeleteDriverConn) Close() error { return nil }

func (c *nodeDeleteDriverConn) Begin() (driver.Tx, error) {
	return c.begin(context.Background())
}

func (c *nodeDeleteDriverConn) BeginTx(ctx context.Context, _ driver.TxOptions) (driver.Tx, error) {
	return c.begin(ctx)
}

func (c *nodeDeleteDriverConn) begin(ctx context.Context) (driver.Tx, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.state.beginCalls++
	return nodeDeleteDriverTx{state: c.state}, nil
}

func (c *nodeDeleteDriverConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.state.execCalls++
	c.state.query = query
	c.state.args = append([]driver.NamedValue(nil), args...)
	if c.state.execErr != nil {
		return nil, c.state.execErr
	}
	return nodeDeleteDriverResult{state: c.state}, nil
}

type nodeDeleteDriverTx struct {
	state *nodeDeleteDriverState
}

func (tx nodeDeleteDriverTx) Commit() error {
	tx.state.commitCalls++
	return nil
}

func (tx nodeDeleteDriverTx) Rollback() error {
	tx.state.rollbackCalls++
	return nil
}

type nodeDeleteDriverResult struct {
	state *nodeDeleteDriverState
}

func (r nodeDeleteDriverResult) LastInsertId() (int64, error) { return 0, nil }

func (r nodeDeleteDriverResult) RowsAffected() (int64, error) {
	if r.state.rowsErr != nil {
		return 0, r.state.rowsErr
	}
	return r.state.rowsAffected, nil
}

func openNodeDeleteDriverDB(t *testing.T, state *nodeDeleteDriverState) *sql.DB {
	t.Helper()
	name := fmt.Sprintf("xui_nodes_delete_test_%d", nodeDeleteDriverID.Add(1))
	sql.Register(name, nodeDeleteDriver{state: state})
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("sql.Open(%q) error = %v", name, err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close node delete driver DB: %v", err)
		}
	})
	return db
}

func assertNodeDeleteDriverCall(t *testing.T, snapshot nodeDeleteDriverSnapshot, nodeID string) {
	t.Helper()
	if got := strings.Join(strings.Fields(snapshot.query), " "); got != "DELETE FROM nodes WHERE id = ?" {
		t.Fatalf("query = %q, want one parameterized node delete", got)
	}
	if snapshot.execCalls != 1 {
		t.Fatalf("ExecContext calls = %d, want 1", snapshot.execCalls)
	}
	if len(snapshot.args) != 1 || snapshot.args[0].Value != nodeID {
		t.Fatalf("arguments = %#v, want one node ID %q", snapshot.args, nodeID)
	}
}

var _ driver.Driver = nodeDeleteDriver{}
var _ driver.ConnBeginTx = (*nodeDeleteDriverConn)(nil)
var _ driver.ExecerContext = (*nodeDeleteDriverConn)(nil)
var _ driver.Tx = nodeDeleteDriverTx{}
