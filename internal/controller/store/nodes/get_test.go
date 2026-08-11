package nodes_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
)

func TestRepositoryGet(t *testing.T) {
	t.Run("reads exact row after reopen and preserves database", func(t *testing.T) {
		db, path := openNodeDB(t)
		credential := seedNodeListCredential(t, db, "credential-get-read")
		creator := storenodes.NewRepository(db, storecore.NewTransactor(db))
		want, err := creator.Create(context.Background(), nodes.Node{
			ID:           "node-get-target",
			Alias:        "target",
			Host:         "target.internal",
			SSHPort:      22,
			CredentialID: credential.ID,
		})
		if err != nil {
			t.Fatalf("Create(target) error = %v", err)
		}
		if _, err := creator.Create(context.Background(), nodes.Node{
			ID:           "node-get-target-adjacent",
			Alias:        "adjacent",
			Host:         "adjacent.internal",
			SSHPort:      2222,
			CredentialID: credential.ID,
		}); err != nil {
			t.Fatalf("Create(adjacent) error = %v", err)
		}
		const (
			createdRaw = "2026-08-11T10:11:12.123456789+08:00"
			updatedRaw = "2026-08-11T10:11:13.987654321+08:00"
		)
		if _, err := db.Exec("UPDATE nodes SET created_at = ?, updated_at = ? WHERE id = ?", createdRaw, updatedRaw, want.ID); err != nil {
			t.Fatalf("timestamp fixture update: %v", err)
		}
		before := snapshotNodeListDB(t, db)
		if err := db.Close(); err != nil {
			t.Fatalf("close initial DB: %v", err)
		}
		reopened, err := openReopenedNodeDB(path)
		if err != nil {
			t.Fatalf("reopen DB: %v", err)
		}
		defer reopened.Close()

		got, err := storenodes.NewRepository(reopened, nil).Get(context.Background(), want.ID)
		if err != nil {
			t.Fatalf("Get(target) error = %v", err)
		}
		wantCreated, err := time.Parse(time.RFC3339Nano, createdRaw)
		if err != nil {
			t.Fatalf("parse expected created timestamp: %v", err)
		}
		wantUpdated, err := time.Parse(time.RFC3339Nano, updatedRaw)
		if err != nil {
			t.Fatalf("parse expected updated timestamp: %v", err)
		}
		want.CreatedAt = wantCreated.UTC()
		want.UpdatedAt = wantUpdated.UTC()
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("Get(target) = %#v, want %#v", got, want)
		}
		if got.CreatedAt.Location() != time.UTC || got.UpdatedAt.Location() != time.UTC {
			t.Fatalf("timestamps locations = (%v, %v), want UTC", got.CreatedAt.Location(), got.UpdatedAt.Location())
		}

		missing, err := storenodes.NewRepository(reopened, nil).Get(context.Background(), "node-get-missing")
		assertNodeGetError(t, err, derrors.CodeNotFound, "lookup", "node-get-missing", sql.ErrNoRows)
		if !reflect.DeepEqual(missing, nodes.Node{}) {
			t.Fatalf("Get(missing) = %#v, want zero node", missing)
		}
		after := snapshotNodeListDB(t, reopened)
		if !reflect.DeepEqual(after, before) {
			t.Fatalf("Get() changed database snapshot:\nbefore=%#v\nafter=%#v", before, after)
		}
	})

	t.Run("rejects invalid input and dependencies", func(t *testing.T) {
		db, _ := openNodeDB(t)
		defer db.Close()
		validRepo := storenodes.NewRepository(db, nil)
		for _, nodeID := range []string{"", " ", " node", "node ", "node\t"} {
			t.Run(fmt.Sprintf("invalid_%q", nodeID), func(t *testing.T) {
				got, err := validRepo.Get(context.Background(), nodeID)
				assertNodeGetError(t, err, derrors.CodeInvalid, "entity", nodeID, nil)
				if !reflect.DeepEqual(got, nodes.Node{}) {
					t.Fatalf("Get(%q) = %#v, want zero node", nodeID, got)
				}
			})
		}

		var nilRepo *storenodes.Repository
		got, err := nilRepo.Get(context.Background(), "node-get-nil-repo")
		assertNodeGetError(t, err, derrors.CodeUnavailable, "dependencies", "node-get-nil-repo", nil)
		if !reflect.DeepEqual(got, nodes.Node{}) {
			t.Fatalf("nil repository Get() = %#v, want zero node", got)
		}

		got, err = storenodes.NewRepository(nil, nil).Get(context.Background(), "node-get-nil-db")
		assertNodeGetError(t, err, derrors.CodeUnavailable, "dependencies", "node-get-nil-db", nil)
		if !reflect.DeepEqual(got, nodes.Node{}) {
			t.Fatalf("nil DB Get() = %#v, want zero node", got)
		}

		got, err = validRepo.Get(nil, "node-get-nil-context")
		assertNodeGetError(t, err, derrors.CodeInvalid, "context", "node-get-nil-context", nil)
		if !reflect.DeepEqual(got, nodes.Node{}) {
			t.Fatalf("nil context Get() = %#v, want zero node", got)
		}
	})

	t.Run("preserves cancellation cause", func(t *testing.T) {
		db, _ := openNodeDB(t)
		defer db.Close()
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		got, err := storenodes.NewRepository(db, nil).Get(ctx, "node-get-canceled")
		assertNodeGetError(t, err, storenodes.CodeNodeRepoGetFailed, "context", "node-get-canceled", context.Canceled)
		if !reflect.DeepEqual(got, nodes.Node{}) {
			t.Fatalf("canceled Get() = %#v, want zero node", got)
		}
	})

	t.Run("preserves query cause and exact query", func(t *testing.T) {
		db := openNodeGetDriverDB(t, "query-error")
		got, err := storenodes.NewRepository(db, nil).Get(context.Background(), "node-get-query")
		assertNodeGetError(t, err, storenodes.CodeNodeRepoGetFailed, "query", "node-get-query", errNodeGetQuery)
		if !reflect.DeepEqual(got, nodes.Node{}) {
			t.Fatalf("query failure Get() = %#v, want zero node", got)
		}
	})

	t.Run("preserves closed database cause", func(t *testing.T) {
		db, _ := openNodeDB(t)
		if err := db.Close(); err != nil {
			t.Fatalf("close DB: %v", err)
		}

		got, err := storenodes.NewRepository(db, nil).Get(context.Background(), "node-get-closed")
		assertNodeGetError(t, err, storenodes.CodeNodeRepoGetFailed, "query", "node-get-closed", nil)
		if !reflect.DeepEqual(got, nodes.Node{}) {
			t.Fatalf("closed DB Get() = %#v, want zero node", got)
		}
		var domainErr *derrors.DomainError
		if !errors.As(err, &domainErr) || domainErr.Err == nil {
			t.Fatalf("closed DB error = %v, want concrete wrapped cause", err)
		}
		if !strings.Contains(domainErr.Err.Error(), "sql: database is closed") {
			t.Fatalf("closed DB cause = %q, want database-closed cause", domainErr.Err)
		}
	})

	t.Run("preserves timestamp causes and zero result", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			column string
			phase  string
		}{
			{name: "created", column: "created_at", phase: "parse_created_at"},
			{name: "updated", column: "updated_at", phase: "parse_updated_at"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				db, _ := openNodeDB(t)
				defer db.Close()
				credential := seedNodeListCredential(t, db, "credential-get-parse-"+tc.name)
				const nodeID = "node-get-parse"
				if _, err := storenodes.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), nodes.Node{
					ID:           nodeID,
					Alias:        "parse",
					Host:         "parse.internal",
					SSHPort:      22,
					CredentialID: credential.ID,
				}); err != nil {
					t.Fatalf("Create() error = %v", err)
				}
				if _, err := db.Exec("UPDATE nodes SET "+tc.column+" = ? WHERE id = ?", "not-a-rfc3339-timestamp", nodeID); err != nil {
					t.Fatalf("timestamp fixture update: %v", err)
				}

				got, err := storenodes.NewRepository(db, nil).Get(context.Background(), nodeID)
				assertNodeGetError(t, err, storenodes.CodeNodeRepoGetFailed, tc.phase, nodeID, nil)
				var parseErr *time.ParseError
				if !errors.As(err, &parseErr) {
					t.Fatalf("timestamp error = %v, want *time.ParseError cause", err)
				}
				if !reflect.DeepEqual(got, nodes.Node{}) {
					t.Fatalf("timestamp failure Get() = %#v, want zero node", got)
				}
			})
		}
	})
}

func assertNodeGetError(t *testing.T, err error, wantCode derrors.Code, wantPhase, nodeID string, cause error) {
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
	if domainErr.Op != "storenodes.Repository.Get" {
		t.Fatalf("domain op = %q, want storenodes.Repository.Get", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storenodes.EventNodeRepoGet},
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

var (
	errNodeGetQuery   = errors.New("controlled node get query failure")
	nodeGetDriverOnce sync.Once
)

const nodeGetTestDriverName = "xui_nodes_get_test"

func openNodeGetDriverDB(t *testing.T, mode string) *sql.DB {
	t.Helper()
	nodeGetDriverOnce.Do(func() {
		sql.Register(nodeGetTestDriverName, nodeGetDriver{})
	})
	db, err := sql.Open(nodeGetTestDriverName, mode)
	if err != nil {
		t.Fatalf("sql.Open(%q) error = %v", mode, err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close node get test DB: %v", err)
		}
	})
	return db
}

type nodeGetDriver struct{}

func (nodeGetDriver) Open(name string) (driver.Conn, error) {
	return &nodeGetDriverConn{mode: name}, nil
}

type nodeGetDriverConn struct {
	mode string
}

func (*nodeGetDriverConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("node get test driver does not prepare statements")
}

func (*nodeGetDriverConn) Close() error { return nil }

func (*nodeGetDriverConn) Begin() (driver.Tx, error) {
	return nil, errors.New("node get test driver must not begin transactions")
}

func (c *nodeGetDriverConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if got := strings.Join(strings.Fields(query), " "); got != "SELECT id, alias, host, ssh_port, credential_id, created_at, updated_at FROM nodes WHERE id = ?" {
		return nil, fmt.Errorf("unexpected node get query %q", got)
	}
	if len(args) != 1 || args[0].Value != "node-get-query" {
		return nil, fmt.Errorf("unexpected node get arguments %#v", args)
	}
	if c.mode != "query-error" {
		return nil, fmt.Errorf("unknown node get test driver mode %q", c.mode)
	}
	return nil, errNodeGetQuery
}

var _ driver.Driver = nodeGetDriver{}
var _ driver.Conn = (*nodeGetDriverConn)(nil)
var _ driver.QueryerContext = (*nodeGetDriverConn)(nil)
