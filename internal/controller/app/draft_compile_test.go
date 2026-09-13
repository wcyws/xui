package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	httpdrafts "github.com/wcyws/xui/internal/controller/httpapi/drafts"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestBuildControllerComposesDraftCompileThroughProductionRouter(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatalf("BuildController() error = %v", err)
	}

	ctx := context.Background()
	_, err = controller.Services.CredentialCreator.CreateCredential(ctx, controllercredentials.CreateCredentialInput{
		Name:     "draft-compile-credential",
		Type:     controllercredentials.CredentialKindPassword,
		Username: "root",
		Secret:   []byte("draft-compile-secret"),
	})
	if err != nil {
		t.Fatalf("CreateCredential() error = %v", err)
	}
	var credentialID string
	if err := db.QueryRowContext(ctx, "SELECT id FROM ssh_credentials WHERE name = ?", "draft-compile-credential").Scan(&credentialID); err != nil {
		t.Fatalf("query credential ID = %v", err)
	}
	node, err := controller.Services.NodeCreator.CreateNode(ctx, domainnodes.CreateNodeInput{
		Alias:      "draft-compile-node",
		Host:       "127.0.0.1",
		Port:       22,
		Credential: credentialID,
	})
	if err != nil {
		t.Fatalf("CreateNode() error = %v", err)
	}

	clientRepository := storeclients.NewRepository(db, storecore.NewTransactor(db))
	const clientID = "draft-compile-client"
	if _, err := clientRepository.Create(ctx, controllerclients.GlobalClient{
		ID:                   clientID,
		Name:                 "draft compile client",
		Email:                "display@example.test",
		VLESSUUID:            "11111111-1111-4111-8111-111111111111",
		HY2Auth:              "draft-compile-hy2-auth",
		XrayUserStatIdentity: "draft-compile-stat",
	}); err != nil {
		t.Fatalf("ClientRepository.Create() error = %v", err)
	}
	if _, err := clientRepository.UpsertBinding(ctx, controllerclients.NodeClientBinding{
		NodeID:     node.ID,
		ClientID:   clientID,
		InboundIDs: []string{"draft-compile-inbound"},
		Enabled:    true,
	}); err != nil {
		t.Fatalf("ClientRepository.UpsertBinding() error = %v", err)
	}

	router := httpapi.BuildRouter(controller.Services)
	document := draftCompileDocument()
	if saved := patchDraftThroughRouter(t, router, node.ID, document); saved.Version != 2 {
		t.Fatalf("saved Draft version = %d, want first PATCH version 2", saved.Version)
	}
	draftRepository := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	savedBeforeCompile, err := draftRepository.GetOrCreate(ctx, node.ID)
	if err != nil {
		t.Fatalf("Draft read before compile = %v", err)
	}

	status, compiled, apiErr := postDraftCompileThroughRouter(t, router, node.ID)
	if status != http.StatusOK || apiErr != nil {
		t.Fatalf("successful compile status/error = %d/%#v, want 200/nil", status, apiErr)
	}
	if compiled.NodeID != node.ID || compiled.CoreType != "xray" || compiled.TargetVersion != "26.7.28" || compiled.APIAddress != "127.0.0.1:19085" {
		t.Fatalf("compiled metadata = %#v", compiled)
	}
	if !json.Valid(compiled.JSON) {
		t.Fatalf("compiled JSON is invalid: %s", compiled.JSON)
	}
	var finalConfig map[string]any
	if err := json.Unmarshal(compiled.JSON, &finalConfig); err != nil {
		t.Fatalf("decode compiled JSON = %v", err)
	}
	if !reflect.DeepEqual(compiled.Config, finalConfig) {
		t.Fatalf("compiled Config and JSON trees differ: config=%#v json=%#v", compiled.Config, finalConfig)
	}
	logConfig, ok := finalConfig["log"].(map[string]any)
	if !ok || logConfig["loglevel"] != "warning" {
		t.Fatalf("compiled raw patch = %#v, want loglevel warning", finalConfig["log"])
	}
	if len(compiled.ClientIdentities) != 1 || compiled.ClientIdentities[0].ClientID != clientID {
		t.Fatalf("compiled client identities = %#v, want real Client identity", compiled.ClientIdentities)
	}
	if len(compiled.InboundBindings) != 1 || compiled.InboundBindings[0].InboundID != "draft-compile-inbound" || len(compiled.InboundBindings[0].ClientIDs) != 1 || compiled.InboundBindings[0].ClientIDs[0] != clientID {
		t.Fatalf("compiled inbound bindings = %#v, want real Binding", compiled.InboundBindings)
	}
	if len(compiled.Trace["node"][node.ID]) == 0 || len(compiled.Trace["inbound"]["draft-compile-inbound"]) == 0 {
		t.Fatalf("compiled trace = %#v, want final JSON pointers", compiled.Trace)
	}

	afterSuccess, err := draftRepository.GetOrCreate(ctx, node.ID)
	if err != nil {
		t.Fatalf("Draft read after successful compile = %v", err)
	}
	assertDraftCompileUnchanged(t, afterSuccess, savedBeforeCompile)

	failingDocument := document
	failingDocument.RawPatch = controllerdrafts.RawPatch{
		Present: true,
		Value:   json.RawMessage("null"),
	}
	patchDraftThroughRouter(t, router, node.ID, failingDocument)
	savedBeforeFailure, err := draftRepository.GetOrCreate(ctx, node.ID)
	if err != nil {
		t.Fatalf("Draft read before failed compile = %v", err)
	}
	status, _, apiErr = postDraftCompileThroughRouter(t, router, node.ID)
	if status != http.StatusInternalServerError || apiErr == nil || apiErr.Code != common.APIInternalError {
		t.Fatalf("failed compile status/error = %d/%#v, want 500/INTERNAL_ERROR", status, apiErr)
	}
	afterFailure, err := draftRepository.GetOrCreate(ctx, node.ID)
	if err != nil {
		t.Fatalf("Draft read after failed compile = %v", err)
	}
	assertDraftCompileUnchanged(t, afterFailure, savedBeforeFailure)

	const missingNodeID = "draft-compile-missing"
	status, _, apiErr = postDraftCompileThroughRouter(t, router, missingNodeID)
	if status != http.StatusNotFound || apiErr == nil || apiErr.Code != common.APINotFound {
		t.Fatalf("missing Draft status/error = %d/%#v, want 404/NOT_FOUND", status, apiErr)
	}
	var missingRows int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM node_drafts WHERE node_id = ?", missingNodeID).Scan(&missingRows); err != nil {
		t.Fatalf("missing Draft row count = %v", err)
	}
	if missingRows != 0 {
		t.Fatalf("missing Draft row count = %d, want 0", missingRows)
	}
}

func patchDraftThroughRouter(t *testing.T, router http.Handler, nodeID string, document controllerdrafts.Document) controllerdrafts.Draft {
	t.Helper()
	requestBody, err := json.Marshal(httpdrafts.PatchDraftRequest{
		Inbounds:  &document.Inbounds,
		Outbounds: &document.Outbounds,
		Core:      &document.Core,
		RawPatch:  &document.RawPatch,
	})
	if err != nil {
		t.Fatalf("marshal Draft PATCH request = %v", err)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/nodes/"+nodeID+"/draft",
		strings.NewReader(string(requestBody)),
	))
	if recorder.Code != http.StatusOK {
		t.Fatalf("Draft PATCH status = %d, want 200; body=%s", recorder.Code, recorder.Body.String())
	}
	var envelope struct {
		OK    bool                   `json:"ok"`
		Data  controllerdrafts.Draft `json:"data"`
		Error *common.APIError       `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode Draft PATCH response = %v; body=%s", err, recorder.Body.String())
	}
	if !envelope.OK || envelope.Error != nil || envelope.Data.NodeID != nodeID {
		t.Fatalf("Draft PATCH envelope = %#v, want persisted Draft", envelope)
	}
	return envelope.Data
}

func postDraftCompileThroughRouter(t *testing.T, router http.Handler, nodeID string) (int, httpdrafts.CompileDraftResponse, *common.APIError) {
	t.Helper()
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(
		http.MethodPost,
		"/api/v1/nodes/"+nodeID+"/draft/compile",
		strings.NewReader(`{}`),
	))
	var envelope struct {
		OK    bool                            `json:"ok"`
		Data  httpdrafts.CompileDraftResponse `json:"data"`
		Error *common.APIError                `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode Draft compile response = %v; body=%s", err, recorder.Body.String())
	}
	if recorder.Code == http.StatusOK && !envelope.OK {
		t.Fatalf("successful Draft compile envelope = %#v", envelope)
	}
	return recorder.Code, envelope.Data, envelope.Error
}

func assertDraftCompileUnchanged(t *testing.T, got, want controllerdrafts.Draft) {
	t.Helper()
	if got.NodeID != want.NodeID || got.Version != want.Version || !got.CreatedAt.Equal(want.CreatedAt) || !got.UpdatedAt.Equal(want.UpdatedAt) || !reflect.DeepEqual(got.Document, want.Document) {
		t.Fatalf("Draft after compile = %#v, want unchanged %#v", got, want)
	}
}

func draftCompileDocument() controllerdrafts.Document {
	return controllerdrafts.Document{
		SchemaVersion: controllerdrafts.DocumentSchemaVersion,
		Inbounds: []controllerdrafts.InboundConfig{
			{
				ID:                "draft-compile-inbound",
				Tag:               "draft-compile-inbound",
				Protocol:          ir.ProtocolVLESS,
				Listen:            "127.0.0.1",
				Port:              12001,
				DefaultOutboundID: "draft-compile-outbound",
				ProtocolConfig:    json.RawMessage(`{"decryption":"none"}`),
				Transport:         transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
				Security:          security.SecurityConfig{Kind: security.KindNone},
			},
		},
		Outbounds: []controllerdrafts.OutboundConfig{
			{
				OutboundConfig: ir.OutboundConfig{
					ID:       "draft-compile-outbound",
					Tag:      "draft-compile-outbound",
					Protocol: ir.ProtocolFreedom,
				},
				Freedom: outbound.FreedomConfig{DomainStrategy: "UseIPv4"},
			},
		},
		Core: controllerdrafts.CoreMetadata{
			CoreType:      "xray",
			TargetVersion: "26.7.28",
			APIAddress:    "127.0.0.1:19085",
		},
		RawPatch: controllerdrafts.RawPatch{
			Present: true,
			Value:   json.RawMessage(`{"log":{"loglevel":"warning"}}`),
		},
	}
}
