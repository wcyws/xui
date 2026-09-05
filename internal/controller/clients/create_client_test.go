package clients_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	client "github.com/wcyws/xui/internal/controller/clients"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

func TestClientCreatorCreateClientPassesExactInputsOnceAndReturnsPersistedClient(t *testing.T) {
	ctx := context.WithValue(context.Background(), clientCreateContextKey("request"), "value")
	input := client.GlobalClient{
		ID:                   "client-create-exact",
		Name:                 "display-name",
		Email:                "email@example.com",
		VLESSUUID:            "vless-uuid",
		HY2Auth:              "hy2-auth",
		XrayUserStatIdentity: "xray-stat-identity",
	}
	persisted := input
	persisted.CreatedAt = time.Date(2026, time.September, 5, 3, 4, 5, 6, time.UTC)
	persisted.UpdatedAt = time.Date(2026, time.September, 5, 3, 5, 6, 7, time.UTC)
	provider := &recordingClientCreatorRepository{value: persisted}

	got, err := client.NewClientCreator(provider).CreateClient(ctx, input)
	if err != nil {
		t.Fatalf("CreateClient() error = %v", err)
	}
	if !reflect.DeepEqual(got, persisted) {
		t.Fatalf("CreateClient() = %#v, want %#v", got, persisted)
	}
	if provider.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", provider.calls)
	}
	if provider.ctx != ctx {
		t.Fatalf("provider context = %p, want exact caller context %p", provider.ctx, ctx)
	}
	if !reflect.DeepEqual(provider.input, input) {
		t.Fatalf("provider input = %#v, want exact input %#v", provider.input, input)
	}
}

func TestClientCreatorCreateClientReturnsProviderErrorsUnchangedAndZero(t *testing.T) {
	providerCause := errors.New("provider failure")
	conflict := derrors.New(derrors.CodeConflict, "client already exists")
	input := client.GlobalClient{
		ID:                   "client-create-error",
		Name:                 "display-name",
		Email:                "email@example.com",
		VLESSUUID:            "vless-uuid",
		HY2Auth:              "hy2-auth",
		XrayUserStatIdentity: "xray-stat-identity",
	}
	tests := []struct {
		name string
		err  error
		ctx  context.Context
	}{
		{name: "arbitrary", err: providerCause, ctx: context.Background()},
		{name: "cancellation", err: context.Canceled, ctx: canceledClientCreateContext()},
		{name: "conflict", err: conflict, ctx: context.Background()},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			provider := &recordingClientCreatorRepository{
				value: input,
				err:   tc.err,
			}

			got, err := client.NewClientCreator(provider).CreateClient(tc.ctx, input)
			if err != tc.err {
				t.Fatalf("CreateClient() error = %p, want exact provider error %p", err, tc.err)
			}
			if !reflect.DeepEqual(got, client.GlobalClient{}) {
				t.Fatalf("CreateClient() = %#v, want zero client on error", got)
			}
			if provider.calls != 1 {
				t.Fatalf("provider calls = %d, want 1", provider.calls)
			}
			if provider.ctx != tc.ctx {
				t.Fatalf("provider context = %p, want exact caller context %p", provider.ctx, tc.ctx)
			}
			if !reflect.DeepEqual(provider.input, input) {
				t.Fatalf("provider input = %#v, want exact input %#v", provider.input, input)
			}
			if tc.name == "conflict" && !errors.Is(err, derrors.ErrConflict) {
				t.Fatalf("conflict error = %v, want recognizable conflict", err)
			}
		})
	}
}

func TestClientCreatorRealCreateCloseReopenAndReadBack(t *testing.T) {
	ctx := context.Background()
	db, path := openClientCreatorDB(t, ctx)
	provider := storeclients.NewRepository(db, storecore.NewTransactor(db))
	input := client.GlobalClient{
		ID:                   "client-create-real",
		Name:                 "real display name",
		Email:                "real@example.com",
		VLESSUUID:            "real-vless-uuid",
		HY2Auth:              "real-hy2-auth",
		XrayUserStatIdentity: "real-xray-stat",
	}

	created, err := client.NewClientCreator(provider).CreateClient(ctx, input)
	if err != nil {
		t.Fatalf("C09-F01 CreateClient() error = %v", err)
	}
	if created.ID != input.ID || created.Name != input.Name || created.Email != input.Email || created.VLESSUUID != input.VLESSUUID || created.HY2Auth != input.HY2Auth || created.XrayUserStatIdentity != input.XrayUserStatIdentity {
		t.Fatalf("created client = %#v, want persisted input fields", created)
	}
	if created.CreatedAt.IsZero() || !created.CreatedAt.Equal(created.UpdatedAt) || created.CreatedAt.Location() != time.UTC {
		t.Fatalf("created timestamps = %#v/%#v, want one UTC timestamp", created.CreatedAt, created.UpdatedAt)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial database: %v", err)
	}

	reopened, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("reopen OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	if _, err := app.RunControllerMigrations(ctx, reopened); err != nil {
		t.Fatalf("rerun Controller migrations after reopen: %v", err)
	}

	got, err := client.NewClientReader(storeclients.NewRepository(reopened, nil)).GetClient(ctx, input.ID)
	if err != nil {
		t.Fatalf("C01-F12 readback error = %v", err)
	}
	if !reflect.DeepEqual(got, created) {
		t.Fatalf("C01-F12 readback = %#v, want %#v", got, created)
	}
}

func TestClientCreatorRealDuplicateIdentityReturnsConflictWithoutExtraRow(t *testing.T) {
	ctx := context.Background()
	db, _ := openClientCreatorDB(t, ctx)
	provider := storeclients.NewRepository(db, storecore.NewTransactor(db))
	input := client.GlobalClient{
		ID:                   "client-create-duplicate",
		Name:                 "first display name",
		Email:                "first@example.com",
		VLESSUUID:            "first-vless-uuid",
		HY2Auth:              "first-hy2-auth",
		XrayUserStatIdentity: "first-xray-stat",
	}

	first, err := client.NewClientCreator(provider).CreateClient(ctx, input)
	if err != nil {
		t.Fatalf("first CreateClient() error = %v", err)
	}
	duplicate := input
	duplicate.Name = "second display name"
	duplicate.Email = "second@example.com"
	duplicate.VLESSUUID = "second-vless-uuid"
	duplicate.HY2Auth = "second-hy2-auth"
	duplicate.XrayUserStatIdentity = "second-xray-stat"

	got, err := client.NewClientCreator(provider).CreateClient(ctx, duplicate)
	if err == nil {
		t.Fatal("duplicate CreateClient() error = nil, want conflict")
	}
	if !errors.Is(err, derrors.ErrConflict) {
		t.Fatalf("duplicate CreateClient() error = %v, want recognizable conflict", err)
	}
	if !reflect.DeepEqual(got, client.GlobalClient{}) {
		t.Fatalf("duplicate CreateClient() = %#v, want zero client", got)
	}

	var rowCount int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM clients WHERE id = ?", input.ID).Scan(&rowCount); err != nil {
		t.Fatalf("count duplicate client rows: %v", err)
	}
	if rowCount != 1 {
		t.Fatalf("duplicate client row count = %d, want 1", rowCount)
	}
	persisted, err := storeclients.NewRepository(db, nil).Get(ctx, input.ID)
	if err != nil {
		t.Fatalf("read original client after duplicate: %v", err)
	}
	if !reflect.DeepEqual(persisted, first) {
		t.Fatalf("original client after duplicate = %#v, want %#v", persisted, first)
	}
}

type recordingClientCreatorRepository struct {
	value client.GlobalClient
	err   error
	ctx   context.Context
	input client.GlobalClient
	calls int
}

func (r *recordingClientCreatorRepository) Create(ctx context.Context, input client.GlobalClient) (client.GlobalClient, error) {
	r.calls++
	r.ctx = ctx
	r.input = input
	if r.err != nil {
		return r.value, r.err
	}
	return r.value, nil
}

type clientCreateContextKey string

func canceledClientCreateContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func openClientCreatorDB(t *testing.T, ctx context.Context) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	return db, path
}

var _ client.ClientCreatorRepository = (*recordingClientCreatorRepository)(nil)
