package clients_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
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

func TestRepositoryUpsertBindingInsertsAndPersistsLosslessStateAfterReopen(t *testing.T) {
	db, path := openClientDB(t)
	seedBindingReferences(t, db, "node-binding-insert", "client-binding-insert")

	input := client.NodeClientBinding{
		NodeID:     "node-binding-insert",
		ClientID:   "client-binding-insert",
		InboundIDs: []string{"inbound/one", "inbound,二", "inbound\nthree"},
		Enabled:    true,
		CreatedAt:  time.Unix(7, 8),
		UpdatedAt:  time.Unix(9, 10),
	}
	inputBefore := cloneBinding(input)
	runner := &bindingCountingRunner{runner: storecore.NewTransactor(db)}
	got, err := storeclients.NewRepository(db, runner).UpsertBinding(context.Background(), input)
	if err != nil {
		t.Fatalf("UpsertBinding() error = %v", err)
	}
	if runner.calls != 1 {
		t.Fatalf("WithTx calls = %d, want 1", runner.calls)
	}
	if !reflect.DeepEqual(input, inputBefore) {
		t.Fatalf("UpsertBinding() mutated input: got %#v want %#v", input, inputBefore)
	}
	if got.NodeID != input.NodeID || got.ClientID != input.ClientID || !reflect.DeepEqual(got.InboundIDs, input.InboundIDs) || !got.Enabled {
		t.Fatalf("returned binding = %#v, want input binding fields", got)
	}
	if got.CreatedAt.IsZero() || !got.CreatedAt.Equal(got.UpdatedAt) || got.CreatedAt.Location() != time.UTC {
		t.Fatalf("insert timestamps = (%s, %s), want one UTC instant", got.CreatedAt, got.UpdatedAt)
	}
	if !got.CreatedAt.After(input.UpdatedAt) {
		t.Fatalf("created timestamp = %s, want repository-owned timestamp after %s", got.CreatedAt, input.UpdatedAt)
	}

	persisted := readBinding(t, db, input.NodeID, input.ClientID)
	if !reflect.DeepEqual(persisted, got) {
		t.Fatalf("persisted binding = %#v, want returned %#v", persisted, got)
	}

	if _, err := db.Exec(`DELETE FROM nodes WHERE id = ?`, input.NodeID); err == nil {
		t.Fatal("delete referenced node succeeded, want RESTRICT foreign key failure")
	}
	if _, err := db.Exec(`DELETE FROM clients WHERE id = ?`, input.ClientID); err == nil {
		t.Fatal("delete referenced client succeeded, want RESTRICT foreign key failure")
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
	if _, err := app.RunControllerMigrations(context.Background(), reopened); err != nil {
		t.Fatalf("rerun migrations after reopen: %v", err)
	}
	if afterReopen := readBinding(t, reopened, input.NodeID, input.ClientID); !reflect.DeepEqual(afterReopen, got) {
		t.Fatalf("binding after reopen = %#v, want %#v", afterReopen, got)
	}
}

func TestRepositoryUpsertBindingUpdatesSameKeyWithoutDuplicateAndPreservesCreatedAt(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	seedBindingReferences(t, db, "node-binding-update", "client-binding-update")
	repo := storeclients.NewRepository(db, storecore.NewTransactor(db))

	firstInput := client.NodeClientBinding{
		NodeID:     "node-binding-update",
		ClientID:   "client-binding-update",
		InboundIDs: []string{"inbound-original"},
		Enabled:    true,
	}
	first, err := repo.UpsertBinding(context.Background(), firstInput)
	if err != nil {
		t.Fatalf("first UpsertBinding() error = %v", err)
	}

	time.Sleep(2 * time.Millisecond)
	secondInput := client.NodeClientBinding{
		NodeID:     firstInput.NodeID,
		ClientID:   firstInput.ClientID,
		InboundIDs: []string{},
		Enabled:    false,
		CreatedAt:  time.Unix(100, 1),
		UpdatedAt:  time.Unix(200, 2),
	}
	secondBefore := cloneBinding(secondInput)
	second, err := repo.UpsertBinding(context.Background(), secondInput)
	if err != nil {
		t.Fatalf("second UpsertBinding() error = %v", err)
	}
	if !reflect.DeepEqual(secondInput, secondBefore) {
		t.Fatalf("second UpsertBinding() mutated input: got %#v want %#v", secondInput, secondBefore)
	}
	if !second.CreatedAt.Equal(first.CreatedAt) {
		t.Fatalf("updated CreatedAt = %s, want original %s", second.CreatedAt, first.CreatedAt)
	}
	if !second.UpdatedAt.After(first.UpdatedAt) || second.UpdatedAt.Location() != time.UTC {
		t.Fatalf("updated UpdatedAt = %s, want newer UTC time than %s", second.UpdatedAt, first.UpdatedAt)
	}
	if second.Enabled || second.InboundIDs == nil || len(second.InboundIDs) != 0 {
		t.Fatalf("updated binding = %#v, want enabled=false and non-nil empty inbound slice", second)
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_client_bindings WHERE node_id = ? AND client_id = ?`, firstInput.NodeID, firstInput.ClientID).Scan(&count); err != nil {
		t.Fatalf("count binding rows: %v", err)
	}
	if count != 1 {
		t.Fatalf("same-key binding row count = %d, want 1", count)
	}
	if persisted := readBinding(t, db, secondInput.NodeID, secondInput.ClientID); !reflect.DeepEqual(persisted, second) {
		t.Fatalf("persisted updated binding = %#v, want %#v", persisted, second)
	}
}

func TestRepositoryUpsertBindingPreservesNilInboundSlice(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	seedBindingReferences(t, db, "node-binding-nil", "client-binding-nil")

	input := client.NodeClientBinding{
		NodeID:   "node-binding-nil",
		ClientID: "client-binding-nil",
	}
	got, err := storeclients.NewRepository(db, storecore.NewTransactor(db)).UpsertBinding(context.Background(), input)
	if err != nil {
		t.Fatalf("UpsertBinding() error = %v", err)
	}
	if got.InboundIDs != nil {
		t.Fatalf("returned nil inbound slice = %#v, want nil", got.InboundIDs)
	}
	var raw string
	if err := db.QueryRow(`SELECT inbound_ids FROM node_client_bindings WHERE node_id = ? AND client_id = ?`, input.NodeID, input.ClientID).Scan(&raw); err != nil {
		t.Fatalf("read inbound_ids: %v", err)
	}
	if raw != "null" {
		t.Fatalf("persisted nil inbound slice = %q, want JSON null", raw)
	}
}

func TestRepositoryUpsertBindingRejectsInvalidInputBeforeTransaction(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	runner := &bindingCountingRunner{runner: storecore.NewTransactor(db)}
	base := validBinding()
	for _, tc := range []struct {
		name   string
		mutate func(*client.NodeClientBinding)
	}{
		{name: "empty_node_id", mutate: func(input *client.NodeClientBinding) { input.NodeID = "" }},
		{name: "blank_client_id", mutate: func(input *client.NodeClientBinding) { input.ClientID = " \t" }},
		{name: "blank_inbound_id", mutate: func(input *client.NodeClientBinding) { input.InboundIDs = []string{"inbound-valid", " "} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := cloneBinding(base)
			tc.mutate(&input)
			got, err := storeclients.NewRepository(db, runner).UpsertBinding(context.Background(), input)
			if !reflect.DeepEqual(got, client.NodeClientBinding{}) {
				t.Fatalf("result = %#v, want zero binding", got)
			}
			assertBindingError(t, err, derrors.CodeInvalid, "entity", input, nil)
		})
	}
	if runner.calls != 0 {
		t.Fatalf("invalid input WithTx calls = %d, want 0", runner.calls)
	}
}

func TestRepositoryUpsertBindingRejectsNilContextAndUnavailableDependencies(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	input := validBinding()
	typedNilRunner := (*bindingCountingRunner)(nil)
	var typedNil storeclients.TxRunner = typedNilRunner
	cases := []struct {
		name      string
		ctx       context.Context
		repo      *storeclients.Repository
		wantCode  derrors.Code
		wantPhase string
	}{
		{name: "nil_context", repo: storeclients.NewRepository(db, &bindingCountingRunner{runner: storecore.NewTransactor(db)}), wantCode: derrors.CodeInvalid, wantPhase: "context"},
		{name: "nil_repository", ctx: context.Background(), repo: nil, wantCode: derrors.CodeUnavailable, wantPhase: "dependencies"},
		{name: "nil_db", ctx: context.Background(), repo: storeclients.NewRepository(nil, &bindingCountingRunner{runner: storecore.NewTransactor(db)}), wantCode: derrors.CodeUnavailable, wantPhase: "dependencies"},
		{name: "nil_runner", ctx: context.Background(), repo: storeclients.NewRepository(db, nil), wantCode: derrors.CodeUnavailable, wantPhase: "dependencies"},
		{name: "typed_nil_runner", ctx: context.Background(), repo: storeclients.NewRepository(db, typedNil), wantCode: derrors.CodeUnavailable, wantPhase: "dependencies"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.repo.UpsertBinding(tc.ctx, input)
			if !reflect.DeepEqual(got, client.NodeClientBinding{}) {
				t.Fatalf("result = %#v, want zero binding", got)
			}
			assertBindingError(t, err, tc.wantCode, tc.wantPhase, input, nil)
		})
	}
}

func TestRepositoryUpsertBindingMissingReferenceReturnsNotFoundWithoutRow(t *testing.T) {
	for _, tc := range []struct {
		name       string
		seed       func(*testing.T, *sql.DB)
		input      client.NodeClientBinding
		wantCause  error
		wantEntity string
	}{
		{
			name: "node",
			seed: func(t *testing.T, db *sql.DB) { seedBindingClient(t, db, "client-binding-missing-node") },
			input: client.NodeClientBinding{
				NodeID:   "node-binding-missing",
				ClientID: "client-binding-missing-node",
			},
			wantCause:  sql.ErrNoRows,
			wantEntity: "node",
		},
		{
			name: "client",
			seed: func(t *testing.T, db *sql.DB) { seedBindingNode(t, db, "node-binding-missing-client") },
			input: client.NodeClientBinding{
				NodeID:   "node-binding-missing-client",
				ClientID: "client-binding-missing",
			},
			wantCause:  sql.ErrNoRows,
			wantEntity: "client",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := openClientDB(t)
			defer db.Close()
			tc.seed(t, db)
			runner := &bindingCountingRunner{runner: storecore.NewTransactor(db)}
			got, err := storeclients.NewRepository(db, runner).UpsertBinding(context.Background(), tc.input)
			if !reflect.DeepEqual(got, client.NodeClientBinding{}) {
				t.Fatalf("missing %s result = %#v, want zero binding", tc.wantEntity, got)
			}
			assertBindingError(t, err, derrors.CodeNotFound, "lookup", tc.input, tc.wantCause)
			if runner.calls != 1 {
				t.Fatalf("missing %s WithTx calls = %d, want 1", tc.wantEntity, runner.calls)
			}
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM node_client_bindings`).Scan(&count); err != nil {
				t.Fatalf("count binding rows after missing %s: %v", tc.wantEntity, err)
			}
			if count != 0 {
				t.Fatalf("binding rows after missing %s = %d, want 0", tc.wantEntity, count)
			}
		})
	}
}

func TestRepositoryUpsertBindingPersistenceFailuresPreserveCauseAndNoPartialState(t *testing.T) {
	t.Run("database schema failure", func(t *testing.T) {
		db := openControllerDBOnly(t)
		defer db.Close()
		input := validBinding()
		got, err := storeclients.NewRepository(db, storecore.NewTransactor(db)).UpsertBinding(context.Background(), input)
		if !reflect.DeepEqual(got, client.NodeClientBinding{}) {
			t.Fatalf("result = %#v, want zero binding", got)
		}
		assertBindingError(t, err, storeclients.CodeClientRepoUpsertBindingFailed, "node_lookup", input, nil)
		var sqliteErr *sqlite.Error
		if !errors.As(err, &sqliteErr) || sqliteErr == nil {
			t.Fatalf("error = %T %v, want concrete sqlite cause", err, err)
		}
		var tableCount int
		if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'node_client_bindings'`).Scan(&tableCount); err != nil {
			t.Fatalf("observe binding table: %v", err)
		}
		if tableCount != 0 {
			t.Fatalf("binding table count = %d, want 0", tableCount)
		}
	})

	t.Run("runner rollback after callback", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		seedBindingReferences(t, db, validBinding().NodeID, validBinding().ClientID)
		cause := errors.New("forced binding commit failure")
		runner := &bindingRollbackRunner{db: db, cause: cause}
		input := validBinding()
		got, err := storeclients.NewRepository(db, runner).UpsertBinding(context.Background(), input)
		if !reflect.DeepEqual(got, client.NodeClientBinding{}) {
			t.Fatalf("result = %#v, want zero binding", got)
		}
		assertBindingError(t, err, storeclients.CodeClientRepoUpsertBindingFailed, "commit", input, cause)
		if runner.calls != 1 {
			t.Fatalf("WithTx calls = %d, want 1", runner.calls)
		}
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM node_client_bindings`).Scan(&count); err != nil {
			t.Fatalf("count binding rows after rollback: %v", err)
		}
		if count != 0 {
			t.Fatalf("binding rows after rollback = %d, want 0", count)
		}
	})
}

type bindingCountingRunner struct {
	runner *storecore.Transactor
	calls  int
}

func (r *bindingCountingRunner) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	r.calls++
	return r.runner.WithTx(ctx, fn)
}

type bindingRollbackRunner struct {
	db    *sql.DB
	cause error
	calls int
}

func (r *bindingRollbackRunner) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	r.calls++
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Rollback(); err != nil {
		return err
	}
	return r.cause
}

func validBinding() client.NodeClientBinding {
	return client.NodeClientBinding{
		NodeID:     "node-binding-valid",
		ClientID:   "client-binding-valid",
		InboundIDs: []string{"inbound-valid"},
		Enabled:    true,
	}
}

func cloneBinding(input client.NodeClientBinding) client.NodeClientBinding {
	if input.InboundIDs != nil {
		input.InboundIDs = append(make([]string, 0, len(input.InboundIDs)), input.InboundIDs...)
	}
	return input
}

func seedBindingReferences(t *testing.T, db *sql.DB, nodeID, clientID string) {
	t.Helper()
	seedBindingClient(t, db, clientID)
	seedBindingNode(t, db, nodeID)
}

func seedBindingClient(t *testing.T, db *sql.DB, clientID string) {
	t.Helper()
	if _, err := db.Exec(`
INSERT INTO clients (id, name, email, vless_uuid, hy2_auth, xray_user_stat_identity, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		clientID,
		"binding-test-client",
		clientID+"@example.com",
		clientID+"-vless",
		clientID+"-hy2",
		clientID+"-stat",
		"2026-08-29T00:00:00Z",
		"2026-08-29T00:00:00Z",
	); err != nil {
		t.Fatalf("seed client %q: %v", clientID, err)
	}
}

func seedBindingNode(t *testing.T, db *sql.DB, nodeID string) {
	t.Helper()
	credentialID := nodeID + "-credential"
	if _, err := db.Exec(`
INSERT INTO ssh_credentials (id, name, kind, username, encrypted_secret, created_at, updated_at)
VALUES (?, ?, 'password', ?, ?, ?, ?)`,
		credentialID,
		"binding-test-credential",
		"binding-user",
		[]byte("binding-secret"),
		"2026-08-29T00:00:00Z",
		"2026-08-29T00:00:00Z",
	); err != nil {
		t.Fatalf("seed credential %q: %v", credentialID, err)
	}
	if _, err := db.Exec(`
INSERT INTO nodes (id, alias, host, ssh_port, credential_id, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		nodeID,
		"binding-test-node",
		nodeID+".example.com",
		22,
		credentialID,
		"2026-08-29T00:00:00Z",
		"2026-08-29T00:00:00Z",
	); err != nil {
		t.Fatalf("seed node %q: %v", nodeID, err)
	}
}

func readBinding(t *testing.T, db *sql.DB, nodeID, clientID string) client.NodeClientBinding {
	t.Helper()
	var (
		inboundRaw string
		enabled    int64
		createdRaw string
		updatedRaw string
	)
	if err := db.QueryRow(`
SELECT node_id, client_id, inbound_ids, enabled, created_at, updated_at
FROM node_client_bindings WHERE node_id = ? AND client_id = ?`, nodeID, clientID).Scan(
		&nodeID, &clientID, &inboundRaw, &enabled, &createdRaw, &updatedRaw,
	); err != nil {
		t.Fatalf("read binding %q/%q: %v", nodeID, clientID, err)
	}
	var inboundIDs []string
	if err := json.Unmarshal([]byte(inboundRaw), &inboundIDs); err != nil {
		t.Fatalf("decode binding inbound_ids: %v", err)
	}
	createdAt, err := time.Parse(time.RFC3339Nano, createdRaw)
	if err != nil {
		t.Fatalf("parse binding created_at: %v", err)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, updatedRaw)
	if err != nil {
		t.Fatalf("parse binding updated_at: %v", err)
	}
	return client.NodeClientBinding{
		NodeID:     nodeID,
		ClientID:   clientID,
		InboundIDs: inboundIDs,
		Enabled:    enabled == 1,
		CreatedAt:  createdAt.UTC(),
		UpdatedAt:  updatedAt.UTC(),
	}
}

func assertBindingError(t *testing.T, err error, wantCode derrors.Code, wantPhase string, input client.NodeClientBinding, cause error) *derrors.DomainError {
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
	if domainErr.Op != "storeclients.Repository.UpsertBinding" {
		t.Fatalf("domain op = %q, want storeclients.Repository.UpsertBinding", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storeclients.EventClientRepoUpsertBinding},
		{Key: "phase", Value: wantPhase},
		{Key: "node_id", Value: input.NodeID},
		{Key: "client_id", Value: input.ClientID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if cause != nil && !errors.Is(err, cause) {
		t.Fatalf("error = %v, want cause %v", err, cause)
	}
	if strings.Contains(err.Error(), "binding-secret") {
		t.Fatalf("error exposes unrelated credential material: %v", err)
	}
	return domainErr
}

var _ storeclients.TxRunner = (*bindingCountingRunner)(nil)
var _ storeclients.TxRunner = (*bindingRollbackRunner)(nil)
