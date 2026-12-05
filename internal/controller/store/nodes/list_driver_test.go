package nodes_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"

	"github.com/wcyws/xui/internal/controller/nodes"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
)

var (
	errNodeListDriverQuery = errors.New("controlled node list query failure")
	errNodeListDriverRows  = errors.New("controlled node list rows iteration failure")
)

const nodeListTestDriverName = "xui_nodes_list_test"

var nodeListTestDriverOnce sync.Once

func TestRepositoryListQueryFailurePreservesCause(t *testing.T) {
	db := openNodeListDriverDB(t, "query-error")

	got, err := storenodes.NewRepository(db, nil).List(context.Background(), nodes.NodeFilter{})
	assertNodeListError(t, err, storenodes.CodeNodeRepoListFailed, "query", errNodeListDriverQuery)
	if got != nil {
		t.Fatalf("query failure List() slice = %#v, want nil", got)
	}
}

func TestRepositoryListRowsIterationFailurePreservesCauseAndNoPartialRows(t *testing.T) {
	db := openNodeListDriverDB(t, "rows-error")

	got, err := storenodes.NewRepository(db, nil).List(context.Background(), nodes.NodeFilter{})
	assertNodeListError(t, err, storenodes.CodeNodeRepoListFailed, "rows", errNodeListDriverRows)
	if got != nil {
		t.Fatalf("rows failure List() slice = %#v, want nil/no partial rows", got)
	}
}

func openNodeListDriverDB(t *testing.T, mode string) *sql.DB {
	t.Helper()
	nodeListTestDriverOnce.Do(func() {
		sql.Register(nodeListTestDriverName, nodeListDriver{})
	})
	db, err := sql.Open(nodeListTestDriverName, mode)
	if err != nil {
		t.Fatalf("sql.Open(%q) error = %v", mode, err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close node list test DB: %v", err)
		}
	})
	return db
}

type nodeListDriver struct{}

func (nodeListDriver) Open(name string) (driver.Conn, error) {
	return &nodeListDriverConn{mode: name}, nil
}

type nodeListDriverConn struct {
	mode string
}

func (*nodeListDriverConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("node list test driver does not prepare statements")
}

func (*nodeListDriverConn) Close() error { return nil }

func (*nodeListDriverConn) Begin() (driver.Tx, error) {
	return nil, errors.New("node list test driver must not begin transactions")
}

func (c *nodeListDriverConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(args) != 0 {
		return nil, fmt.Errorf("node list query received %d parameters", len(args))
	}
	if got := strings.Join(strings.Fields(query), " "); got != "SELECT id, alias, host, ssh_port, credential_id, created_at, updated_at FROM nodes WHERE id NOT IN (SELECT node_id FROM removed_node_registrations) ORDER BY id ASC" {
		return nil, fmt.Errorf("unexpected node list query %q", got)
	}
	switch c.mode {
	case "query-error":
		return nil, errNodeListDriverQuery
	case "rows-error":
		return &nodeListRows{values: nodeListValues(), nextErr: errNodeListDriverRows}, nil
	default:
		return nil, fmt.Errorf("unknown node list test driver mode %q", c.mode)
	}
}

type nodeListRows struct {
	values    [][]driver.Value
	nextErr   error
	errSent   bool
	rowOffset int
}

func (*nodeListRows) Columns() []string {
	return []string{"id", "alias", "host", "ssh_port", "credential_id", "created_at", "updated_at"}
}

func (r *nodeListRows) Close() error { return nil }

func (r *nodeListRows) Next(dest []driver.Value) error {
	if r.rowOffset < len(r.values) {
		copy(dest, r.values[r.rowOffset])
		r.rowOffset++
		return nil
	}
	if r.nextErr != nil && !r.errSent {
		r.errSent = true
		return r.nextErr
	}
	return io.EOF
}

func nodeListValues() [][]driver.Value {
	return [][]driver.Value{{
		"node-list-driver-a",
		"driver-a",
		"driver.internal",
		int64(22),
		"credential-driver-a",
		"2026-08-11T10:11:12.123456789+08:00",
		"2026-08-11T10:11:13.987654321+08:00",
	}}
}

var _ driver.Driver = nodeListDriver{}
var _ driver.Conn = (*nodeListDriverConn)(nil)
var _ driver.QueryerContext = (*nodeListDriverConn)(nil)
var _ driver.Rows = (*nodeListRows)(nil)
