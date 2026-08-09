package credentials_test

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

	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
)

var (
	errListDriverQuery = errors.New("controlled list query failure")
	errListDriverRows  = errors.New("controlled list rows iteration failure")
)

const listTestDriverName = "xui_credentials_list_test"

var listTestDriverOnce sync.Once

func TestCredentialRepositoryListQueryFailurePreservesCause(t *testing.T) {
	db := openListDriverDB(t, "query-error")

	got, err := storecredentials.NewRepository(db, nil).List(context.Background())
	assertListError(t, err, storecredentials.CodeCredentialRepoListFailed, "query", errListDriverQuery)
	if got != nil {
		t.Fatalf("query failure List() slice = %#v, want nil", got)
	}
}

func TestCredentialRepositoryListRowsIterationFailurePreservesCauseAndNoPartialRows(t *testing.T) {
	db := openListDriverDB(t, "rows-error")

	got, err := storecredentials.NewRepository(db, nil).List(context.Background())
	assertListError(t, err, storecredentials.CodeCredentialRepoListFailed, "rows", errListDriverRows)
	if got != nil {
		t.Fatalf("rows failure List() slice = %#v, want nil/no partial rows", got)
	}
}

func openListDriverDB(t *testing.T, mode string) *sql.DB {
	t.Helper()
	listTestDriverOnce.Do(func() {
		sql.Register(listTestDriverName, listDriver{})
	})
	db, err := sql.Open(listTestDriverName, mode)
	if err != nil {
		t.Fatalf("sql.Open(%q) error = %v", mode, err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close list test DB: %v", err)
		}
	})
	return db
}

type listDriver struct{}

func (listDriver) Open(name string) (driver.Conn, error) {
	return &listDriverConn{mode: name}, nil
}

type listDriverConn struct {
	mode string
}

func (*listDriverConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("list test driver does not prepare statements")
}

func (*listDriverConn) Close() error { return nil }

func (*listDriverConn) Begin() (driver.Tx, error) {
	return nil, errors.New("list test driver must not begin transactions")
}

func (c *listDriverConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(args) != 0 {
		return nil, fmt.Errorf("list query received %d parameters", len(args))
	}
	if got := strings.Join(strings.Fields(query), " "); got != "SELECT id, name, kind, username, encrypted_secret, created_at, updated_at FROM ssh_credentials ORDER BY id ASC" {
		return nil, fmt.Errorf("unexpected list query %q", got)
	}
	switch c.mode {
	case "query-error":
		return nil, errListDriverQuery
	case "rows-error":
		return &listDriverRows{values: listDriverValues(), nextErr: errListDriverRows}, nil
	default:
		return nil, fmt.Errorf("unknown list test driver mode %q", c.mode)
	}
}

type listDriverRows struct {
	values    [][]driver.Value
	nextErr   error
	errSent   bool
	rowOffset int
}

func (*listDriverRows) Columns() []string {
	return []string{"id", "name", "kind", "username", "encrypted_secret", "created_at", "updated_at"}
}

func (r *listDriverRows) Close() error { return nil }

func (r *listDriverRows) Next(dest []driver.Value) error {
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

func listDriverValues() [][]driver.Value {
	return [][]driver.Value{
		{
			"credential-list-driver-a",
			"driver-a",
			"password",
			"root-a",
			[]byte("opaque-driver-a"),
			"2026-08-09T10:11:12.123456789+08:00",
			"2026-08-09T10:11:13.987654321+08:00",
		},
	}
}

var _ driver.Driver = listDriver{}
var _ driver.Conn = (*listDriverConn)(nil)
var _ driver.QueryerContext = (*listDriverConn)(nil)
var _ driver.Rows = (*listDriverRows)(nil)
