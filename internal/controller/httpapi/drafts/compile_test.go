package drafts_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	httpdrafts "github.com/wcyws/xui/internal/controller/httpapi/drafts"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestHandleCompileDraftReturnsCompleteCompiledArtifact(t *testing.T) {
	ctx := common.WithRequestID(context.Background(), "compile-request")
	want := compiler.CompiledNode{
		NodeID:        "compiled-node",
		CoreType:      "xray",
		TargetVersion: "26.7.28",
		APIAddress:    "127.0.0.1:10085",
		Config: map[string]any{
			"provider": map[string]any{"kind": "typed"},
			"inbounds": []any{map[string]any{"tag": "in-1"}},
		},
		JSON: []byte(`{"provider":{"kind":"typed"},"inbounds":[{"tag":"in-1"}]}`),
		ClientIdentities: []compiler.ClientIdentity{
			{ClientID: "client-1", CoreEmail: "client-1@example.test"},
		},
		InboundBindings: []compiler.InboundBinding{
			{InboundID: "in-1", Tag: "in-1", Protocol: "vless", ClientIDs: []string{"client-1"}},
		},
		OutboundIdentities: []compiler.OutboundIdentity{
			{OutboundID: "out-1", Tag: "direct", Protocol: "freedom"},
		},
		Warnings: []ir.Warning{
			{Code: "provider.warning", Message: "provider warning"},
		},
		Validation: ir.ValidationReport{
			Valid:    true,
			Findings: []ir.Validation{},
		},
		Trace: compiler.TraceMap{
			"node": map[string][]string{"compiled-node": {""}},
		},
	}
	compilerSpy := &recordingDraftCompiler{result: want}
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/nodes/path-node/draft/compile",
		strings.NewReader(`{"unknown":{"provider":"opaque"}}`),
	).WithContext(ctx)
	request.SetPathValue("id", "path-node")
	recorder := httptest.NewRecorder()

	if err := httpdrafts.NewCompileHandler(compilerSpy).HandleCompileDraft(recorder, request); err != nil {
		t.Fatalf("HandleCompileDraft() error = %v", err)
	}
	if compilerSpy.calls != 1 || compilerSpy.ctx != ctx || compilerSpy.nodeID != "path-node" {
		t.Fatalf("CompilePreview call = %d/%p/%q, want one exact context and path ID", compilerSpy.calls, compilerSpy.ctx, compilerSpy.nodeID)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}

	var envelope struct {
		OK        bool             `json:"ok"`
		RequestID string           `json:"request_id"`
		Data      json.RawMessage  `json:"data"`
		Error     *common.APIError `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response envelope: %v; body=%s", err, recorder.Body.String())
	}
	if !envelope.OK || envelope.RequestID != "compile-request" || envelope.Error != nil {
		t.Fatalf("response envelope = %#v, want successful compile response", envelope)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(envelope.Data, &fields); err != nil {
		t.Fatalf("decode response data object: %v", err)
	}
	wantFields := []string{
		"node_id", "core_type", "target_version", "api_address", "config", "json",
		"client_identities", "inbound_bindings", "outbound_identities", "service_identities", "relay_outbounds", "warnings",
		"validation", "trace",
	}
	if len(fields) != len(wantFields) {
		t.Fatalf("response data fields = %#v, want exactly %d fields", fields, len(wantFields))
	}
	for _, field := range wantFields {
		if _, ok := fields[field]; !ok {
			t.Errorf("response data missing field %q", field)
		}
	}
	var got httpdrafts.CompileDraftResponse
	if err := json.Unmarshal(envelope.Data, &got); err != nil {
		t.Fatalf("decode CompileDraftResponse: %v", err)
	}
	if !reflect.DeepEqual(got, (httpdrafts.CompileDraftResponse{
		NodeID:             want.NodeID,
		CoreType:           want.CoreType,
		TargetVersion:      want.TargetVersion,
		APIAddress:         want.APIAddress,
		Config:             want.Config,
		JSON:               json.RawMessage(want.JSON),
		ClientIdentities:   want.ClientIdentities,
		InboundBindings:    want.InboundBindings,
		OutboundIdentities: want.OutboundIdentities,
		Warnings:           want.Warnings,
		Validation:         want.Validation,
		Trace:              want.Trace,
	})) {
		t.Fatalf("response artifact = %#v, want %#v", got, want)
	}
	var rendered map[string]any
	if err := json.Unmarshal(got.JSON, &rendered); err != nil {
		t.Fatalf("decode response json field: %v", err)
	}
	if _, ok := rendered["provider"].(map[string]any); !ok {
		t.Fatalf("response json provider = %#v, want nested object", rendered["provider"])
	}
}

func TestHandleCompileDraftAcceptsNullAndUnknownBody(t *testing.T) {
	for _, body := range []string{
		"null",
		`{"future":{"provider":"opaque"}}`,
	} {
		t.Run(body, func(t *testing.T) {
			compilerSpy := &recordingDraftCompiler{}
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/nodes/node-id/draft/compile",
				strings.NewReader(body),
			)
			request.SetPathValue("id", "node-id")

			if err := httpdrafts.NewCompileHandler(compilerSpy).HandleCompileDraft(recorder, request); err != nil {
				t.Fatalf("HandleCompileDraft() error = %v", err)
			}
			if compilerSpy.calls != 1 {
				t.Fatalf("CompilePreview calls = %d, want 1", compilerSpy.calls)
			}
			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
			}
		})
	}
}

func TestHandleCompileDraftRejectsBadBodyWithoutCompiling(t *testing.T) {
	for _, body := range []string{
		"",
		`1`,
		`{} {}`,
	} {
		t.Run(body, func(t *testing.T) {
			compilerSpy := &recordingDraftCompiler{}
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/nodes/node-id/draft/compile",
				strings.NewReader(body),
			)
			request.SetPathValue("id", "node-id")

			if err := httpdrafts.NewCompileHandler(compilerSpy).HandleCompileDraft(recorder, request); err == nil {
				t.Fatal("HandleCompileDraft() error = nil, want API_BAD_JSON cause")
			}
			if compilerSpy.calls != 0 {
				t.Fatalf("CompilePreview calls = %d, want 0 after decode failure", compilerSpy.calls)
			}
			assertErrorEnvelope(t, recorder, http.StatusBadRequest, "API_BAD_JSON")
		})
	}
}

func TestHandleCompileDraftPreservesCompilerAndWriterCauses(t *testing.T) {
	compilerCause := errors.New("draft compile compiler sentinel")
	compilerSpy := &recordingDraftCompiler{err: compilerCause}
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/nodes/node-id/draft/compile",
		strings.NewReader(`{}`),
	)

	err := httpdrafts.NewCompileHandler(compilerSpy).HandleCompileDraft(&brokenResponseWriter{}, request)
	if !errors.Is(err, compilerCause) {
		t.Fatalf("error = %v, want compiler cause %v", err, compilerCause)
	}
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("error = %v, want writer cause %v", err, io.ErrClosedPipe)
	}
}

func TestHandleCompileDraftUsesRealPreviewAndLeavesDraftUnchanged(t *testing.T) {
	const nodeID = "node-http-compile"
	fixture := seedCompileFixture(t, nodeID)
	serverMux := http.NewServeMux()
	serverMux.Handle(
		"POST /api/v1/nodes/{id}/draft/compile",
		httpdrafts.NewCompileHandler(fixture.service),
	)
	server := httptest.NewServer(serverMux)
	defer server.Close()

	request, err := http.NewRequest(
		http.MethodPost,
		server.URL+"/api/v1/nodes/"+nodeID+"/draft/compile",
		strings.NewReader(`{}`),
	)
	if err != nil {
		t.Fatalf("new compile request: %v", err)
	}
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatalf("compile HTTP request: %v", err)
	}
	var envelope struct {
		OK    bool             `json:"ok"`
		Data  json.RawMessage  `json:"data"`
		Error *common.APIError `json:"error"`
	}
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		_ = response.Body.Close()
		t.Fatalf("decode compile response: %v", err)
	}
	if err := response.Body.Close(); err != nil {
		t.Fatalf("close compile response: %v", err)
	}
	if response.StatusCode != http.StatusOK || !envelope.OK || envelope.Error != nil {
		t.Fatalf("compile response status/envelope = %d/%#v, want successful response", response.StatusCode, envelope)
	}

	var compiled httpdrafts.CompileDraftResponse
	if err := json.Unmarshal(envelope.Data, &compiled); err != nil {
		t.Fatalf("decode CompileDraftResponse: %v", err)
	}
	if compiled.NodeID != nodeID || compiled.CoreType != "xray" || compiled.TargetVersion != "26.7.28" || compiled.APIAddress != "127.0.0.1:19085" {
		t.Fatalf("compiled metadata = %#v", compiled)
	}
	if !json.Valid(compiled.JSON) {
		t.Fatalf("compiled JSON is invalid: %s", compiled.JSON)
	}
	var final map[string]any
	if err := json.Unmarshal(compiled.JSON, &final); err != nil {
		t.Fatalf("decode compiled JSON: %v", err)
	}
	if !reflect.DeepEqual(compiled.Config, final) {
		t.Fatalf("compiled Config and JSON trees differ: config=%#v json=%#v", compiled.Config, final)
	}
	logConfig, ok := final["log"].(map[string]any)
	if !ok || logConfig["loglevel"] != "warning" {
		t.Fatalf("compiled raw patch = %#v, want loglevel warning", final["log"])
	}
	if len(compiled.ClientIdentities) != 1 || compiled.ClientIdentities[0].ClientID != "client-http" {
		t.Fatalf("compiled client identities = %#v, want PM04 identity", compiled.ClientIdentities)
	}
	if len(compiled.InboundBindings) != 1 || compiled.InboundBindings[0].InboundID != "in-http" {
		t.Fatalf("compiled inbound bindings = %#v, want PM04 binding", compiled.InboundBindings)
	}
	if len(compiled.Trace["node"][nodeID]) != 1 || len(compiled.Trace["inbound"]["in-http"]) != 1 {
		t.Fatalf("compiled trace = %#v, want node and inbound pointers", compiled.Trace)
	}
	if !reflect.DeepEqual(compiled.Trace["inbound"]["in-http"], []string{"/inbounds/1"}) ||
		!reflect.DeepEqual(compiled.Trace["client"]["client-http"], []string{"/inbounds/1/settings/clients/0"}) {
		t.Fatalf("compiled trace pointers = %#v, want final in-http/client paths", compiled.Trace)
	}
	inbounds, ok := final["inbounds"].([]any)
	if !ok || len(inbounds) < 2 {
		t.Fatalf("compiled final inbounds = %#v, want local API plus in-http", final["inbounds"])
	}
	compiledInbound, ok := inbounds[1].(map[string]any)
	if !ok || compiledInbound["tag"] != "in-http" {
		t.Fatalf("compiled final in-http = %#v, want index 1", inbounds[1])
	}
	settings, ok := compiledInbound["settings"].(map[string]any)
	if !ok {
		t.Fatalf("compiled final in-http settings = %#v, want object", compiledInbound["settings"])
	}
	clients, ok := settings["clients"].([]any)
	if !ok || len(clients) != 1 {
		t.Fatalf("compiled final in-http clients = %#v, want one client", settings["clients"])
	}
	compiledClient, ok := clients[0].(map[string]any)
	if !ok || compiledClient["id"] != "11111111-1111-4111-8111-111111111111" {
		t.Fatalf("compiled final client = %#v, want PM04 VLESS UUID", clients[0])
	}

	readBack, err := fixture.drafts.GetOrCreate(context.Background(), nodeID)
	if err != nil {
		t.Fatalf("Draft read after compile: %v", err)
	}
	assertCompileDraftUnchanged(t, readBack, fixture.saved)

	if err := fixture.db.Close(); err != nil {
		t.Fatalf("close initial compile DB: %v", err)
	}
	reopened := openReopenedDraftHTTPDB(t, fixture.path)
	defer reopened.Close()
	reopenedDraft, err := storedrafts.NewRepository(reopened, storecore.NewTransactor(reopened)).GetOrCreate(context.Background(), nodeID)
	if err != nil {
		t.Fatalf("reopen Draft read after compile: %v", err)
	}
	assertCompileDraftUnchanged(t, reopenedDraft, fixture.saved)
}

func TestHandleCompileDraftMissingDraftDoesNotCreate(t *testing.T) {
	const nodeID = "node-http-compile-missing"
	fixture := newCompileFixture(t, nodeID)
	defer fixture.db.Close()
	serverMux := http.NewServeMux()
	serverMux.Handle(
		"POST /api/v1/nodes/{id}/draft/compile",
		httpdrafts.NewCompileHandler(fixture.service),
	)
	server := httptest.NewServer(serverMux)
	defer server.Close()

	response, err := server.Client().Post(
		server.URL+"/api/v1/nodes/"+nodeID+"/draft/compile",
		"application/json",
		strings.NewReader(`{}`),
	)
	if err != nil {
		t.Fatalf("missing Draft HTTP request: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("missing Draft status = %d, want %d", response.StatusCode, http.StatusNotFound)
	}
	assertErrorResponse(t, response, "NOT_FOUND")

	var count int
	if err := fixture.db.QueryRow(`SELECT COUNT(*) FROM node_drafts WHERE node_id = ?`, nodeID).Scan(&count); err != nil {
		t.Fatalf("missing Draft row count: %v", err)
	}
	if count != 0 {
		t.Fatalf("missing Draft row count = %d, want 0", count)
	}
}

func TestHandleCompileDraftRealCompileFailureDoesNotWrite(t *testing.T) {
	const nodeID = "node-http-compile-failure"
	fixture := seedCompileFixture(t, nodeID)
	failingDocument := fixture.saved.Document
	failingDocument.RawPatch = controllerdrafts.RawPatch{
		Present: true,
		Value:   json.RawMessage("null"),
	}
	savedFailureInput := controllerdrafts.Draft{
		NodeID:   nodeID,
		Version:  fixture.saved.Version + 1,
		Document: failingDocument,
	}
	savedFailure, err := fixture.drafts.Save(context.Background(), savedFailureInput)
	if err != nil {
		t.Fatalf("seed failing Draft: %v", err)
	}
	defer fixture.db.Close()

	serverMux := http.NewServeMux()
	serverMux.Handle(
		"POST /api/v1/nodes/{id}/draft/compile",
		httpdrafts.NewCompileHandler(fixture.service),
	)
	server := httptest.NewServer(serverMux)
	defer server.Close()
	response, err := server.Client().Post(
		server.URL+"/api/v1/nodes/"+nodeID+"/draft/compile",
		"application/json",
		strings.NewReader(`{}`),
	)
	if err != nil {
		t.Fatalf("failed compile HTTP request: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusInternalServerError {
		t.Fatalf("failed compile status = %d, want %d", response.StatusCode, http.StatusInternalServerError)
	}
	assertErrorResponse(t, response, "INTERNAL_ERROR")

	readBack, err := fixture.drafts.GetOrCreate(context.Background(), nodeID)
	if err != nil {
		t.Fatalf("Draft read after failed compile: %v", err)
	}
	assertCompileDraftUnchanged(t, readBack, savedFailure)

	profileFailureDocument := savedFailure.Document
	profileFailureDocument.RawPatch = compileDocument().RawPatch
	profileFailureDocument.Inbounds[0].ProfileRefs = []ir.ProfileRef{{ProfileID: "missing-profile"}}
	savedProfileFailure, err := fixture.drafts.Save(context.Background(), controllerdrafts.Draft{
		NodeID:   nodeID,
		Version:  savedFailure.Version + 1,
		Document: profileFailureDocument,
	})
	if err != nil {
		t.Fatalf("seed missing-profile Draft: %v", err)
	}
	profileResponse, err := server.Client().Post(
		server.URL+"/api/v1/nodes/"+nodeID+"/draft/compile",
		"application/json",
		strings.NewReader(`{}`),
	)
	if err != nil {
		t.Fatalf("missing-profile compile HTTP request: %v", err)
	}
	defer profileResponse.Body.Close()
	if profileResponse.StatusCode != http.StatusInternalServerError {
		t.Fatalf("missing-profile compile status = %d, want %d", profileResponse.StatusCode, http.StatusInternalServerError)
	}
	assertErrorResponse(t, profileResponse, "INTERNAL_ERROR")
	profileReadBack, err := fixture.drafts.GetOrCreate(context.Background(), nodeID)
	if err != nil {
		t.Fatalf("Draft read after missing-profile compile: %v", err)
	}
	assertCompileDraftUnchanged(t, profileReadBack, savedProfileFailure)
}

type recordingDraftCompiler struct {
	ctx    context.Context
	nodeID string
	result compiler.CompiledNode
	err    error
	calls  int
}

func (r *recordingDraftCompiler) CompilePreview(ctx context.Context, nodeID string) (compiler.CompiledNode, error) {
	r.calls++
	r.ctx = ctx
	r.nodeID = nodeID
	return r.result, r.err
}

type compileFixture struct {
	db      *sql.DB
	path    string
	drafts  *storedrafts.Repository
	service *controllerdrafts.PreviewService
	saved   controllerdrafts.Draft
}

func newCompileFixture(t *testing.T, nodeID string) compileFixture {
	t.Helper()
	db, path := openDraftHTTPDB(t)
	transactor := storecore.NewTransactor(db)
	credentialRepository := storecredentials.NewRepository(db, transactor)
	if _, err := credentialRepository.Create(context.Background(), controllercredentials.SSHCredential{
		ID:              "credential-" + nodeID,
		Name:            "compile-http-credential",
		Kind:            controllercredentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-test-ciphertext"),
	}); err != nil {
		t.Fatalf("credential Create() error = %v", err)
	}
	if _, err := storenodes.NewRepository(db, transactor).Create(context.Background(), controllernodes.Node{
		ID:           nodeID,
		Alias:        "compile-http-node",
		Host:         "127.0.0.1",
		SSHPort:      22,
		CredentialID: "credential-" + nodeID,
	}); err != nil {
		t.Fatalf("node Create() error = %v", err)
	}
	clientRepository := storeclients.NewRepository(db, transactor)
	if _, err := clientRepository.Create(context.Background(), controllerclients.GlobalClient{
		ID:                   "client-http",
		Name:                 "compile-http-client",
		Email:                "display@example.test",
		VLESSUUID:            "11111111-1111-4111-8111-111111111111",
		HY2Auth:              "compile-http-hy2-auth",
		XrayUserStatIdentity: "stats@example.test",
	}); err != nil {
		t.Fatalf("client Create() error = %v", err)
	}
	if _, err := clientRepository.UpsertBinding(context.Background(), controllerclients.NodeClientBinding{
		NodeID:     nodeID,
		ClientID:   "client-http",
		InboundIDs: []string{"in-http"},
		Enabled:    true,
	}); err != nil {
		t.Fatalf("binding UpsertBinding() error = %v", err)
	}
	draftRepository := storedrafts.NewRepository(db, transactor)
	return compileFixture{
		db:     db,
		path:   path,
		drafts: draftRepository,
		service: controllerdrafts.NewPreviewService(
			transactor,
			draftRepository,
			clientRepository,
		),
	}
}

func seedCompileFixture(t *testing.T, nodeID string) compileFixture {
	t.Helper()
	fixture := newCompileFixture(t, nodeID)
	initial, err := fixture.drafts.GetOrCreate(context.Background(), nodeID)
	if err != nil {
		t.Fatalf("initial Draft GetOrCreate() error = %v", err)
	}
	saved, err := fixture.drafts.Save(context.Background(), controllerdrafts.Draft{
		NodeID:   nodeID,
		Version:  initial.Version + 1,
		Document: compileDocument(),
	})
	if err != nil {
		t.Fatalf("Draft Save() error = %v", err)
	}
	fixture.saved = saved
	return fixture
}

func compileDocument() controllerdrafts.Document {
	return controllerdrafts.Document{
		SchemaVersion: controllerdrafts.DocumentSchemaVersion,
		Inbounds: []controllerdrafts.InboundConfig{
			{
				ID:                "in-http",
				Tag:               "in-http",
				Protocol:          ir.ProtocolVLESS,
				Listen:            "127.0.0.1",
				Port:              12001,
				DefaultOutboundID: "out-http",
				ProtocolConfig:    json.RawMessage(`{"decryption":"none"}`),
				Transport:         transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
				Security:          security.SecurityConfig{Kind: security.KindNone},
			},
		},
		Outbounds: []controllerdrafts.OutboundConfig{
			{
				OutboundConfig: ir.OutboundConfig{
					ID:       "out-http",
					Tag:      "out-http",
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

func assertCompileDraftUnchanged(t *testing.T, got, want controllerdrafts.Draft) {
	t.Helper()
	if got.NodeID != want.NodeID || got.Version != want.Version || !got.CreatedAt.Equal(want.CreatedAt) || !got.UpdatedAt.Equal(want.UpdatedAt) || !reflect.DeepEqual(got.Document, want.Document) {
		t.Fatalf("Draft after compile = %#v, want unchanged %#v", got, want)
	}
}
