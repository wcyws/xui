package nodes_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
)

func TestRepositoryUpdate(t *testing.T) {
	t.Run("updates mutable fields with stored creation time and persists after reopen", func(t *testing.T) {
		db, path := openNodeDB(t)
		oldCredential := seedNodeListCredential(t, db, "credential-update-old")
		newCredential := seedNodeListCredential(t, db, "credential-update-new")
		creator := storenodes.NewRepository(db, storecore.NewTransactor(db))
		original, err := creator.Create(context.Background(), nodes.Node{
			ID:           "node-update-target",
			Alias:        "old-alias",
			Host:         "old.internal",
			SSHPort:      22,
			CredentialID: oldCredential.ID,
		})
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}

		const (
			createdRaw = "2026-08-11T10:11:12.123456789+08:00"
			updatedRaw = "2026-08-11T10:11:13.987654321+08:00"
		)
		if _, err := db.Exec("UPDATE nodes SET created_at = ?, updated_at = ? WHERE id = ?", createdRaw, updatedRaw, original.ID); err != nil {
			t.Fatalf("timestamp fixture update: %v", err)
		}
		storedCreated, err := time.Parse(time.RFC3339Nano, createdRaw)
		if err != nil {
			t.Fatalf("parse stored creation timestamp: %v", err)
		}

		candidate := nodes.Node{
			ID:           original.ID,
			Alias:        "new-alias",
			Host:         "new.internal",
			SSHPort:      2222,
			CredentialID: newCredential.ID,
			CreatedAt:    time.Date(2001, 2, 3, 4, 5, 6, 7, time.FixedZone("caller", 3600)),
			UpdatedAt:    time.Date(2002, 3, 4, 5, 6, 7, 8, time.FixedZone("caller", -3600)),
		}
		candidateBefore := candidate
		runner := &countingRunner{runner: storecore.NewTransactor(db)}
		got, err := storenodes.NewRepository(db, runner).Update(context.Background(), candidate)
		if err != nil {
			t.Fatalf("Update() error = %v", err)
		}
		if runner.calls != 1 {
			t.Fatalf("Update() WithTx calls = %d, want 1", runner.calls)
		}
		if !reflect.DeepEqual(candidate, candidateBefore) {
			t.Fatalf("Update() mutated input: got %#v want %#v", candidate, candidateBefore)
		}
		if got.ID != candidate.ID || got.Alias != candidate.Alias || got.Host != candidate.Host || got.SSHPort != candidate.SSHPort || got.CredentialID != candidate.CredentialID {
			t.Fatalf("Update() fields = %#v, want mutable fields from candidate", got)
		}
		if !got.CreatedAt.Equal(storedCreated) || got.CreatedAt.Location() != time.UTC {
			t.Fatalf("Update() CreatedAt = %s (%v), want stored UTC %s", got.CreatedAt, got.CreatedAt.Location(), storedCreated.UTC())
		}
		if got.UpdatedAt.Location() != time.UTC || got.UpdatedAt.Equal(candidate.UpdatedAt) || got.CreatedAt.Equal(candidate.CreatedAt) {
			t.Fatalf("Update() trusted caller timestamps: got (%s, %s)", got.CreatedAt, got.UpdatedAt)
		}

		var persistedCreated, persistedUpdated string
		if err := db.QueryRow("SELECT created_at, updated_at FROM nodes WHERE id = ?", candidate.ID).Scan(&persistedCreated, &persistedUpdated); err != nil {
			t.Fatalf("observe persisted timestamps: %v", err)
		}
		if persistedCreated != createdRaw {
			t.Fatalf("persisted created_at = %q, want original %q", persistedCreated, createdRaw)
		}
		persistedUpdatedTime, err := time.Parse(time.RFC3339Nano, persistedUpdated)
		if err != nil {
			t.Fatalf("parse persisted updated_at: %v", err)
		}
		if !persistedUpdatedTime.Equal(got.UpdatedAt) {
			t.Fatalf("persisted updated_at = %s, want returned %s", persistedUpdatedTime, got.UpdatedAt)
		}
		if _, err := db.Exec("SELECT 1"); err != nil {
			t.Fatalf("caller-owned DB unusable after Update(): %v", err)
		}

		if err := db.Close(); err != nil {
			t.Fatalf("close initial DB: %v", err)
		}
		reopened, err := openReopenedNodeDB(path)
		if err != nil {
			t.Fatalf("reopen DB error = %v", err)
		}
		defer reopened.Close()
		persisted, err := storenodes.NewRepository(reopened, nil).Get(context.Background(), candidate.ID)
		if err != nil {
			t.Fatalf("Get() after reopen error = %v", err)
		}
		if !reflect.DeepEqual(persisted, got) {
			t.Fatalf("persisted node after reopen = %#v, want %#v", persisted, got)
		}
	})

	t.Run("maps missing node to stable not-found and keeps one transaction", func(t *testing.T) {
		db, _ := openNodeDB(t)
		defer db.Close()
		input := nodes.Node{
			ID:           "node-update-missing",
			Alias:        "missing",
			Host:         "missing.internal",
			SSHPort:      22,
			CredentialID: "credential-update-missing",
		}
		runner := &countingRunner{runner: storecore.NewTransactor(db)}
		got, err := storenodes.NewRepository(db, runner).Update(context.Background(), input)
		assertNodeUpdateError(t, err, derrors.CodeNotFound, "lookup", input, sql.ErrNoRows)
		if !reflect.DeepEqual(got, nodes.Node{}) {
			t.Fatalf("missing Update() result = %#v, want zero node", got)
		}
		if runner.calls != 1 {
			t.Fatalf("missing Update() WithTx calls = %d, want 1", runner.calls)
		}
	})

	t.Run("preserves transaction failure phases, causes, and original row", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			mode      string
			cause     error
			wantPhase string
		}{
			{name: "begin", mode: "begin", cause: errors.New("forced update begin failure"), wantPhase: "begin"},
			{name: "callback", mode: "callback", wantPhase: "callback"},
			{name: "query", mode: "query", wantPhase: "query"},
			{name: "parse", mode: "parse", wantPhase: "parse_created_at"},
			{name: "commit", mode: "commit", cause: errors.New("forced update commit failure"), wantPhase: "commit"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				db, _ := openNodeDB(t)
				defer db.Close()
				credential := seedNodeListCredential(t, db, "credential-update-failure-"+tc.name)
				original := nodes.Node{
					ID:           "node-update-failure-" + tc.name,
					Alias:        "original-alias",
					Host:         "original.internal",
					SSHPort:      22,
					CredentialID: credential.ID,
				}
				created, err := storenodes.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), original)
				if err != nil {
					t.Fatalf("Create() error = %v", err)
				}
				if tc.mode == "parse" {
					if _, err := db.Exec("UPDATE nodes SET created_at = ? WHERE id = ?", "not-a-timestamp", original.ID); err != nil {
						t.Fatalf("parse fixture update: %v", err)
					}
				}
				input := nodes.Node{
					ID:           original.ID,
					Alias:        "replacement-alias",
					Host:         "replacement.internal",
					SSHPort:      2222,
					CredentialID: credential.ID,
				}
				runner := &nodeUpdateFailureRunner{db: db, mode: tc.mode, cause: tc.cause}
				got, err := storenodes.NewRepository(db, runner).Update(context.Background(), input)
				if got != (nodes.Node{}) {
					t.Fatalf("%s failure result = %#v, want zero node", tc.name, got)
				}
				if runner.calls != 1 {
					t.Fatalf("%s failure WithTx calls = %d, want 1", tc.name, runner.calls)
				}
				var wantCause error
				if tc.cause != nil {
					wantCause = tc.cause
				} else {
					wantCause = runner.callbackCause
				}
				domainErr := assertNodeUpdateError(t, err, storenodes.CodeNodeRepoUpdateFailed, tc.wantPhase, input, wantCause)
				if domainErr.Err == nil {
					t.Fatalf("%s failure domain cause = nil, want concrete cause", tc.name)
				}

				if tc.mode == "parse" {
					var createdRaw string
					if err := db.QueryRow("SELECT created_at FROM nodes WHERE id = ?", original.ID).Scan(&createdRaw); err != nil {
						t.Fatalf("observe parse-failure row: %v", err)
					}
					if createdRaw != "not-a-timestamp" {
						t.Fatalf("parse-failure created_at = %q, want unchanged fixture", createdRaw)
					}
					return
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
	})

	t.Run("uses the real foreign key and preserves original node and credential state", func(t *testing.T) {
		db, _ := openNodeDB(t)
		defer db.Close()
		credential := seedNodeListCredential(t, db, "credential-update-fk-original")
		original, err := storenodes.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), nodes.Node{
			ID:           "node-update-fk",
			Alias:        "original-alias",
			Host:         "original.internal",
			SSHPort:      22,
			CredentialID: credential.ID,
		})
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		input := nodes.Node{
			ID:           original.ID,
			Alias:        "replacement-alias",
			Host:         "replacement.internal",
			SSHPort:      2222,
			CredentialID: "credential-update-fk-missing",
		}
		runner := &countingRunner{runner: storecore.NewTransactor(db)}
		got, err := storenodes.NewRepository(db, runner).Update(context.Background(), input)
		domainErr := assertNodeUpdateError(t, err, storenodes.CodeNodeRepoUpdateFailed, "exec", input, nil)
		if got != (nodes.Node{}) {
			t.Fatalf("foreign-key failure result = %#v, want zero node", got)
		}
		if runner.calls != 1 {
			t.Fatalf("foreign-key failure WithTx calls = %d, want 1", runner.calls)
		}
		if domainErr.Err == nil || !strings.Contains(strings.ToLower(domainErr.Err.Error()), "foreign") {
			t.Fatalf("foreign-key cause = %v, want driver foreign-key detail", domainErr.Err)
		}
		preserved, err := storenodes.NewRepository(db, nil).Get(context.Background(), original.ID)
		if err != nil {
			t.Fatalf("Get() after foreign-key failure error = %v", err)
		}
		if !reflect.DeepEqual(preserved, original) {
			t.Fatalf("node after foreign-key failure = %#v, want %#v", preserved, original)
		}
		assertCredentialExists(t, db, credential.ID)
		var missingCount int
		if err := db.QueryRow("SELECT COUNT(*) FROM ssh_credentials WHERE id = ?", input.CredentialID).Scan(&missingCount); err != nil {
			t.Fatalf("observe missing credential target: %v", err)
		}
		if missingCount != 0 {
			t.Fatalf("missing credential target count = %d, want 0", missingCount)
		}
	})

	t.Run("preserves query and RowsAffected driver causes", func(t *testing.T) {
		t.Run("query", func(t *testing.T) {
			cause := errors.New("controlled node update query failure")
			state := &nodeUpdateDriverState{queryErr: cause}
			db := openNodeUpdateDriverDB(t, state)
			input := nodes.Node{ID: "node-update-query-driver", Alias: "alias", Host: "host.internal", SSHPort: 22, CredentialID: "credential-driver"}
			got, err := storenodes.NewRepository(db, storecore.NewTransactor(db)).Update(context.Background(), input)
			assertNodeUpdateError(t, err, storenodes.CodeNodeRepoUpdateFailed, "query", input, cause)
			if got != (nodes.Node{}) {
				t.Fatalf("query driver failure result = %#v, want zero node", got)
			}
			if state.queryCalls != 1 || state.execCalls != 0 || state.beginCalls != 1 || state.rollbackCalls != 1 || state.commitCalls != 0 {
				t.Fatalf("query driver calls = %+v, want one query and rollback only", state)
			}
			assertNodeUpdateDriverQuery(t, state, input.ID)
		})

		t.Run("rows_affected", func(t *testing.T) {
			cause := errors.New("controlled node update rows affected failure")
			state := &nodeUpdateDriverState{rowsAffected: 1, rowsErr: cause}
			db := openNodeUpdateDriverDB(t, state)
			input := nodes.Node{ID: "node-update-rows-driver", Alias: "alias", Host: "host.internal", SSHPort: 2222, CredentialID: "credential-driver"}
			got, err := storenodes.NewRepository(db, storecore.NewTransactor(db)).Update(context.Background(), input)
			assertNodeUpdateError(t, err, storenodes.CodeNodeRepoUpdateFailed, "rows_affected", input, cause)
			if got != (nodes.Node{}) {
				t.Fatalf("RowsAffected driver failure result = %#v, want zero node", got)
			}
			if state.queryCalls != 1 || state.execCalls != 1 || state.beginCalls != 1 || state.rollbackCalls != 1 || state.commitCalls != 0 {
				t.Fatalf("RowsAffected driver calls = %+v, want one query/exec and rollback only", state)
			}
			assertNodeUpdateDriverQuery(t, state, input.ID)
			assertNodeUpdateDriverExec(t, state, input)
		})

		t.Run("zero_rows_is_not_found", func(t *testing.T) {
			state := &nodeUpdateDriverState{}
			db := openNodeUpdateDriverDB(t, state)
			input := nodes.Node{ID: "node-update-zero-rows", Alias: "alias", Host: "host.internal", SSHPort: 22, CredentialID: "credential-driver"}
			got, err := storenodes.NewRepository(db, storecore.NewTransactor(db)).Update(context.Background(), input)
			assertNodeUpdateError(t, err, derrors.CodeNotFound, "lookup", input, sql.ErrNoRows)
			if got != (nodes.Node{}) {
				t.Fatalf("zero RowsAffected result = %#v, want zero node", got)
			}
			if state.queryCalls != 1 || state.execCalls != 1 || state.beginCalls != 1 || state.rollbackCalls != 1 || state.commitCalls != 0 {
				t.Fatalf("zero RowsAffected driver calls = %+v, want one query/exec and rollback only", state)
			}
			assertNodeUpdateDriverQuery(t, state, input.ID)
			assertNodeUpdateDriverExec(t, state, input)
		})
	})
}

func assertNodeUpdateError(t *testing.T, err error, wantCode derrors.Code, wantPhase string, input nodes.Node, cause error) *derrors.DomainError {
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
	if domainErr.Op != "storenodes.Repository.Update" {
		t.Fatalf("domain op = %q, want storenodes.Repository.Update", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storenodes.EventNodeRepoUpdate},
		{Key: "phase", Value: wantPhase},
		{Key: "node_id", Value: input.ID},
		{Key: "credential_id", Value: input.CredentialID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if cause != nil && !errors.Is(err, cause) {
		t.Fatalf("error = %v, want cause %v", err, cause)
	}
	return domainErr
}

type nodeUpdateFailureRunner struct {
	db            *sql.DB
	mode          string
	cause         error
	callbackCause error
	calls         int
}

func (r *nodeUpdateFailureRunner) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	r.calls++
	if r.mode == "begin" {
		return r.cause
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if r.mode == "callback" {
		_ = tx.Rollback()
		r.callbackCause = fn(nil)
		return r.callbackCause
	}
	if r.mode == "query" {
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

var nodeUpdateDriverID atomic.Uint64

type nodeUpdateDriverState struct {
	queryErr      error
	rowsAffected  int64
	rowsErr       error
	query         string
	queryArgs     []driver.NamedValue
	execQuery     string
	execArgs      []driver.NamedValue
	queryCalls    int
	execCalls     int
	beginCalls    int
	commitCalls   int
	rollbackCalls int
}

type nodeUpdateDriver struct {
	state *nodeUpdateDriverState
}

func (d nodeUpdateDriver) Open(string) (driver.Conn, error) {
	return &nodeUpdateDriverConn{state: d.state}, nil
}

type nodeUpdateDriverConn struct {
	state *nodeUpdateDriverState
}

func (*nodeUpdateDriverConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("node update test driver does not prepare statements")
}

func (*nodeUpdateDriverConn) Close() error { return nil }

func (c *nodeUpdateDriverConn) Begin() (driver.Tx, error) {
	return c.begin(context.Background())
}

func (c *nodeUpdateDriverConn) BeginTx(ctx context.Context, _ driver.TxOptions) (driver.Tx, error) {
	return c.begin(ctx)
}

func (c *nodeUpdateDriverConn) begin(ctx context.Context) (driver.Tx, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.state.beginCalls++
	return nodeUpdateDriverTx{state: c.state}, nil
}

func (c *nodeUpdateDriverConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.state.queryCalls++
	c.state.query = query
	c.state.queryArgs = append([]driver.NamedValue(nil), args...)
	if c.state.queryErr != nil {
		return nil, c.state.queryErr
	}
	return &nodeUpdateDriverRows{
		values: [][]driver.Value{{"2026-08-11T10:11:12.123456789+08:00", "node.example", int64(22)}},
	}, nil
}

func (c *nodeUpdateDriverConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.state.execCalls++
	c.state.execQuery = query
	c.state.execArgs = append([]driver.NamedValue(nil), args...)
	return nodeUpdateDriverResult{state: c.state}, nil
}

type nodeUpdateDriverTx struct {
	state *nodeUpdateDriverState
}

func (tx nodeUpdateDriverTx) Commit() error {
	tx.state.commitCalls++
	return nil
}

func (tx nodeUpdateDriverTx) Rollback() error {
	tx.state.rollbackCalls++
	return nil
}

type nodeUpdateDriverResult struct {
	state *nodeUpdateDriverState
}

func (nodeUpdateDriverResult) LastInsertId() (int64, error) { return 0, nil }

func (r nodeUpdateDriverResult) RowsAffected() (int64, error) {
	if r.state.rowsErr != nil {
		return 0, r.state.rowsErr
	}
	return r.state.rowsAffected, nil
}

type nodeUpdateDriverRows struct {
	values    [][]driver.Value
	rowOffset int
}

func (*nodeUpdateDriverRows) Columns() []string { return []string{"created_at", "host", "ssh_port"} }

func (*nodeUpdateDriverRows) Close() error { return nil }

func (r *nodeUpdateDriverRows) Next(dest []driver.Value) error {
	if r.rowOffset < len(r.values) {
		copy(dest, r.values[r.rowOffset])
		r.rowOffset++
		return nil
	}
	return io.EOF
}

func openNodeUpdateDriverDB(t *testing.T, state *nodeUpdateDriverState) *sql.DB {
	t.Helper()
	name := fmt.Sprintf("xui_nodes_update_test_%d", nodeUpdateDriverID.Add(1))
	sql.Register(name, nodeUpdateDriver{state: state})
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("sql.Open(%q) error = %v", name, err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close node update test DB: %v", err)
		}
	})
	return db
}

func assertNodeUpdateDriverQuery(t *testing.T, state *nodeUpdateDriverState, nodeID string) {
	t.Helper()
	if got := strings.Join(strings.Fields(state.query), " "); got != "SELECT created_at, host, ssh_port FROM nodes WHERE id = ? AND id NOT IN (SELECT node_id FROM removed_node_registrations)" {
		t.Fatalf("query = %q, want one parameterized created_at lookup", got)
	}
	if len(state.queryArgs) != 1 || state.queryArgs[0].Value != nodeID {
		t.Fatalf("query arguments = %#v, want one node ID %q", state.queryArgs, nodeID)
	}
}

func assertNodeUpdateDriverExec(t *testing.T, state *nodeUpdateDriverState, input nodes.Node) {
	t.Helper()
	if got := strings.Join(strings.Fields(state.execQuery), " "); got != "UPDATE nodes SET alias = ?, host = ?, ssh_port = ?, credential_id = ?, updated_at = ? WHERE id = ?" {
		t.Fatalf("exec query = %q, want one parameterized mutable-field update", got)
	}
	if len(state.execArgs) != 6 {
		t.Fatalf("exec arguments = %#v, want six mutable-field/update arguments", state.execArgs)
	}
	if state.execArgs[0].Value != input.Alias || state.execArgs[1].Value != input.Host || state.execArgs[2].Value != int64(input.SSHPort) || state.execArgs[3].Value != input.CredentialID || state.execArgs[5].Value != input.ID {
		t.Fatalf("exec arguments = %#v, want candidate fields and exact ID", state.execArgs)
	}
	updatedAt, ok := state.execArgs[4].Value.(string)
	if !ok {
		t.Fatalf("updated_at argument = %#v, want RFC3339 string", state.execArgs[4].Value)
	}
	parsed, err := time.Parse(time.RFC3339Nano, updatedAt)
	if err != nil || parsed.Location() != time.UTC {
		t.Fatalf("updated_at argument = %q, want UTC RFC3339 timestamp", updatedAt)
	}
}

var _ driver.Driver = nodeUpdateDriver{}
var _ driver.ConnBeginTx = (*nodeUpdateDriverConn)(nil)
var _ driver.QueryerContext = (*nodeUpdateDriverConn)(nil)
var _ driver.ExecerContext = (*nodeUpdateDriverConn)(nil)
var _ driver.Tx = nodeUpdateDriverTx{}
var _ driver.Rows = (*nodeUpdateDriverRows)(nil)
