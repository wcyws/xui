package app

import (
	"context"

	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	domaindrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestClientBindingWorkspacePersistsThroughProductionRouter(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_, err = controller.Services.CredentialCreator.CreateCredential(ctx, domaincredentials.CreateCredentialInput{
		Name: "binding-fixture", Type: domaincredentials.CredentialKindPassword, Username: "root", Secret: []byte("fixture-secret"),
	})
	if err != nil {
		t.Fatal(err)
	}
	var credentialID string
	if err := db.QueryRowContext(ctx, "SELECT id FROM ssh_credentials WHERE name = ?", "binding-fixture").Scan(&credentialID); err != nil {
		t.Fatal(err)
	}
	node, err := controller.Services.NodeCreator.CreateNode(ctx, domainnodes.CreateNodeInput{
		Alias: "binding-node", Host: "127.0.0.1", Port: 22, Credential: credentialID,
	})
	if err != nil {
		t.Fatal(err)
	}
	router := httpapi.BuildRouter(controller.Services)
	created := bindingRequest[clientHTTPResponse](t, router, http.MethodPost, "/api/v1/clients", `{"id":"workspace-client","name":"Workspace client","email":"display@example.test","vless_uuid":"11111111-1111-4111-8111-111111111111","hy2_auth":"workspace-hy2-auth","xray_user_stat_identity":"workspace-stat"}`)
	if created.ID != "workspace-client" || created.XrayUserStatIdentity != "workspace-stat" {
		t.Fatalf("created identity = %#v", created)
	}
	persisted := bindingRequest[bindingHTTPResponse](t, router, http.MethodPost, "/api/v1/clients/workspace-client/assign", `{"node_id":"`+node.ID+`","inbound_ids":[],"enabled":false}`)
	if persisted.NodeID != node.ID || persisted.ClientID != created.ID || persisted.Enabled || !reflect.DeepEqual(persisted.InboundIDs, []string{}) || persisted.CreatedAt.IsZero() || !persisted.CreatedAt.Equal(persisted.UpdatedAt) {
		t.Fatalf("complete persisted binding = %#v", persisted)
	}

	node2, err := controller.Services.NodeCreator.CreateNode(ctx, domainnodes.CreateNodeInput{Alias: "binding-node-2", Host: "127.0.0.2", Port: 22, Credential: credentialID})
	if err != nil {
		t.Fatal(err)
	}
	document1 := draftCompileDocument()
	document2 := draftCompileDocument()
	document2.Inbounds[0].ID = "hy2-inbound"
	document2.Inbounds[0].Tag = "hy2-inbound"
	document2.Inbounds[0].Protocol = ir.ProtocolHysteria2
	document2.Inbounds[0].ProtocolConfig = json.RawMessage(`{"version":2}`)
	document2.Inbounds[0].Transport = transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2, UDPIdleTimeout: 77}}
	document2.Inbounds[0].Security = security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ServerName: "binding.example.test"}}
	patchDraftThroughRouter(t, router, node.ID, document1)
	patchDraftThroughRouter(t, router, node2.ID, document2)
	read := func(nodeID string) domaindrafts.DraftView {
		return bindingRequest[domaindrafts.DraftView](t, router, http.MethodGet, "/api/v1/nodes/"+nodeID+"/draft", "")
	}
	before1, before2 := read(node.ID).Draft, read(node2.ID).Draft
	assign := func(nodeID, ids string, enabled bool) bindingHTTPResponse {
		return bindingRequest[bindingHTTPResponse](t, router, http.MethodPost, "/api/v1/clients/workspace-client/assign", `{"node_id":"`+nodeID+`","inbound_ids":`+ids+`,"enabled":`+map[bool]string{true: "true", false: "false"}[enabled]+`}`)
	}
	assertBinding := func(nodeID string, want bindingHTTPResponse) {
		t.Helper()
		view := read(nodeID)
		if len(view.NodeClients) != 1 || !reflect.DeepEqual(view.NodeClients[0].Binding, want.domain()) || view.NodeClients[0].XrayUserStatIdentity != "workspace-stat" {
			t.Fatalf("GET binding = %#v; want %#v", view.NodeClients, want)
		}
	}
	assertBinding(node.ID, persisted)
	first := assign(node.ID, `["draft-compile-inbound"]`, true)
	second := assign(node2.ID, `["hy2-inbound"]`, true)
	if !first.CreatedAt.Equal(persisted.CreatedAt) || !first.UpdatedAt.After(persisted.UpdatedAt) {
		t.Fatalf("provider update time = %#v, prior=%#v", first, persisted)
	}
	assertBinding(node.ID, first)
	assertBinding(node2.ID, second)
	for _, target := range []struct{ id, tag, key, credential, protocol string }{
		{node.ID, "draft-compile-inbound", "id", "11111111-1111-4111-8111-111111111111", "vless"},
		{node2.ID, "hy2-inbound", "auth", "workspace-hy2-auth", "hysteria"},
	} {
		status, compiled, apiErr := postDraftCompileThroughRouter(t, router, target.id)
		if status != 200 || apiErr != nil {
			t.Fatalf("compile %s: %d/%#v", target.id, status, apiErr)
		}
		if len(compiled.ClientIdentities) != 1 || compiled.ClientIdentities[0].ClientID != created.ID || compiled.ClientIdentities[0].CoreEmail != "workspace-stat" || len(compiled.InboundBindings) != 1 || compiled.InboundBindings[0].InboundID != target.tag || compiled.InboundBindings[0].Protocol != target.protocol || !reflect.DeepEqual(compiled.InboundBindings[0].ClientIDs, []string{created.ID}) {
			t.Fatalf("compiled identities/members = %#v / %#v", compiled.ClientIdentities, compiled.InboundBindings)
		}
		var root map[string]any
		if err := json.Unmarshal(compiled.JSON, &root); err != nil {
			t.Fatal(err)
		}
		var member map[string]any
		for _, raw := range root["inbounds"].([]any) {
			inbound := raw.(map[string]any)
			if inbound["tag"] == target.tag {
				member = inbound["settings"].(map[string]any)["clients"].([]any)[0].(map[string]any)
			}
		}
		if member[target.key] != target.credential || member["email"] != "workspace-stat" {
			t.Fatalf("final compiler member=%#v", member)
		}
	}
	disabled := assign(node.ID, `[]`, false)
	assertBinding(node.ID, disabled)
	assertBinding(node2.ID, second)
	for _, input := range []struct {
		ids     string
		enabled bool
	}{{`["draft-compile-inbound"]`, false}, {`[]`, true}} {
		empty := assign(node.ID, input.ids, input.enabled)
		status, compiled, apiErr := postDraftCompileThroughRouter(t, router, node.ID)
		if status != 200 || apiErr != nil || len(compiled.ClientIdentities) != 0 || len(compiled.InboundBindings[0].ClientIDs) != 0 {
			t.Fatalf("empty/disabled compile: %d/%#v/%#v", status, apiErr, compiled.ClientIdentities)
		}
		assertBinding(node.ID, empty)
	}
	assign(node.ID, `["unknown-inbound"]`, true)
	if _, err := controller.Services.DraftCompiler.CompilePreview(ctx, node.ID); err == nil {
		t.Fatal("enabled unknown inbound compiled")
	} else if code, _ := derrors.CodeOf(err); code != domaindrafts.CodePreviewInvalid {
		t.Fatalf("unknown inbound code=%s error=%v", code, err)
	}

	if status, _, apiErr := postDraftCompileThroughRouter(t, router, node.ID); status != 500 || apiErr == nil || apiErr.Code != common.APIInternalError {
		t.Fatalf("unknown inbound HTTP result=%d/%#v", status, apiErr)
	}
	final := assign(node.ID, `["draft-compile-inbound"]`, false)
	for _, failure := range []struct{ path, body string }{
		{"/api/v1/clients/workspace-client/assign", `{"node_id":"missing-node","inbound_ids":[],"enabled":true}`},
		{"/api/v1/clients/missing-client/assign", `{"node_id":"` + node.ID + `","inbound_ids":[],"enabled":true}`},
	} {
		assertBindingHTTPError(t, router, http.MethodPost, failure.path, failure.body, 404, "NOT_FOUND")
	}
	assertBindingHTTPError(t, router, http.MethodPost, "/api/v1/clients", `{"id":"workspace-client","name":"other","email":"other@test","vless_uuid":"other-uuid","hy2_auth":"other-auth","xray_user_stat_identity":"other-stat"}`, 409, "CONFLICT")
	assertBindingHTTPError(t, router, http.MethodGet, "/api/v1/clients/missing-client", "", 404, "NOT_FOUND")
	// Existing Create remains permissive about unknown fields.
	bindingRequest[clientHTTPResponse](t, router, http.MethodPost, "/api/v1/clients", `{"id":"wide-create","name":"Wide","email":"wide@test","vless_uuid":"wide-uuid","hy2_auth":"wide-auth","xray_user_stat_identity":"wide-stat","unknown":null}`)
	if got := bindingRequest[clientHTTPResponse](t, router, http.MethodGet, "/api/v1/clients/workspace-client", ""); !reflect.DeepEqual(got, created) {
		t.Fatalf("identity changed: %#v", got)
	}
	if !reflect.DeepEqual(read(node.ID).Draft, before1) || !reflect.DeepEqual(read(node2.ID).Draft, before2) {
		t.Fatal("binding/compile changed Draft/version/applied/time")
	}
	for _, table := range []string{"node_quota_policies", "client_quota_policies", "client_contribution_watermarks", "client_traffic_usage", "tasks", "node_revisions"} {
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("unexpected side effect: %s has %d rows", table, count)
		}
	}
	var index int
	var name, path string
	if err := db.QueryRow("PRAGMA database_list").Scan(&index, &name, &path); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	assertBindingHTTPError(t, router, http.MethodPost, "/api/v1/clients/workspace-client/assign", `{"node_id":"`+node.ID+`","inbound_ids":[],"enabled":true}`, 500, "INTERNAL_ERROR")
	reopened, err := OpenControllerDB(ctx, ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	deps.DB = reopened
	restarted, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	router = httpapi.BuildRouter(restarted.Services)
	assertBinding(node.ID, final)
	assertBinding(node2.ID, second)
	if got := bindingRequest[clientHTTPResponse](t, router, http.MethodGet, "/api/v1/clients/workspace-client", ""); !reflect.DeepEqual(got, created) {
		t.Fatalf("reopened identity=%#v", got)
	}
	if !reflect.DeepEqual(read(node.ID).Draft, before1) || !reflect.DeepEqual(read(node2.ID).Draft, before2) {
		t.Fatal("reopen changed Draft")
	}
	t.Log("HTTP-created identity, independent two-node VLESS/HY2 compiler consumption, false/[], provider readback timestamps, error atomicity, no policy/ledger/Task/revision/Draft side effects, and same-DB reopen passed")

}

type bindingHTTPResponse struct {
	NodeID     string    `json:"node_id"`
	ClientID   string    `json:"client_id"`
	InboundIDs []string  `json:"inbound_ids"`
	Enabled    bool      `json:"enabled"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (b bindingHTTPResponse) domain() domainclients.NodeClientBinding {
	return domainclients.NodeClientBinding{NodeID: b.NodeID, ClientID: b.ClientID, InboundIDs: b.InboundIDs, Enabled: b.Enabled, CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt}
}

func bindingRequest[T any](t *testing.T, router http.Handler, method, path, body string) T {
	t.Helper()
	r := httptest.NewRecorder()
	router.ServeHTTP(r, httptest.NewRequest(method, path, strings.NewReader(body)))
	if r.Code != http.StatusOK {
		t.Fatalf("%s %s: status=%d body=%s", method, path, r.Code, r.Body.String())
	}
	if method == http.MethodPost && strings.HasSuffix(path, "/assign") {
		var wire struct {
			Data map[string]json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(r.Body.Bytes(), &wire); err != nil {
			t.Fatal(err)
		}
		if len(wire.Data) != 6 {
			t.Fatalf("Binding response fields=%v", wire.Data)
		}
		for _, key := range []string{"node_id", "client_id", "inbound_ids", "enabled", "created_at", "updated_at"} {
			if _, ok := wire.Data[key]; !ok {
				t.Fatalf("missing response field %s", key)
			}
		}
	}
	var envelope struct {
		OK   bool `json:"ok"`
		Data T    `json:"data"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if !envelope.OK {
		t.Fatalf("%s %s: %s", method, path, r.Body.String())
	}
	return envelope.Data
}

func assertBindingHTTPError(t *testing.T, router http.Handler, method, path, body string, status int, code string) {
	t.Helper()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(method, path, strings.NewReader(body)).WithContext(common.WithRequestID(context.Background(), "req-workspace"))
	router.ServeHTTP(w, r)
	var envelope struct {
		OK        bool            `json:"ok"`
		RequestID string          `json:"request_id"`
		Error     common.APIError `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if w.Code != status || envelope.OK || string(envelope.Error.Code) != code || envelope.RequestID != "req-workspace" {
		t.Fatalf("%s %s failure=%d %s", method, path, w.Code, w.Body.String())
	}
}
