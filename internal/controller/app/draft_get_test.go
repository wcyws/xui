package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
)

func TestBuildControllerComposesDraftGetThroughProductionRouter(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatalf("BuildController() error = %v", err)
	}
	if _, ok := controller.Services.DraftReader.(*controllerdrafts.GetService); !ok {
		t.Fatalf("DraftReader = %T, want real *drafts.GetService", controller.Services.DraftReader)
	}

	ctx := context.Background()
	if _, err := controller.Services.CredentialCreator.CreateCredential(ctx, controllercredentials.CreateCredentialInput{
		Name:     "draft-get-credential",
		Type:     controllercredentials.CredentialKindPassword,
		Username: "root",
		Secret:   []byte("draft-get-secret"),
	}); err != nil {
		t.Fatalf("CreateCredential() error = %v", err)
	}
	var credentialID string
	if err := db.QueryRowContext(ctx, "SELECT id FROM ssh_credentials WHERE name = ?", "draft-get-credential").Scan(&credentialID); err != nil {
		t.Fatalf("query credential ID = %v", err)
	}

	emptyNode, err := controller.Services.NodeCreator.CreateNode(ctx, domainnodes.CreateNodeInput{
		Alias:      "draft-get-empty",
		Host:       "127.0.0.1",
		Port:       22,
		Credential: credentialID,
	})
	if err != nil {
		t.Fatalf("CreateNode(empty) error = %v", err)
	}
	existingNode, err := controller.Services.NodeCreator.CreateNode(ctx, domainnodes.CreateNodeInput{
		Alias:      "draft-get-existing",
		Host:       "127.0.0.2",
		Port:       22,
		Credential: credentialID,
	})
	if err != nil {
		t.Fatalf("CreateNode(existing) error = %v", err)
	}

	router := httpapi.BuildRouter(controller.Services)
	status, emptyView, apiErr := getDraftThroughRouter(t, router, emptyNode.ID)
	if status != http.StatusOK || apiErr != nil {
		t.Fatalf("empty Draft GET status/error = %d/%#v, want 200/nil", status, apiErr)
	}
	if emptyView.Draft.NodeID != emptyNode.ID || emptyView.Draft.Version != 1 || !reflect.DeepEqual(emptyView.Draft.Document, controllerdrafts.EmptyDocument()) {
		t.Fatalf("empty Draft GET = %#v, want version-one explicit empty Draft", emptyView.Draft)
	}
	if emptyView.Draft.CreatedAt.IsZero() || !emptyView.Draft.CreatedAt.Equal(emptyView.Draft.UpdatedAt) {
		t.Fatalf("empty Draft timestamps = %v/%v, want persisted creation timestamp", emptyView.Draft.CreatedAt, emptyView.Draft.UpdatedAt)
	}
	if emptyView.NodeClients == nil || len(emptyView.NodeClients) != 0 {
		t.Fatalf("empty Draft node clients = %#v, want non-nil empty view", emptyView.NodeClients)
	}
	var emptyVersion int64
	if err := db.QueryRowContext(ctx, "SELECT draft_version FROM node_drafts WHERE node_id = ?", emptyNode.ID).Scan(&emptyVersion); err != nil {
		t.Fatalf("read empty Draft row after GET = %v", err)
	}
	if emptyVersion != 1 {
		t.Fatalf("empty Draft row version after GET = %d, want 1", emptyVersion)
	}

	draftRepository := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	persistedEmpty, err := draftRepository.GetOrCreate(ctx, emptyNode.ID)
	if err != nil {
		t.Fatalf("read empty Draft after GET = %v", err)
	}
	if !reflect.DeepEqual(persistedEmpty, emptyView.Draft) {
		t.Fatalf("persisted empty Draft = %#v, want GET Draft %#v", persistedEmpty, emptyView.Draft)
	}

	clientRepository := storeclients.NewRepository(db, storecore.NewTransactor(db))
	const clientID = "draft-get-client"
	if _, err := clientRepository.Create(ctx, controllerclients.GlobalClient{
		ID:                   clientID,
		Name:                 "draft get client",
		Email:                "draft-get@example.test",
		VLESSUUID:            "22222222-2222-4222-8222-222222222222",
		HY2Auth:              "draft-get-hy2-auth",
		XrayUserStatIdentity: "draft-get-stat",
	}); err != nil {
		t.Fatalf("ClientRepository.Create() error = %v", err)
	}
	binding, err := clientRepository.UpsertBinding(ctx, controllerclients.NodeClientBinding{
		NodeID:     existingNode.ID,
		ClientID:   clientID,
		InboundIDs: []string{"draft-get-inbound"},
		Enabled:    true,
	})
	if err != nil {
		t.Fatalf("ClientRepository.UpsertBinding() error = %v", err)
	}

	initial, err := draftRepository.GetOrCreate(ctx, existingNode.ID)
	if err != nil {
		t.Fatalf("initialize existing Draft = %v", err)
	}
	saved, err := draftRepository.Save(ctx, controllerdrafts.Draft{
		NodeID:   existingNode.ID,
		Version:  initial.Version + 6,
		Document: draftPatchTestDocument(),
	})
	if err != nil {
		t.Fatalf("save complete Draft = %v", err)
	}

	status, existingView, apiErr := getDraftThroughRouter(t, router, existingNode.ID)
	if status != http.StatusOK || apiErr != nil {
		t.Fatalf("existing Draft GET status/error = %d/%#v, want 200/nil", status, apiErr)
	}
	if !reflect.DeepEqual(existingView.Draft.Document, saved.Document) || existingView.Draft.Version != saved.Version ||
		!existingView.Draft.CreatedAt.Equal(saved.CreatedAt) || !existingView.Draft.UpdatedAt.Equal(saved.UpdatedAt) {
		t.Fatalf("existing Draft GET = %#v, want unchanged persisted Draft %#v", existingView.Draft, saved)
	}
	wantNodeClients := []controllerclients.NodeClientView{{
		ClientID:             clientID,
		Binding:              binding,
		XrayUserStatIdentity: "draft-get-stat",
	}}
	if !reflect.DeepEqual(existingView.NodeClients, wantNodeClients) {
		t.Fatalf("existing Draft node clients = %#v, want persisted binding view %#v", existingView.NodeClients, wantNodeClients)
	}
	afterRead, err := draftRepository.GetOrCreate(ctx, existingNode.ID)
	if err != nil {
		t.Fatalf("read existing Draft after GET = %v", err)
	}
	if !reflect.DeepEqual(afterRead, saved) {
		t.Fatalf("existing Draft after GET = %#v, want unchanged %#v", afterRead, saved)
	}

	const missingNodeID = "draft-get-missing"
	status, _, apiErr = getDraftThroughRouter(t, router, missingNodeID)
	if status != http.StatusNotFound || apiErr == nil || apiErr.Code != common.APINotFound {
		t.Fatalf("missing-node Draft GET status/error = %d/%#v, want 404/NOT_FOUND", status, apiErr)
	}
	var missingVersion int64
	if err := db.QueryRowContext(ctx, "SELECT draft_version FROM node_drafts WHERE node_id = ?", missingNodeID).Scan(&missingVersion); err != nil {
		t.Fatalf("read missing-node Draft row after GET = %v", err)
	}
	if missingVersion != 1 {
		t.Fatalf("missing-node Draft row version after GET = %d, want 1", missingVersion)
	}
	initializedMissing, err := draftRepository.GetOrCreate(ctx, missingNodeID)
	if err != nil {
		t.Fatalf("read missing-node initialized Draft = %v", err)
	}
	if initializedMissing.Version != 1 || !reflect.DeepEqual(initializedMissing.Document, controllerdrafts.EmptyDocument()) {
		t.Fatalf("missing-node initialized Draft = %#v, want persisted version-one empty Draft", initializedMissing)
	}

	var databaseIndex int
	var databaseName, databasePath string
	if err := db.QueryRowContext(ctx, "PRAGMA database_list").Scan(&databaseIndex, &databaseName, &databasePath); err != nil {
		t.Fatalf("query controller database path = %v", err)
	}
	if databasePath == "" {
		t.Fatal("controller database path is empty, want reopenable SQLite path")
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close controller database = %v", err)
	}
	reopened, err := OpenControllerDB(ctx, ControllerConfig{
		DatabasePath:        databasePath,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("reopen controller database = %v", err)
	}
	defer reopened.Close()
	reopenedDrafts := storedrafts.NewRepository(reopened, storecore.NewTransactor(reopened))
	reopenedMissing, err := reopenedDrafts.GetOrCreate(ctx, missingNodeID)
	if err != nil {
		t.Fatalf("reopen missing-node Draft = %v", err)
	}
	if !reflect.DeepEqual(reopenedMissing, initializedMissing) {
		t.Fatalf("reopened missing-node Draft = %#v, want preserved initialization %#v", reopenedMissing, initializedMissing)
	}
	reopenedExisting, err := reopenedDrafts.GetOrCreate(ctx, existingNode.ID)
	if err != nil {
		t.Fatalf("reopen existing Draft = %v", err)
	}
	if !reflect.DeepEqual(reopenedExisting, saved) {
		t.Fatalf("reopened existing Draft = %#v, want unchanged %#v", reopenedExisting, saved)
	}
}

func getDraftThroughRouter(t *testing.T, router http.Handler, nodeID string) (int, controllerdrafts.DraftView, *common.APIError) {
	t.Helper()
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(
		http.MethodGet,
		"/api/v1/nodes/"+nodeID+"/draft",
		nil,
	))
	var envelope struct {
		OK    bool                       `json:"ok"`
		Data  controllerdrafts.DraftView `json:"data"`
		Error *common.APIError           `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode Draft GET response = %v; body=%s", err, recorder.Body.String())
	}
	if recorder.Code == http.StatusOK && (!envelope.OK || envelope.Error != nil) {
		t.Fatalf("successful Draft GET envelope = %#v", envelope)
	}
	return recorder.Code, envelope.Data, envelope.Error
}
