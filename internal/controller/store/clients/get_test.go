package clients_test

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
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	client "github.com/wcyws/xui/internal/controller/clients"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

func TestRepositoryGetReadsExactGlobalClientAfterReopen(t *testing.T) {
	db, path := openClientDB(t)
	target := client.GlobalClient{
		ID:                   "client-get-target",
		Name:                 "Read Target",
		Email:                "target@example.com",
		VLESSUUID:            "vless-get-target",
		HY2Auth:              "hy2-get-target",
		XrayUserStatIdentity: "stat-get-target",
	}
	adjacent := client.GlobalClient{
		ID:                   "client-get-adjacent",
		Name:                 "Adjacent Client",
		Email:                "adjacent@example.com",
		VLESSUUID:            "vless-get-adjacent",
		HY2Auth:              "hy2-get-adjacent",
		XrayUserStatIdentity: "stat-get-adjacent",
	}
	writer := storeclients.NewRepository(db, storecore.NewTransactor(db))
	if _, err := writer.Create(context.Background(), target); err != nil {
		t.Fatalf("Create(target) error = %v", err)
	}
	if _, err := writer.Create(context.Background(), adjacent); err != nil {
		t.Fatalf("Create(adjacent) error = %v", err)
	}

	const (
		createdRaw = "2026-08-29T10:11:12.123456789+08:00"
		updatedRaw = "2026-08-29T10:11:13.987654321+08:00"
	)
	if _, err := db.Exec("UPDATE clients SET created_at = ?, updated_at = ? WHERE id = ?", createdRaw, updatedRaw, target.ID); err != nil {
		t.Fatalf("timestamp fixture update: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("reopen DB: %v", err)
	}
	defer reopened.Close()

	previousLogger := slog.Default()
	var logs bytes.Buffer
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	got, err := storeclients.NewRepository(reopened, &panicGetTxRunner{}).Get(context.Background(), target.ID)
	if err != nil {
		t.Fatalf("Get(target) error = %v", err)
	}
	createdAt, err := time.Parse(time.RFC3339Nano, createdRaw)
	if err != nil {
		t.Fatalf("parse expected created timestamp: %v", err)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, updatedRaw)
	if err != nil {
		t.Fatalf("parse expected updated timestamp: %v", err)
	}
	want := target
	want.CreatedAt = createdAt.UTC()
	want.UpdatedAt = updatedAt.UTC()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Get(target) = %#v, want %#v", got, want)
	}
	if got.CreatedAt.Location() != time.UTC || got.UpdatedAt.Location() != time.UTC {
		t.Fatalf("timestamps locations = (%v, %v), want UTC", got.CreatedAt.Location(), got.UpdatedAt.Location())
	}
	if !strings.Contains(logs.String(), storeclients.EventClientRepoGet) {
		t.Fatalf("Get() debug log = %q, want %q event", logs.String(), storeclients.EventClientRepoGet)
	}
	for _, forbidden := range []string{target.Name, target.Email, target.VLESSUUID, target.HY2Auth, target.XrayUserStatIdentity} {
		if strings.Contains(logs.String(), forbidden) {
			t.Fatalf("Get() debug log exposes %q: %q", forbidden, logs.String())
		}
	}
	var one int
	if err := reopened.QueryRow("SELECT 1").Scan(&one); err != nil {
		t.Fatalf("database after Get() = %v, want caller-owned DB to remain open", err)
	}
}

func TestRepositoryGetRejectsInvalidInputAndDependencies(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	repo := storeclients.NewRepository(db, &panicGetTxRunner{})
	for _, clientID := range []string{"", " ", " client", "client "} {
		t.Run(fmt.Sprintf("invalid_%q", clientID), func(t *testing.T) {
			got, err := repo.Get(context.Background(), clientID)
			assertClientGetError(t, err, derrors.CodeInvalid, "entity", clientID, nil)
			if !reflect.DeepEqual(got, client.GlobalClient{}) {
				t.Fatalf("Get(%q) = %#v, want zero client", clientID, got)
			}
		})
	}

	got, err := repo.Get(nil, "client-get-nil-context")
	assertClientGetError(t, err, derrors.CodeInvalid, "context", "client-get-nil-context", nil)
	if !reflect.DeepEqual(got, client.GlobalClient{}) {
		t.Fatalf("nil-context Get() = %#v, want zero client", got)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err = repo.Get(ctx, "client-get-canceled")
	assertClientGetError(t, err, storeclients.CodeClientRepoGetFailed, "context", "client-get-canceled", context.Canceled)
	if !reflect.DeepEqual(got, client.GlobalClient{}) {
		t.Fatalf("canceled Get() = %#v, want zero client", got)
	}

	var nilRepo *storeclients.Repository
	got, err = nilRepo.Get(context.Background(), "client-get-nil-repo")
	assertClientGetError(t, err, derrors.CodeUnavailable, "dependencies", "client-get-nil-repo", nil)
	if !reflect.DeepEqual(got, client.GlobalClient{}) {
		t.Fatalf("nil-repository Get() = %#v, want zero client", got)
	}

	got, err = storeclients.NewRepository(nil, nil).Get(context.Background(), "client-get-nil-db")
	assertClientGetError(t, err, derrors.CodeUnavailable, "dependencies", "client-get-nil-db", nil)
	if !reflect.DeepEqual(got, client.GlobalClient{}) {
		t.Fatalf("nil-DB Get() = %#v, want zero client", got)
	}
}

func TestRepositoryGetNotFoundPreservesSQLCauseAndExactID(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()

	got, err := storeclients.NewRepository(db, &panicGetTxRunner{}).Get(context.Background(), "client-get-missing")
	assertClientGetError(t, err, derrors.CodeNotFound, "lookup", "client-get-missing", sql.ErrNoRows)
	if !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("Get() error = %v, want not-found sentinel", err)
	}
	if !reflect.DeepEqual(got, client.GlobalClient{}) {
		t.Fatalf("missing Get() = %#v, want zero client", got)
	}
}

func TestRepositoryGetPreservesQueryCauseAndExactQuery(t *testing.T) {
	db := openClientGetDriverDB(t)
	defer db.Close()

	got, err := storeclients.NewRepository(db, nil).Get(context.Background(), "client-get-query")
	assertClientGetError(t, err, storeclients.CodeClientRepoGetFailed, "query", "client-get-query", errClientGetQuery)
	if !reflect.DeepEqual(got, client.GlobalClient{}) {
		t.Fatalf("query failure Get() = %#v, want zero client", got)
	}
}

func TestRepositoryGetPreservesScanAndTimestampDecodeCauses(t *testing.T) {
	t.Run("scan", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		input := validClient()
		input.ID = "client-get-scan"
		if _, err := storeclients.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		if _, err := db.Exec("ALTER TABLE clients RENAME TO clients_rows"); err != nil {
			t.Fatalf("scan fixture rename: %v", err)
		}
		if _, err := db.Exec(`CREATE VIEW clients AS
SELECT id, NULL AS name, email, vless_uuid, hy2_auth, xray_user_stat_identity, created_at, updated_at
FROM clients_rows`); err != nil {
			t.Fatalf("scan fixture view: %v", err)
		}

		got, err := storeclients.NewRepository(db, nil).Get(context.Background(), input.ID)
		assertClientGetError(t, err, storeclients.CodeClientRepoGetFailed, "query", input.ID, nil)
		var domainErr *derrors.DomainError
		if !errors.As(err, &domainErr) || domainErr.Err == nil {
			t.Fatalf("scan error = %v, want wrapped cause", err)
		}
		if !strings.Contains(domainErr.Err.Error(), "converting NULL to string is unsupported") {
			t.Fatalf("scan cause = %q, want NULL conversion diagnostic", domainErr.Err)
		}
		if !reflect.DeepEqual(got, client.GlobalClient{}) {
			t.Fatalf("scan failure Get() = %#v, want zero client", got)
		}
	})

	for _, tc := range []struct {
		name   string
		column string
		phase  string
	}{
		{name: "created", column: "created_at", phase: "parse_created_at"},
		{name: "updated", column: "updated_at", phase: "parse_updated_at"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := openClientDB(t)
			defer db.Close()
			input := validClient()
			input.ID = "client-get-parse-" + tc.name
			if _, err := storeclients.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input); err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			if _, err := db.Exec("UPDATE clients SET "+tc.column+" = ? WHERE id = ?", "not-a-rfc3339-timestamp", input.ID); err != nil {
				t.Fatalf("timestamp fixture update: %v", err)
			}

			got, err := storeclients.NewRepository(db, nil).Get(context.Background(), input.ID)
			assertClientGetError(t, err, storeclients.CodeClientRepoGetFailed, tc.phase, input.ID, nil)
			var parseErr *time.ParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("timestamp error = %v, want *time.ParseError cause", err)
			}
			if !reflect.DeepEqual(got, client.GlobalClient{}) {
				t.Fatalf("timestamp failure Get() = %#v, want zero client", got)
			}
		})
	}
}

func assertClientGetError(t *testing.T, err error, wantCode derrors.Code, wantPhase, clientID string, cause error) {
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
	if domainErr.Op != "storeclients.Repository.Get" {
		t.Fatalf("domain op = %q, want storeclients.Repository.Get", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storeclients.EventClientRepoGet},
		{Key: "phase", Value: wantPhase},
		{Key: "client_id", Value: clientID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if cause != nil && !errors.Is(err, cause) {
		t.Fatalf("error = %v, want cause %v", err, cause)
	}
}

type panicGetTxRunner struct{}

func (*panicGetTxRunner) WithTx(context.Context, func(*sql.Tx) error) error {
	panic("Get must not call TxRunner")
}

var (
	errClientGetQuery   = errors.New("controlled client get query failure")
	clientGetDriverOnce sync.Once
)

const clientGetTestDriverName = "xui_clients_get_test"

func openClientGetDriverDB(t *testing.T) *sql.DB {
	t.Helper()
	clientGetDriverOnce.Do(func() {
		sql.Register(clientGetTestDriverName, clientGetDriver{})
	})
	db, err := sql.Open(clientGetTestDriverName, "")
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close client get test DB: %v", err)
		}
	})
	return db
}

type clientGetDriver struct{}

func (clientGetDriver) Open(string) (driver.Conn, error) {
	return &clientGetDriverConn{}, nil
}

type clientGetDriverConn struct{}

func (*clientGetDriverConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("client get test driver does not prepare statements")
}

func (*clientGetDriverConn) Close() error { return nil }

func (*clientGetDriverConn) Begin() (driver.Tx, error) {
	return nil, errors.New("client get test driver must not begin transactions")
}

func (*clientGetDriverConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if got := strings.Join(strings.Fields(query), " "); got != "SELECT id, name, email, vless_uuid, hy2_auth, xray_user_stat_identity, created_at, updated_at FROM clients WHERE id = ?" {
		return nil, fmt.Errorf("unexpected client get query %q", got)
	}
	if len(args) != 1 || args[0].Value != "client-get-query" {
		return nil, fmt.Errorf("unexpected client get arguments %#v", args)
	}
	return nil, errClientGetQuery
}

var _ driver.Driver = clientGetDriver{}
var _ driver.Conn = (*clientGetDriverConn)(nil)
var _ driver.QueryerContext = (*clientGetDriverConn)(nil)
var _ storeclients.TxRunner = (*panicGetTxRunner)(nil)
