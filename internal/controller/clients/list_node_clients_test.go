package clients_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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

func TestNodeClientListReaderBuildsOrderedIdentityViews(t *testing.T) {
	ctx := context.WithValue(context.Background(), nodeClientListContextKey("request"), "value")
	bindings := []client.NodeClientBinding{
		{
			NodeID:     "node-view",
			ClientID:   "client-alpha",
			InboundIDs: []string{"inbound-alpha"},
			Enabled:    true,
		},
		{
			NodeID:     "node-view",
			ClientID:   "client-zulu",
			InboundIDs: []string{"inbound-zulu", "inbound-zulu-2"},
			Enabled:    false,
		},
	}
	repository := &recordingNodeClientRepository{
		bindings: bindings,
		globals: map[string]client.GlobalClient{
			"client-alpha": {
				ID:                   "client-alpha",
				Name:                 "display-alpha-only",
				Email:                "email-alpha-only@example.com",
				VLESSUUID:            "vless-alpha-only",
				HY2Auth:              "hy2-alpha-only",
				XrayUserStatIdentity: "stat-alpha",
			},
			"client-zulu": {
				ID:                   "client-zulu",
				Name:                 "display-zulu-only",
				Email:                "email-zulu-only@example.com",
				VLESSUUID:            "vless-zulu-only",
				HY2Auth:              "hy2-zulu-only",
				XrayUserStatIdentity: "stat-zulu",
			},
		},
	}

	got, err := client.NewNodeClientListReader(repository).ListNodeClients(ctx, "node-view")
	if err != nil {
		t.Fatalf("ListNodeClients() error = %v", err)
	}
	want := []client.NodeClientView{
		{ClientID: "client-alpha", Binding: bindings[0], XrayUserStatIdentity: "stat-alpha"},
		{ClientID: "client-zulu", Binding: bindings[1], XrayUserStatIdentity: "stat-zulu"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ListNodeClients() = %#v, want %#v", got, want)
	}
	if got == nil {
		t.Fatal("ListNodeClients() returned nil view slice")
	}
	if !reflect.DeepEqual(repository.events, []string{
		"list:node-view",
		"get:client-alpha",
		"get:client-zulu",
	}) {
		t.Fatalf("repository call order = %v, want list then ordered gets", repository.events)
	}
	if repository.listCalls != 1 || len(repository.getCalls) != 2 {
		t.Fatalf("repository call counts = list %d/get %d, want 1/2", repository.listCalls, len(repository.getCalls))
	}
	if repository.listCtx != ctx || len(repository.getContexts) != 2 || repository.getContexts[0] != ctx || repository.getContexts[1] != ctx {
		t.Fatal("ListNodeClients() did not pass the caller context unchanged")
	}

	viewText := fmt.Sprintf("%#v", got)
	for _, forbidden := range []string{
		"display-alpha-only",
		"email-alpha-only@example.com",
		"vless-alpha-only",
		"hy2-alpha-only",
		"display-zulu-only",
		"email-zulu-only@example.com",
		"vless-zulu-only",
		"hy2-zulu-only",
	} {
		if strings.Contains(viewText, forbidden) {
			t.Fatalf("view exposed %q: %s", forbidden, viewText)
		}
	}
}

func TestNodeClientListReaderListFailureSkipsGetsAndPreservesProviderError(t *testing.T) {
	for _, tc := range []struct {
		name      string
		code      derrors.Code
		message   string
		cause     error
		wantPhase string
	}{
		{
			name:      "missing node",
			code:      derrors.CodeNotFound,
			message:   "node was not found",
			cause:     errors.New("list missing node cause"),
			wantPhase: "list_bindings",
		},
		{
			name:      "provider list failure",
			code:      "clients.provider_list_failed",
			message:   "provider list failed",
			cause:     errors.New("list provider cause"),
			wantPhase: "list_bindings",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			providerErr := derrors.New(tc.code, tc.message).
				WithOp("provider.ListBindingsByNode").
				WithWrap(tc.cause)
			repository := &recordingNodeClientRepository{listErr: providerErr}

			got, err := client.NewNodeClientListReader(repository).ListNodeClients(context.Background(), "node-missing")
			if got != nil {
				t.Fatalf("ListNodeClients() view = %#v, want nil", got)
			}
			if repository.listCalls != 1 || len(repository.getCalls) != 0 {
				t.Fatalf("repository calls = list %d/get %d, want 1/0", repository.listCalls, len(repository.getCalls))
			}
			assertNodeClientProviderError(t, err, tc.code, tc.cause, tc.wantPhase, "node-missing", "")
		})
	}
}

func TestNodeClientListReaderExistingEmptyNodeReturnsNonNilEmptySlice(t *testing.T) {
	repository := &recordingNodeClientRepository{}

	got, err := client.NewNodeClientListReader(repository).ListNodeClients(context.Background(), "node-empty")
	if err != nil {
		t.Fatalf("ListNodeClients() error = %v", err)
	}
	if got == nil {
		t.Fatal("ListNodeClients() returned nil empty slice")
	}
	if len(got) != 0 {
		t.Fatalf("ListNodeClients() length = %d, want 0", len(got))
	}
	if repository.listCalls != 1 || len(repository.getCalls) != 0 {
		t.Fatalf("repository calls = list %d/get %d, want 1/0", repository.listCalls, len(repository.getCalls))
	}
}

func TestNodeClientListReaderSecondGetFailureStopsWithoutPartialView(t *testing.T) {
	bindings := []client.NodeClientBinding{
		{NodeID: "node-get-error", ClientID: "client-alpha", InboundIDs: []string{"inbound-alpha"}},
		{NodeID: "node-get-error", ClientID: "client-bravo", InboundIDs: []string{"inbound-bravo"}},
		{NodeID: "node-get-error", ClientID: "client-charlie", InboundIDs: []string{"inbound-charlie"}},
	}
	cause := errors.New("second get provider cause")
	providerErr := derrors.New("clients.provider_get_failed", "provider get failed").
		WithOp("provider.Get").
		WithWrap(cause)
	repository := &recordingNodeClientRepository{
		bindings: bindings,
		globals: map[string]client.GlobalClient{
			"client-alpha":   {XrayUserStatIdentity: "stat-alpha"},
			"client-charlie": {XrayUserStatIdentity: "stat-charlie"},
		},
		getErrors: map[string]error{"client-bravo": providerErr},
	}

	got, err := client.NewNodeClientListReader(repository).ListNodeClients(context.Background(), "node-get-error")
	if got != nil {
		t.Fatalf("ListNodeClients() partial view = %#v, want nil", got)
	}
	if !reflect.DeepEqual(repository.events, []string{
		"list:node-get-error",
		"get:client-alpha",
		"get:client-bravo",
	}) {
		t.Fatalf("repository call order = %v, want immediate stop at second Get", repository.events)
	}
	assertNodeClientProviderError(t, err, providerErr.Code, cause, "get_client", "node-get-error", "client-bravo")
}

func TestNodeClientListReaderRealRepositoryAfterCloseReopen(t *testing.T) {
	ctx := context.Background()
	db, path := openNodeClientListDB(t, ctx)
	nodeID := "node-client-list-integration"
	seedNodeClientListNode(t, db, nodeID)

	writer := storeclients.NewRepository(db, storecore.NewTransactor(db))
	clients := []client.GlobalClient{
		{
			ID:                   "client-zulu",
			Name:                 "integration-display-zulu",
			Email:                "integration-email-zulu@example.com",
			VLESSUUID:            "integration-vless-zulu",
			HY2Auth:              "integration-hy2-zulu",
			XrayUserStatIdentity: "integration-stat-zulu",
		},
		{
			ID:                   "client-alpha",
			Name:                 "integration-display-alpha",
			Email:                "integration-email-alpha@example.com",
			VLESSUUID:            "integration-vless-alpha",
			HY2Auth:              "integration-hy2-alpha",
			XrayUserStatIdentity: "integration-stat-alpha",
		},
	}
	for _, input := range clients {
		if _, err := writer.Create(ctx, input); err != nil {
			t.Fatalf("ClientRepo.Create(%q) error = %v", input.ID, err)
		}
	}

	bindings := make(map[string]client.NodeClientBinding, len(clients))
	for _, input := range clients {
		binding, err := writer.UpsertBinding(ctx, client.NodeClientBinding{
			NodeID:     nodeID,
			ClientID:   input.ID,
			InboundIDs: []string{"inbound-" + input.ID},
			Enabled:    input.ID == "client-alpha",
		})
		if err != nil {
			t.Fatalf("ClientRepo.UpsertBinding(%q) error = %v", input.ID, err)
		}
		bindings[input.ID] = binding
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

	reader := client.NewNodeClientListReader(storeclients.NewRepository(reopened, nil))
	got, err := reader.ListNodeClients(ctx, nodeID)
	if err != nil {
		t.Fatalf("ListNodeClients() error = %v", err)
	}
	want := []client.NodeClientView{
		{ClientID: "client-alpha", Binding: bindings["client-alpha"], XrayUserStatIdentity: "integration-stat-alpha"},
		{ClientID: "client-zulu", Binding: bindings["client-zulu"], XrayUserStatIdentity: "integration-stat-zulu"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ListNodeClients() = %#v, want %#v", got, want)
	}
	if got == nil || len(got) != 2 {
		t.Fatalf("ListNodeClients() result = %#v, want two ordered views", got)
	}
	if got[0].ClientID != "client-alpha" || got[1].ClientID != "client-zulu" {
		t.Fatalf("ListNodeClients() IDs = %q/%q, want client-alpha/client-zulu", got[0].ClientID, got[1].ClientID)
	}

	viewText := fmt.Sprintf("%#v", got)
	for _, forbidden := range []string{
		"integration-display-alpha",
		"integration-email-alpha@example.com",
		"integration-vless-alpha",
		"integration-hy2-alpha",
		"integration-display-zulu",
		"integration-email-zulu@example.com",
		"integration-vless-zulu",
		"integration-hy2-zulu",
	} {
		if strings.Contains(viewText, forbidden) {
			t.Fatalf("integration view exposed %q: %s", forbidden, viewText)
		}
	}
}

func assertNodeClientProviderError(t *testing.T, err error, wantCode derrors.Code, wantCause error, wantPhase, wantNodeID, wantClientID string) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", wantCode)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %T, want *DomainError", err)
	}
	if domainErr.Code != wantCode {
		t.Fatalf("error code = %q, want %q", domainErr.Code, wantCode)
	}
	if domainErr.Err != wantCause {
		t.Fatalf("direct provider cause = %v, want exact %v", domainErr.Err, wantCause)
	}
	if !errors.Is(err, wantCause) {
		t.Fatalf("error = %v, want provider cause %v", err, wantCause)
	}
	if !hasNodeClientContext(domainErr, "phase", wantPhase) {
		t.Fatalf("error context = %#v, want phase %q", domainErr.Context, wantPhase)
	}
	if !hasNodeClientContext(domainErr, "node_id", wantNodeID) {
		t.Fatalf("error context = %#v, want node_id %q", domainErr.Context, wantNodeID)
	}
	if wantClientID != "" && !hasNodeClientContext(domainErr, "client_id", wantClientID) {
		t.Fatalf("error context = %#v, want client_id %q", domainErr.Context, wantClientID)
	}
}

func hasNodeClientContext(err *derrors.DomainError, key, value string) bool {
	for _, pair := range err.Context {
		if pair.Key == key && pair.Value == value {
			return true
		}
	}
	return false
}

type recordingNodeClientRepository struct {
	bindings    []client.NodeClientBinding
	globals     map[string]client.GlobalClient
	listErr     error
	getErrors   map[string]error
	events      []string
	listCalls   int
	getCalls    []string
	listCtx     context.Context
	getContexts []context.Context
	listNodeID  string
}

func (r *recordingNodeClientRepository) ListBindingsByNode(ctx context.Context, nodeID string) ([]client.NodeClientBinding, error) {
	r.listCalls++
	r.listCtx = ctx
	r.listNodeID = nodeID
	r.events = append(r.events, "list:"+nodeID)
	return r.bindings, r.listErr
}

func (r *recordingNodeClientRepository) Get(ctx context.Context, clientID string) (client.GlobalClient, error) {
	r.getCalls = append(r.getCalls, clientID)
	r.getContexts = append(r.getContexts, ctx)
	r.events = append(r.events, "get:"+clientID)
	if err := r.getErrors[clientID]; err != nil {
		return client.GlobalClient{}, err
	}
	return r.globals[clientID], nil
}

type nodeClientListContextKey string

func openNodeClientListDB(t *testing.T, ctx context.Context) (*sql.DB, string) {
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

func seedNodeClientListNode(t *testing.T, db *sql.DB, nodeID string) {
	t.Helper()
	credentialID := nodeID + "-credential"
	if _, err := db.Exec(`
INSERT INTO ssh_credentials (id, name, kind, username, encrypted_secret, created_at, updated_at)
VALUES (?, ?, 'password', ?, ?, ?, ?)`,
		credentialID,
		"integration-credential",
		"integration-user",
		[]byte("opaque-secret"),
		"2026-08-30T00:00:00Z",
		"2026-08-30T00:00:00Z",
	); err != nil {
		t.Fatalf("seed credential: %v", err)
	}
	if _, err := db.Exec(`
INSERT INTO nodes (id, alias, host, ssh_port, credential_id, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		nodeID,
		"integration-node",
		"integration.example.com",
		22,
		credentialID,
		"2026-08-30T00:00:00Z",
		"2026-08-30T00:00:00Z",
	); err != nil {
		t.Fatalf("seed node: %v", err)
	}
}
