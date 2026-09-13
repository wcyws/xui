package drafts_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
)

func TestGetOrCreateDraftUsesProvidersInOrderAndReturnsJSONView(t *testing.T) {
	ctx := context.WithValue(context.Background(), getContextKey("request"), "value")
	nodeID := "node-get-provider-order"
	wantDraft := controllerdrafts.Draft{NodeID: nodeID, Version: 4}
	wantClients := []controllerclients.NodeClientView{{
		ClientID:             "client-get-provider",
		XrayUserStatIdentity: "stat-get-provider",
	}}
	events := make([]string, 0, 2)
	draftGetter := &recordingGetDraftGetter{
		draft:  wantDraft,
		events: &events,
	}
	clientLister := &recordingGetNodeClientLister{
		views:  wantClients,
		events: &events,
	}

	got, err := controllerdrafts.NewGetService(draftGetter, clientLister).GetOrCreateDraft(ctx, nodeID)
	if err != nil {
		t.Fatalf("GetOrCreateDraft() error = %v", err)
	}
	if !reflect.DeepEqual(got.Draft, wantDraft) || !reflect.DeepEqual(got.NodeClients, wantClients) {
		t.Fatalf("GetOrCreateDraft() = %#v, want draft %#v and clients %#v", got, wantDraft, wantClients)
	}
	if !reflect.DeepEqual(events, []string{"draft:" + nodeID, "clients:" + nodeID}) {
		t.Fatalf("provider call order = %v, want F21 then F08", events)
	}
	if draftGetter.ctx != ctx || draftGetter.nodeID != nodeID || clientLister.ctx != ctx || clientLister.nodeID != nodeID {
		t.Fatal("GetOrCreateDraft() did not pass the original context and node ID to both providers")
	}

	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal(DraftView) error = %v", err)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &object); err != nil {
		t.Fatalf("json.Unmarshal(DraftView) error = %v", err)
	}
	if _, ok := object["draft"]; !ok {
		t.Fatalf("DraftView JSON = %s, missing draft", encoded)
	}
	if _, ok := object["node_clients"]; !ok {
		t.Fatalf("DraftView JSON = %s, missing node_clients", encoded)
	}
}

func TestGetOrCreateDraftDraftFailureSkipsClientList(t *testing.T) {
	cause := errors.New("draft provider cause")
	providerErr := derrors.New("draft.provider_get_or_create_failed", "draft provider failed").WithWrap(cause)
	events := make([]string, 0, 2)
	draftGetter := &recordingGetDraftGetter{err: providerErr, events: &events}
	clientLister := &recordingGetNodeClientLister{events: &events}

	got, err := controllerdrafts.NewGetService(draftGetter, clientLister).GetOrCreateDraft(
		context.Background(),
		"node-get-draft-failure",
	)
	if !reflect.DeepEqual(got, controllerdrafts.DraftView{}) || err != providerErr || !errors.Is(err, cause) {
		t.Fatalf("draft provider result = %#v, %v; want zero view and original provider error", got, err)
	}
	if !reflect.DeepEqual(events, []string{"draft:node-get-draft-failure"}) || clientLister.calls != 0 {
		t.Fatalf("provider calls = events:%v client_list:%d, want only F21", events, clientLister.calls)
	}
}

func TestGetOrCreateDraftClientFailureReturnsZeroView(t *testing.T) {
	cause := errors.New("client list provider cause")
	providerErr := derrors.New("clients.provider_list_failed", "client list provider failed").WithWrap(cause)
	wantDraft := controllerdrafts.Draft{NodeID: "node-get-client-failure", Version: 7}
	events := make([]string, 0, 2)
	draftGetter := &recordingGetDraftGetter{draft: wantDraft, events: &events}
	clientLister := &recordingGetNodeClientLister{err: providerErr, events: &events}

	got, err := controllerdrafts.NewGetService(draftGetter, clientLister).GetOrCreateDraft(
		context.Background(),
		wantDraft.NodeID,
	)
	if !reflect.DeepEqual(got, controllerdrafts.DraftView{}) || err != providerErr || !errors.Is(err, cause) {
		t.Fatalf("client provider result = %#v, %v; want zero view and original provider error", got, err)
	}
	if !reflect.DeepEqual(events, []string{"draft:" + wantDraft.NodeID, "clients:" + wantDraft.NodeID}) {
		t.Fatalf("provider calls = %v, want F21 then F08", events)
	}
}

func TestGetOrCreateDraftUsesProductionProvidersAcrossReopenAndRefreshesIdentity(t *testing.T) {
	ctx := context.Background()
	nodeID := "node-get-real-chain"
	clientID := "client-get-real"
	secondClientID := "client-get-real-zulu"
	db, path := openReplaceDB(t)
	transactor := storecore.NewTransactor(db)
	seedPreviewNode(t, ctx, db, transactor, nodeID)

	clientRepository := storeclients.NewRepository(db, transactor)
	for _, client := range []controllerclients.GlobalClient{
		{
			ID:                   clientID,
			Name:                 "get-display-only",
			Email:                "get-email-only@example.test",
			VLESSUUID:            "get-vless-secret",
			HY2Auth:              "get-hy2-secret",
			XrayUserStatIdentity: "get-stat-before",
		},
		{
			ID:                   secondClientID,
			Name:                 "get-second-display-only",
			Email:                "get-second-email-only@example.test",
			VLESSUUID:            "get-second-vless-secret",
			HY2Auth:              "get-second-hy2-secret",
			XrayUserStatIdentity: "get-second-stat-before",
		},
	} {
		if _, err := clientRepository.Create(ctx, client); err != nil {
			t.Fatalf("ClientRepo.Create(%q) error = %v", client.ID, err)
		}
	}
	for _, binding := range []controllerclients.NodeClientBinding{
		{NodeID: nodeID, ClientID: clientID, InboundIDs: []string{"get-inbound"}, Enabled: true},
		{NodeID: nodeID, ClientID: secondClientID, InboundIDs: []string{"get-second-inbound", "get-second-inbound-2"}},
	} {
		if _, err := clientRepository.UpsertBinding(ctx, binding); err != nil {
			t.Fatalf("ClientRepo.UpsertBinding(%q) error = %v", binding.ClientID, err)
		}
	}

	draftRepository := storedrafts.NewRepository(db, transactor)
	service := controllerdrafts.NewGetService(
		draftRepository,
		controllerclients.NewNodeClientListReader(clientRepository),
	)
	initial, err := service.GetOrCreateDraft(ctx, nodeID)
	if err != nil {
		t.Fatalf("initial GetOrCreateDraft() error = %v", err)
	}
	if initial.Draft.Version != 1 || initial.Draft.Document.SchemaVersion != controllerdrafts.DocumentSchemaVersion ||
		len(initial.Draft.Document.Inbounds) != 0 || len(initial.Draft.Document.Outbounds) != 0 ||
		initial.Draft.Document.Core != (controllerdrafts.CoreMetadata{}) || initial.Draft.Document.RawPatch.Present ||
		string(initial.Draft.Document.RawPatch.Value) != "null" {
		t.Fatalf("initial Draft = %#v, want F21's explicit unconfigured state", initial.Draft)
	}
	if len(initial.NodeClients) != 2 ||
		initial.NodeClients[0].ClientID != clientID || initial.NodeClients[0].Binding.Enabled != true ||
		!reflect.DeepEqual(initial.NodeClients[0].Binding.InboundIDs, []string{"get-inbound"}) ||
		initial.NodeClients[0].XrayUserStatIdentity != "get-stat-before" ||
		initial.NodeClients[1].ClientID != secondClientID || initial.NodeClients[1].Binding.Enabled ||
		!reflect.DeepEqual(initial.NodeClients[1].Binding.InboundIDs, []string{"get-second-inbound", "get-second-inbound-2"}) ||
		initial.NodeClients[1].XrayUserStatIdentity != "get-second-stat-before" {
		t.Fatalf("initial NodeClients = %#v, want provider order and binding/identity values", initial.NodeClients)
	}

	saved, err := draftRepository.Save(ctx, controllerdrafts.Draft{
		NodeID:   nodeID,
		Version:  9,
		Document: replaceDocument("get-real", 15001, `{"retain":true}`),
	})
	if err != nil {
		t.Fatalf("DraftRepo.Save() error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial database: %v", err)
	}

	reopened := openReopenedReplaceDB(t, path)
	defer reopened.Close()
	reopenedClients := storeclients.NewRepository(reopened, storecore.NewTransactor(reopened))
	reopenedDrafts := storedrafts.NewRepository(reopened, storecore.NewTransactor(reopened))
	reopenedService := controllerdrafts.NewGetService(
		reopenedDrafts,
		controllerclients.NewNodeClientListReader(reopenedClients),
	)
	reopenedView, err := reopenedService.GetOrCreateDraft(ctx, nodeID)
	if err != nil {
		t.Fatalf("reopened GetOrCreateDraft() error = %v", err)
	}
	if !reflect.DeepEqual(reopenedView.Draft, saved) || len(reopenedView.NodeClients) != 2 ||
		reopenedView.NodeClients[0].XrayUserStatIdentity != "get-stat-before" ||
		reopenedView.NodeClients[1].XrayUserStatIdentity != "get-second-stat-before" {
		t.Fatalf("reopened view = %#v, want persisted Draft %#v and original identities", reopenedView, saved)
	}

	if _, err := reopened.ExecContext(ctx, `
UPDATE clients
SET xray_user_stat_identity = ?
WHERE id = ?`, "get-stat-after", clientID); err != nil {
		t.Fatalf("update client identity: %v", err)
	}
	refreshed, err := reopenedService.GetOrCreateDraft(ctx, nodeID)
	if err != nil {
		t.Fatalf("refreshed GetOrCreateDraft() error = %v", err)
	}
	if !reflect.DeepEqual(refreshed.Draft, saved) {
		t.Fatalf("refreshed Draft = %#v, want unchanged persisted Draft %#v", refreshed.Draft, saved)
	}
	if len(refreshed.NodeClients) != 2 || refreshed.NodeClients[0].XrayUserStatIdentity != "get-stat-after" ||
		refreshed.NodeClients[1].XrayUserStatIdentity != "get-second-stat-before" {
		t.Fatalf("refreshed NodeClients = %#v, want latest identity view", refreshed.NodeClients)
	}
	viewText := fmt.Sprintf("%#v", refreshed.NodeClients)
	for _, forbidden := range []string{
		"get-display-only", "get-email-only@example.test", "get-vless-secret", "get-hy2-secret",
		"get-second-display-only", "get-second-email-only@example.test", "get-second-vless-secret", "get-second-hy2-secret",
	} {
		if strings.Contains(viewText, forbidden) {
			t.Fatalf("NodeClients view exposed %q: %s", forbidden, viewText)
		}
	}
}

func TestGetOrCreateDraftRealClientFailureKeepsF21Initialization(t *testing.T) {
	ctx := context.Background()
	nodeID := "node-get-missing-for-client-list"
	db, _ := openReplaceDB(t)
	draftRepository := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	clientRepository := storeclients.NewRepository(db, storecore.NewTransactor(db))
	service := controllerdrafts.NewGetService(
		draftRepository,
		controllerclients.NewNodeClientListReader(clientRepository),
	)

	got, err := service.GetOrCreateDraft(ctx, nodeID)
	if !reflect.DeepEqual(got, controllerdrafts.DraftView{}) || err == nil || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("F08 failure result = %#v, %v; want zero view and preserved not-found cause", got, err)
	}
	var rows int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM node_drafts WHERE node_id = ?`, nodeID).Scan(&rows); err != nil {
		t.Fatalf("count initialized Draft rows: %v", err)
	}
	if rows != 1 {
		t.Fatalf("initialized Draft rows = %d, want one committed F21 row", rows)
	}
	initialized, err := draftRepository.GetOrCreate(ctx, nodeID)
	if err != nil {
		t.Fatalf("read retained F21 Draft: %v", err)
	}
	if initialized.Version != 1 || initialized.Document.SchemaVersion != controllerdrafts.DocumentSchemaVersion {
		t.Fatalf("retained F21 Draft = %#v, want version-one unconfigured Draft", initialized)
	}
}

type recordingGetDraftGetter struct {
	draft  controllerdrafts.Draft
	err    error
	events *[]string
	ctx    context.Context
	nodeID string
	calls  int
}

func (g *recordingGetDraftGetter) GetOrCreate(ctx context.Context, nodeID string) (controllerdrafts.Draft, error) {
	g.calls++
	g.ctx = ctx
	g.nodeID = nodeID
	*g.events = append(*g.events, "draft:"+nodeID)
	return g.draft, g.err
}

type recordingGetNodeClientLister struct {
	views  []controllerclients.NodeClientView
	err    error
	events *[]string
	ctx    context.Context
	nodeID string
	calls  int
}

func (l *recordingGetNodeClientLister) ListNodeClients(ctx context.Context, nodeID string) ([]controllerclients.NodeClientView, error) {
	l.calls++
	l.ctx = ctx
	l.nodeID = nodeID
	*l.events = append(*l.events, "clients:"+nodeID)
	return l.views, l.err
}

type getContextKey string
