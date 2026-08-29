package clients_test

import (
	"context"
	"database/sql"
	"errors"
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
	"modernc.org/sqlite"
)

func TestRepositoryCreatePersistsExplicitIdentitiesAfterReopen(t *testing.T) {
	db, path := openClientDB(t)

	input := client.GlobalClient{
		ID:                   "client-1",
		Name:                 "Alice",
		Email:                "alice@example.com",
		VLESSUUID:            "vless-uuid-1",
		HY2Auth:              "hy2-auth-1",
		XrayUserStatIdentity: "xui-stat-1",
		CreatedAt:            time.Unix(7, 8),
		UpdatedAt:            time.Unix(9, 10),
	}
	inputBefore := input
	runner := &countingRunner{runner: storecore.NewTransactor(db)}
	created, err := storeclients.NewRepository(db, runner).Create(context.Background(), input)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if runner.calls != 1 {
		t.Fatalf("WithTx calls = %d, want 1", runner.calls)
	}
	if !reflect.DeepEqual(input, inputBefore) {
		t.Fatalf("Create() mutated input: got %#v want %#v", input, inputBefore)
	}
	if created.ID != input.ID || created.Name != input.Name || created.Email != input.Email ||
		created.VLESSUUID != input.VLESSUUID || created.HY2Auth != input.HY2Auth ||
		created.XrayUserStatIdentity != input.XrayUserStatIdentity {
		t.Fatalf("created client = %#v, want explicit input identities", created)
	}
	if !created.CreatedAt.Equal(created.UpdatedAt) || created.CreatedAt.Location() != time.UTC {
		t.Fatalf("created timestamps = (%s, %s), want same UTC instant", created.CreatedAt, created.UpdatedAt)
	}
	if !created.CreatedAt.After(input.UpdatedAt) {
		t.Fatalf("created timestamp = %s, want repository-owned timestamp", created.CreatedAt)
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

	var got client.GlobalClient
	var createdAt, updatedAt string
	if err := reopened.QueryRow(`
SELECT id, name, email, vless_uuid, hy2_auth, xray_user_stat_identity, created_at, updated_at
FROM clients WHERE id = ?`, input.ID).Scan(
		&got.ID,
		&got.Name,
		&got.Email,
		&got.VLESSUUID,
		&got.HY2Auth,
		&got.XrayUserStatIdentity,
		&createdAt,
		&updatedAt,
	); err != nil {
		t.Fatalf("observe persisted client: %v", err)
	}
	if got.ID != input.ID || got.Name != input.Name || got.Email != input.Email ||
		got.VLESSUUID != input.VLESSUUID || got.HY2Auth != input.HY2Auth ||
		got.XrayUserStatIdentity != input.XrayUserStatIdentity {
		t.Fatalf("persisted client = %#v, want explicit input identities", got)
	}
	if createdAt != updatedAt {
		t.Fatalf("persisted timestamps = (%q, %q), want exact equality", createdAt, updatedAt)
	}
	parsed, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		t.Fatalf("parse persisted timestamp %q: %v", createdAt, err)
	}
	if parsed.Location() != time.UTC || !parsed.Equal(created.CreatedAt) {
		t.Fatalf("persisted timestamp = %s, want returned UTC timestamp %s", parsed, created.CreatedAt)
	}
}

func TestRepositoryCreateRejectsInvalidInputBeforeTransaction(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	runner := &countingRunner{runner: storecore.NewTransactor(db)}
	repo := storeclients.NewRepository(db, runner)
	base := validClient()
	cases := []struct {
		name   string
		mutate func(*client.GlobalClient)
	}{
		{name: "empty_id", mutate: func(input *client.GlobalClient) { input.ID = "" }},
		{name: "blank_name", mutate: func(input *client.GlobalClient) { input.Name = " \t" }},
		{name: "empty_email", mutate: func(input *client.GlobalClient) { input.Email = "" }},
		{name: "trimmed_vless_uuid", mutate: func(input *client.GlobalClient) { input.VLESSUUID = " uuid" }},
		{name: "empty_hy2_auth", mutate: func(input *client.GlobalClient) { input.HY2Auth = "" }},
		{name: "empty_stat_identity", mutate: func(input *client.GlobalClient) { input.XrayUserStatIdentity = "" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := base
			tc.mutate(&input)
			created, err := repo.Create(context.Background(), input)
			if !reflect.DeepEqual(created, client.GlobalClient{}) {
				t.Fatalf("Create() result = %#v, want zero client", created)
			}
			assertClientCodeAndPhase(t, err, derrors.CodeInvalid, "entity")
		})
	}
	if runner.calls != 0 {
		t.Fatalf("invalid input WithTx calls = %d, want 0", runner.calls)
	}
}

func TestRepositoryCreateRejectsMissingContextAndDependenciesBeforeTransaction(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	input := validClient()
	typedNilRunner := (*countingRunner)(nil)
	var typedNil storeclients.TxRunner = typedNilRunner
	cases := []struct {
		name      string
		ctx       context.Context
		repo      *storeclients.Repository
		wantCode  derrors.Code
		wantPhase string
		wantCause error
	}{
		{name: "nil_context", repo: storeclients.NewRepository(db, &countingRunner{runner: storecore.NewTransactor(db)}), wantCode: derrors.CodeInvalid, wantPhase: "context"},
		{name: "canceled_context", ctx: canceledContext(), repo: storeclients.NewRepository(db, &countingRunner{runner: storecore.NewTransactor(db)}), wantCode: storeclients.CodeClientRepoCreateFailed, wantPhase: "context", wantCause: context.Canceled},
		{name: "nil_repository", ctx: context.Background(), repo: nil, wantCode: derrors.CodeUnavailable, wantPhase: "dependencies"},
		{name: "nil_db", ctx: context.Background(), repo: storeclients.NewRepository(nil, &countingRunner{runner: storecore.NewTransactor(db)}), wantCode: derrors.CodeUnavailable, wantPhase: "dependencies"},
		{name: "nil_runner", ctx: context.Background(), repo: storeclients.NewRepository(db, nil), wantCode: derrors.CodeUnavailable, wantPhase: "dependencies"},
		{name: "typed_nil_runner", ctx: context.Background(), repo: storeclients.NewRepository(db, typedNil), wantCode: derrors.CodeUnavailable, wantPhase: "dependencies"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			created, err := tc.repo.Create(tc.ctx, input)
			if !reflect.DeepEqual(created, client.GlobalClient{}) {
				t.Fatalf("Create() result = %#v, want zero client", created)
			}
			assertClientCodeAndPhase(t, err, tc.wantCode, tc.wantPhase)
			if tc.wantCause != nil && !errors.Is(err, tc.wantCause) {
				t.Fatalf("Create() error = %v, want cause %v", err, tc.wantCause)
			}
		})
	}
}

func TestRepositoryCreateDuplicateIdentityDoesNotOverwriteAndLeavesOneRow(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	first := validClient()
	if _, err := storeclients.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), first); err != nil {
		t.Fatalf("first Create() error = %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*client.GlobalClient)
	}{
		{name: "id", mutate: func(input *client.GlobalClient) { input.ID = first.ID; input.Name = "changed-name" }},
		{name: "vless_uuid", mutate: func(input *client.GlobalClient) {
			input.ID = "client-vless-conflict"
			input.VLESSUUID = first.VLESSUUID
		}},
		{name: "hy2_auth", mutate: func(input *client.GlobalClient) { input.ID = "client-hy2-conflict"; input.HY2Auth = first.HY2Auth }},
		{name: "xray_user_stat_identity", mutate: func(input *client.GlobalClient) {
			input.ID = "client-stat-conflict"
			input.XrayUserStatIdentity = first.XrayUserStatIdentity
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := first
			candidate.ID = "client-conflict-" + tc.name
			candidate.Name = "new-name"
			candidate.Email = "new@example.com"
			candidate.VLESSUUID = "new-vless-" + tc.name
			candidate.HY2Auth = "new-hy2-" + tc.name
			candidate.XrayUserStatIdentity = "new-stat-" + tc.name
			tc.mutate(&candidate)
			runner := &countingRunner{runner: storecore.NewTransactor(db)}
			created, err := storeclients.NewRepository(db, runner).Create(context.Background(), candidate)
			if !reflect.DeepEqual(created, client.GlobalClient{}) {
				t.Fatalf("duplicate result = %#v, want zero client", created)
			}
			assertClientCodeAndPhase(t, err, derrors.CodeConflict, "insert")
			if runner.calls != 1 {
				t.Fatalf("duplicate WithTx calls = %d, want 1", runner.calls)
			}
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM clients`).Scan(&count); err != nil {
				t.Fatalf("count clients: %v", err)
			}
			if count != 1 {
				t.Fatalf("client row count = %d, want 1", count)
			}
		})
	}

	var name, email, vlessUUID, hy2Auth, statIdentity string
	if err := db.QueryRow(`SELECT name, email, vless_uuid, hy2_auth, xray_user_stat_identity FROM clients WHERE id = ?`, first.ID).Scan(
		&name, &email, &vlessUUID, &hy2Auth, &statIdentity,
	); err != nil {
		t.Fatalf("observe original client: %v", err)
	}
	if name != first.Name || email != first.Email || vlessUUID != first.VLESSUUID || hy2Auth != first.HY2Auth || statIdentity != first.XrayUserStatIdentity {
		t.Fatalf("original client = (%q, %q, %q, %q, %q), want unchanged", name, email, vlessUUID, hy2Auth, statIdentity)
	}
}

func TestRepositoryCreatePersistenceFailurePreservesCauseAndNoRow(t *testing.T) {
	db := openControllerDBOnly(t)
	defer db.Close()
	input := validClient()

	created, err := storeclients.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input)
	if !reflect.DeepEqual(created, client.GlobalClient{}) {
		t.Fatalf("Create() result = %#v, want zero client", created)
	}
	assertClientCodeAndPhase(t, err, storeclients.CodeClientRepoCreateFailed, "insert")
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) || sqliteErr == nil {
		t.Fatalf("Create() error = %T %v, want concrete sqlite cause", err, err)
	}
	if strings.Contains(err.Error(), input.XrayUserStatIdentity) || strings.Contains(err.Error(), input.HY2Auth) || strings.Contains(err.Error(), input.VLESSUUID) {
		t.Fatalf("Create() error exposes credential/stat identity: %v", err)
	}
	var tableCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'clients'`).Scan(&tableCount); err != nil {
		t.Fatalf("observe clients table: %v", err)
	}
	if tableCount != 0 {
		t.Fatalf("clients table count = %d, want 0", tableCount)
	}
}

type countingRunner struct {
	runner *storecore.Transactor
	calls  int
}

func (r *countingRunner) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	r.calls++
	return r.runner.WithTx(ctx, fn)
}

func validClient() client.GlobalClient {
	return client.GlobalClient{
		ID:                   "client-valid",
		Name:                 "Valid Client",
		Email:                "valid@example.com",
		VLESSUUID:            "vless-valid",
		HY2Auth:              "hy2-valid",
		XrayUserStatIdentity: "xui-stat-valid",
	}
}

func canceledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func openClientDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		_ = db.Close()
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	return db, path
}

func openControllerDBOnly(t *testing.T) *sql.DB {
	t.Helper()
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        filepath.Join(t.TempDir(), "controller.db"),
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	return db
}

func assertClientCodeAndPhase(t *testing.T, err error, wantCode derrors.Code, wantPhase string) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", wantCode)
	}
	if code, ok := derrors.CodeOf(err); !ok || code != wantCode {
		t.Fatalf("error code = %q (ok=%v), want %q; error=%v", code, ok, wantCode, err)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want DomainError", err)
	}
	for _, pair := range domainErr.Context {
		if pair.Key == "event" && pair.Value != storeclients.EventClientRepoCreate {
			t.Fatalf("event = %q, want %q", pair.Value, storeclients.EventClientRepoCreate)
		}
		if pair.Key == "phase" {
			if pair.Value != wantPhase {
				t.Fatalf("phase = %q, want %q", pair.Value, wantPhase)
			}
			return
		}
	}
	t.Fatalf("error context has no phase, want %q", wantPhase)
}
