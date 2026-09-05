package clients_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	client "github.com/wcyws/xui/internal/controller/clients"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

func TestClientReaderGetClientPassesExactInputsAndLogsOpaqueSuccess(t *testing.T) {
	ctx := context.WithValue(context.Background(), clientGetContextKey("request"), "value")
	expected := client.GlobalClient{
		ID:                   "client-reader-exact",
		Name:                 "display-only",
		Email:                "email-only@example.com",
		VLESSUUID:            "vless-only",
		HY2Auth:              "hy2-only",
		XrayUserStatIdentity: "stats-only",
		CreatedAt:            time.Date(2026, time.September, 5, 1, 2, 3, 4, time.UTC),
		UpdatedAt:            time.Date(2026, time.September, 5, 2, 3, 4, 5, time.UTC),
	}
	getter := &recordingClientGetter{value: expected}

	previousLogger := slog.Default()
	var logs bytes.Buffer
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	got, err := client.NewClientReader(getter).GetClient(ctx, expected.ID)
	if err != nil {
		t.Fatalf("GetClient() error = %v", err)
	}
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("GetClient() = %#v, want %#v", got, expected)
	}
	if getter.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", getter.calls)
	}
	if getter.ctx != ctx {
		t.Fatalf("provider context = %p, want exact caller context %p", getter.ctx, ctx)
	}
	if getter.id != expected.ID {
		t.Fatalf("provider ID = %q, want exact ID %q", getter.id, expected.ID)
	}

	logText := logs.String()
	if strings.Count(logText, "msg=CLIENT_GET") != 1 {
		t.Fatalf("CLIENT_GET log count = %d, want 1: %q", strings.Count(logText, "msg=CLIENT_GET"), logText)
	}
	if !strings.Contains(logText, "client_id="+expected.ID) {
		t.Fatalf("CLIENT_GET log = %q, want opaque client_id", logText)
	}
	if strings.Contains(logText, "op=") {
		t.Fatalf("CLIENT_GET log = %q, want no additional operation field", logText)
	}
	for _, forbidden := range []string{
		expected.Name,
		expected.Email,
		expected.VLESSUUID,
		expected.HY2Auth,
		expected.XrayUserStatIdentity,
	} {
		if strings.Contains(logText, forbidden) {
			t.Fatalf("CLIENT_GET log exposes %q: %q", forbidden, logText)
		}
	}
}

func TestClientReaderGetClientReturnsProviderErrorsUnchanged(t *testing.T) {
	providerCause := errors.New("provider failure")
	notFound := derrors.New(derrors.CodeNotFound, "client was not found")
	tests := []struct {
		name string
		err  error
		ctx  context.Context
	}{
		{name: "not_found", err: notFound, ctx: context.Background()},
		{name: "arbitrary", err: providerCause, ctx: context.Background()},
		{name: "cancellation", err: context.Canceled, ctx: canceledContext()},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			getter := &recordingClientGetter{err: tc.err}
			got, err := client.NewClientReader(getter).GetClient(tc.ctx, "client-reader-error")
			if err != tc.err {
				t.Fatalf("GetClient() error = %p, want exact provider error %p", err, tc.err)
			}
			if !reflect.DeepEqual(got, client.GlobalClient{}) {
				t.Fatalf("GetClient() = %#v, want zero client on error", got)
			}
			if getter.calls != 1 || getter.ctx != tc.ctx || getter.id != "client-reader-error" {
				t.Fatalf("provider call = count %d/context %p/ID %q, want 1/%p/%q", getter.calls, getter.ctx, getter.id, tc.ctx, "client-reader-error")
			}
			if tc.name == "not_found" && !errors.Is(err, derrors.ErrNotFound) {
				t.Fatalf("not-found error = %v, want recognizable not-found", err)
			}
		})
	}
}

func TestClientReaderGetClientRealRepositoryAfterCloseReopen(t *testing.T) {
	ctx := context.Background()
	db, path := openClientReaderDB(t, ctx)
	writer := storeclients.NewRepository(db, storecore.NewTransactor(db))
	inputs := []client.GlobalClient{
		{
			ID:                   "client-reader-alpha",
			Name:                 "reader alpha",
			Email:                "reader-alpha@example.com",
			VLESSUUID:            "reader-vless-alpha",
			HY2Auth:              "reader-hy2-alpha",
			XrayUserStatIdentity: "reader-stat-alpha",
		},
		{
			ID:                   "client-reader-zulu",
			Name:                 "reader zulu",
			Email:                "reader-zulu@example.com",
			VLESSUUID:            "reader-vless-zulu",
			HY2Auth:              "reader-hy2-zulu",
			XrayUserStatIdentity: "reader-stat-zulu",
		},
	}
	want := make(map[string]client.GlobalClient, len(inputs))
	for _, input := range inputs {
		persisted, err := writer.Create(ctx, input)
		if err != nil {
			t.Fatalf("ClientRepo.Create(%q) error = %v", input.ID, err)
		}
		want[input.ID] = persisted
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close initial database: %v", err)
	}
	reopened, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("reopen database: %v", err)
	}
	defer reopened.Close()
	if _, err := app.RunControllerMigrations(ctx, reopened); err != nil {
		t.Fatalf("rerun migrations after reopen: %v", err)
	}

	reader := client.NewClientReader(storeclients.NewRepository(reopened, nil))
	got := make([]client.GlobalClient, 0, len(inputs))
	for _, input := range inputs {
		entity, err := reader.GetClient(ctx, input.ID)
		if err != nil {
			t.Fatalf("GetClient(%q) error = %v", input.ID, err)
		}
		if !reflect.DeepEqual(entity, want[input.ID]) {
			t.Fatalf("GetClient(%q) = %#v, want persisted %#v", input.ID, entity, want[input.ID])
		}
		got = append(got, entity)
	}
	if reflect.DeepEqual(got[0], got[1]) {
		t.Fatalf("different exact IDs returned identical rows: %#v", got)
	}

	missing, err := reader.GetClient(ctx, "client-reader-missing")
	if err == nil {
		t.Fatal("GetClient(missing) error = nil, want not-found")
	}
	if !reflect.DeepEqual(missing, client.GlobalClient{}) {
		t.Fatalf("GetClient(missing) = %#v, want zero client", missing)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Code != derrors.CodeNotFound {
		t.Fatalf("GetClient(missing) error = %v, want CodeNotFound", err)
	}
	if !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("GetClient(missing) error = %v, want recognizable not-found", err)
	}
}

func canceledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

type recordingClientGetter struct {
	value client.GlobalClient
	err   error
	calls int
	ctx   context.Context
	id    string
}

func (g *recordingClientGetter) Get(ctx context.Context, clientID string) (client.GlobalClient, error) {
	g.calls++
	g.ctx = ctx
	g.id = clientID
	if g.err != nil {
		return client.GlobalClient{}, g.err
	}
	return g.value, nil
}

type clientGetContextKey string

func openClientReaderDB(t *testing.T, ctx context.Context) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		_ = db.Close()
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	return db, path
}

var _ client.ClientGetter = (*recordingClientGetter)(nil)
var _ client.ClientGetter = (*storeclients.Repository)(nil)
