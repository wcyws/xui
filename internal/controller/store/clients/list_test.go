package clients_test

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	client "github.com/wcyws/xui/internal/controller/clients"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

func TestRepositoryListBindingsByNodeReturnsCompleteBindingsInClientIDOrderAfterReopen(t *testing.T) {
	db, path := openClientDB(t)
	nodeID := "node-binding-list"
	seedBindingNode(t, db, nodeID)
	seedBindingClient(t, db, "client-binding-list-zulu")
	seedBindingClient(t, db, "client-binding-list-alpha")

	writer := storeclients.NewRepository(db, storecore.NewTransactor(db))
	inputs := []client.NodeClientBinding{
		{
			NodeID:     nodeID,
			ClientID:   "client-binding-list-zulu",
			InboundIDs: []string{"inbound/zulu", "inbound,二", "inbound\nthree"},
			Enabled:    true,
		},
		{
			NodeID:     nodeID,
			ClientID:   "client-binding-list-alpha",
			InboundIDs: []string{},
			Enabled:    false,
		},
	}
	wantByClientID := make(map[string]client.NodeClientBinding, len(inputs))
	for _, input := range inputs {
		got, err := writer.UpsertBinding(context.Background(), input)
		if err != nil {
			t.Fatalf("UpsertBinding(%q) error = %v", input.ClientID, err)
		}
		wantByClientID[input.ClientID] = got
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

	got, err := storeclients.NewRepository(reopened, &panicListBindingsByNodeTxRunner{}).ListBindingsByNode(context.Background(), nodeID)
	if err != nil {
		t.Fatalf("ListBindingsByNode() error = %v", err)
	}
	want := []client.NodeClientBinding{
		wantByClientID["client-binding-list-alpha"],
		wantByClientID["client-binding-list-zulu"],
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ListBindingsByNode() = %#v, want %#v", got, want)
	}
	if got == nil {
		t.Fatal("ListBindingsByNode() returned nil slice for existing node with bindings")
	}
}

func TestRepositoryListBindingsByNodeDistinguishesMissingNodeFromEmptyBindings(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	seedBindingNode(t, db, "node-binding-list-empty")
	repo := storeclients.NewRepository(db, nil)

	got, err := repo.ListBindingsByNode(context.Background(), "node-binding-list-empty")
	if err != nil {
		t.Fatalf("empty-node ListBindingsByNode() error = %v", err)
	}
	if got == nil {
		t.Fatal("empty-node ListBindingsByNode() returned nil slice")
	}
	if len(got) != 0 {
		t.Fatalf("empty-node ListBindingsByNode() length = %d, want 0", len(got))
	}

	missingID := "node-binding-list-missing"
	missing, err := repo.ListBindingsByNode(context.Background(), missingID)
	if missing != nil {
		t.Fatalf("missing-node ListBindingsByNode() = %#v, want nil", missing)
	}
	assertListBindingsByNodeError(t, err, derrors.CodeNotFound, "lookup", missingID, sql.ErrNoRows)
}

func TestRepositoryListBindingsByNodePreservesRepositoryError(t *testing.T) {
	db := openControllerDBOnly(t)
	defer db.Close()

	got, err := storeclients.NewRepository(db, nil).ListBindingsByNode(context.Background(), "node-binding-list-error")
	if got != nil {
		t.Fatalf("repository-error ListBindingsByNode() = %#v, want nil", got)
	}
	assertListBindingsByNodeError(t, err, storeclients.CodeClientRepoListBindingsByNodeFailed, "node_lookup", "node-binding-list-error", nil)
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Err == nil {
		t.Fatalf("repository error = %v, want wrapped database cause", err)
	}
}

type panicListBindingsByNodeTxRunner struct{}

func (*panicListBindingsByNodeTxRunner) WithTx(context.Context, func(*sql.Tx) error) error {
	panic("ListBindingsByNode must not call TxRunner")
}

func assertListBindingsByNodeError(t *testing.T, err error, wantCode derrors.Code, wantPhase, nodeID string, cause error) {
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
	if domainErr.Op != "storeclients.Repository.ListBindingsByNode" {
		t.Fatalf("domain op = %q, want storeclients.Repository.ListBindingsByNode", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storeclients.EventClientRepoListBindingsByNode},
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

var _ storeclients.TxRunner = (*panicListBindingsByNodeTxRunner)(nil)
