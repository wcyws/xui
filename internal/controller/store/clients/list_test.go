package clients_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"modernc.org/sqlite"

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

func TestRepositoryListBindingsByClientReturnsCompleteBindingsInNodeIDOrderAfterReopen(t *testing.T) {
	db, path := openClientDB(t)
	clientID := "client-node-list"
	otherClientID := "client-node-list-other"
	seedBindingClient(t, db, clientID)
	seedBindingClient(t, db, otherClientID)
	seedBindingNode(t, db, "node-list-zulu")
	seedBindingNode(t, db, "node-list-alpha")

	writer := storeclients.NewRepository(db, storecore.NewTransactor(db))
	inputs := []client.NodeClientBinding{
		{NodeID: "node-list-zulu", ClientID: clientID, InboundIDs: []string{"inbound/zulu", "inbound,二"}, Enabled: true},
		{NodeID: "node-list-alpha", ClientID: clientID, InboundIDs: []string{}, Enabled: false},
		{NodeID: "node-list-alpha", ClientID: otherClientID, InboundIDs: []string{"other"}, Enabled: true},
	}
	wantByKey := make(map[string]client.NodeClientBinding, len(inputs))
	for _, input := range inputs {
		got, err := writer.UpsertBinding(context.Background(), input)
		if err != nil {
			t.Fatalf("UpsertBinding(%q/%q) error = %v", input.NodeID, input.ClientID, err)
		}
		wantByKey[input.NodeID+"/"+input.ClientID] = got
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
	reopened.SetMaxOpenConns(1)
	var changesBefore, changesAfter int64
	if err := reopened.QueryRow(`SELECT total_changes()`).Scan(&changesBefore); err != nil {
		t.Fatalf("read initial SQLite changes: %v", err)
	}

	got, err := storeclients.NewRepository(reopened, nil).ListBindingsByClient(context.Background(), clientID)
	if err != nil {
		t.Fatalf("ListBindingsByClient() error = %v", err)
	}
	want := []client.NodeClientBinding{
		wantByKey["node-list-alpha/"+clientID],
		wantByKey["node-list-zulu/"+clientID],
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ListBindingsByClient() = %#v, want %#v", got, want)
	}
	if err := reopened.QueryRow(`SELECT total_changes()`).Scan(&changesAfter); err != nil {
		t.Fatalf("read final SQLite changes: %v", err)
	}
	if changesAfter != changesBefore {
		t.Fatalf("ListBindingsByClient() changed SQLite rows: before=%d after=%d", changesBefore, changesAfter)
	}
	for _, input := range inputs {
		key := input.NodeID + "/" + input.ClientID
		if persisted := readBinding(t, reopened, input.NodeID, input.ClientID); !reflect.DeepEqual(persisted, wantByKey[key]) {
			t.Fatalf("binding %q after read = %#v, want %#v", key, persisted, wantByKey[key])
		}
	}
}

func TestRepositoryListBindingsByClientDistinguishesMissingClientFromEmptyBindings(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	seedBindingClient(t, db, "client-node-list-empty")
	repo := storeclients.NewRepository(db, nil)

	got, err := repo.ListBindingsByClient(context.Background(), "client-node-list-empty")
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("empty-client ListBindingsByClient() = %#v, %v; want non-nil empty slice, nil", got, err)
	}

	missingID := "client-node-list-missing"
	missing, err := repo.ListBindingsByClient(context.Background(), missingID)
	if missing != nil {
		t.Fatalf("missing-client ListBindingsByClient() = %#v, want nil", missing)
	}
	assertListBindingsByClientError(t, err, derrors.CodeNotFound, "lookup", missingID, sql.ErrNoRows)
}

func TestRepositoryListBindingsByClientPreservesDatabaseError(t *testing.T) {
	db := openControllerDBOnly(t)
	defer db.Close()
	clientID := "client-node-list-unmigrated"

	got, err := storeclients.NewRepository(db, nil).ListBindingsByClient(context.Background(), clientID)
	if got != nil {
		t.Fatalf("unmigrated ListBindingsByClient() = %#v, want nil", got)
	}
	assertListBindingsByClientError(t, err, storeclients.CodeClientRepoListBindingsByClientFailed, "client_lookup", clientID, nil)
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		t.Fatalf("unmigrated error = %v, want original SQLite cause", err)
	}
}

func TestRepositoryListBindingsByClientReturnsNoPartialResultOnDecodeError(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	clientID := "client-node-list-corrupt"
	seedBindingClient(t, db, clientID)
	seedBindingNode(t, db, "node-corrupt-alpha")
	seedBindingNode(t, db, "node-corrupt-zulu")
	writer := storeclients.NewRepository(db, storecore.NewTransactor(db))
	for _, nodeID := range []string{"node-corrupt-alpha", "node-corrupt-zulu"} {
		if _, err := writer.UpsertBinding(context.Background(), client.NodeClientBinding{
			NodeID: nodeID, ClientID: clientID, InboundIDs: []string{"inbound"}, Enabled: true,
		}); err != nil {
			t.Fatalf("UpsertBinding(%q) error = %v", nodeID, err)
		}
	}
	if _, err := db.Exec(`UPDATE node_client_bindings SET inbound_ids = ? WHERE node_id = ? AND client_id = ?`,
		"{", "node-corrupt-zulu", clientID); err != nil {
		t.Fatalf("corrupt stored binding: %v", err)
	}

	got, err := storeclients.NewRepository(db, nil).ListBindingsByClient(context.Background(), clientID)
	if got != nil {
		t.Fatalf("decode-error ListBindingsByClient() = %#v, want nil", got)
	}
	assertListBindingsByClientError(t, err, storeclients.CodeClientRepoListBindingsByClientFailed, "decode", clientID, nil)
	var syntaxErr *json.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("decode error = %v, want original JSON cause", err)
	}
}

func assertListBindingsByClientError(t *testing.T, err error, wantCode derrors.Code, wantPhase, clientID string, cause error) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", wantCode)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want *DomainError", err)
	}
	if domainErr.Code != wantCode || domainErr.Op != "storeclients.Repository.ListBindingsByClient" {
		t.Fatalf("domain error = %#v, want code %q and F19 op", domainErr, wantCode)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storeclients.EventClientRepoListBindingsByClient},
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
