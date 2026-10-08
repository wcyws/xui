package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/templates"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestInboundCopyPersistsThroughProductionRouter(t *testing.T) {
	_, _, controller, ids := inboundCopyFixture(t)
	router := httpapi.BuildRouter(controller.Services)
	source := patchDraftThroughRouter(t, router, ids[0], draftCompileDocument())
	target := draftCompileDocument()
	target.Inbounds = []drafts.InboundConfig{}
	before := patchDraftThroughRouter(t, router, ids[1], target)
	var copied struct {
		Draft     drafts.Draft      `json:"draft"`
		InboundID string            `json:"inbound_id"`
		Bindings  []json.RawMessage `json:"bindings"`
	}
	copied = bindingRequest[struct {
		Draft     drafts.Draft      `json:"draft"`
		InboundID string            `json:"inbound_id"`
		Bindings  []json.RawMessage `json:"bindings"`
	}](t, router, http.MethodPost, "/api/v1/nodes/"+ids[0]+"/inbounds/draft-compile-inbound/copy", `{"target_node_id":"`+ids[1]+`","tag":"copied","port":15443,"default_outbound_id":"draft-compile-outbound","binding_defaults":{}}`)
	if copied.InboundID != "inbound-1" || copied.Draft.Version != before.Version+1 || len(copied.Bindings) != 0 || copied.Bindings == nil {
		t.Fatalf("copy result mismatch: id=%s version=%d", copied.InboundID, copied.Draft.Version)
	}
	read := bindingRequest[drafts.DraftView](t, router, http.MethodGet, "/api/v1/nodes/"+ids[1]+"/draft", "")
	if read.Draft.Document.Inbounds[0].Tag != "copied" || read.Draft.Document.Inbounds[0].Port != 15443 {
		t.Fatal("copy not persisted")
	}
	original := bindingRequest[drafts.DraftView](t, router, http.MethodGet, "/api/v1/nodes/"+ids[0]+"/draft", "")
	if original.Draft.Version != source.Version {
		t.Fatal("source changed")
	}
}

func inboundCopyFixture(t *testing.T) (Dependencies, *sql.DB, *Controller, []string) {
	t.Helper()
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_, err = controller.Services.CredentialCreator.CreateCredential(ctx, domaincredentials.CreateCredentialInput{Name: "copy-fixture", Type: domaincredentials.CredentialKindPassword, Username: "root", Secret: []byte("public-fixture")})
	if err != nil {
		t.Fatal(err)
	}
	var cred string
	if err := db.QueryRow("SELECT id FROM ssh_credentials WHERE name = 'copy-fixture'").Scan(&cred); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, name := range []string{"source", "target"} {
		node, err := controller.Services.NodeCreator.CreateNode(ctx, domainnodes.CreateNodeInput{Alias: name, Host: name + ".example.test", Port: 22, Credential: cred})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, node.ID)
	}
	return deps, db, controller, ids
}

func TestInboundCopyMembershipRollbackAndReopenCompile(t *testing.T) {
	deps, db, controller, ids := inboundCopyFixture(t)
	router := httpapi.BuildRouter(controller.Services)
	source := draftCompileDocument()
	hy := source.Inbounds[0]
	hy.ID = "hy"
	hy.Tag = "hy"
	hy.Port = 12002
	hy.Protocol = ir.ProtocolHysteria2
	hy.ProtocolConfig = json.RawMessage(`{"version":2}`)
	hy.Transport = transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2, UDPIdleTimeout: 77}}
	hy.Security = security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ALPN: []string{"h3", "h2", "h3"}, Certificates: []security.TLSCertificate{{CertificateFile: "/fixture/cert.pem", KeyFile: "/fixture/key.pem", OCSPStapling: ^uint64(0)}}}}
	source.Inbounds = append(source.Inbounds, hy)
	patchDraftThroughRouter(t, router, ids[0], source)
	target := draftCompileDocument()
	target.Inbounds[0].ID = "inbound-1"
	target.Inbounds[0].Tag = "existing"
	target.Outbounds[0].ID = "target-out"
	target.Outbounds[0].Tag = "target-route"
	target.Inbounds[0].DefaultOutboundID = "target-out"
	patchDraftThroughRouter(t, router, ids[1], target)
	for i, id := range []string{"a-existing-on", "b-existing-off", "c-new-on", "d-new-off"} {
		bindingRequest[clientHTTPResponse](t, router, "POST", "/api/v1/clients", fmt.Sprintf(`{"id":%q,"name":%q,"email":"display@example.test","vless_uuid":"11111111-1111-4111-8111-%012d","hy2_auth":%q,"xray_user_stat_identity":%q}`, id, id, i+1, "auth-"+id, "stat-"+id))
		bindingRequest[bindingHTTPResponse](t, router, "POST", "/api/v1/clients/"+id+"/assign", fmt.Sprintf(`{"node_id":%q,"inbound_ids":["draft-compile-inbound","hy"],"enabled":%t}`, ids[0], i != 0))
	}
	bindingRequest[bindingHTTPResponse](t, router, "POST", "/api/v1/clients/a-existing-on/assign", fmt.Sprintf(`{"node_id":%q,"inbound_ids":["inbound-1","inbound-1"],"enabled":true}`, ids[1]))
	bindingRequest[bindingHTTPResponse](t, router, "POST", "/api/v1/clients/b-existing-off/assign", fmt.Sprintf(`{"node_id":%q,"inbound_ids":["inbound-2","old","inbound-2"],"enabled":false}`, ids[1]))
	read := func(id string) drafts.DraftView {
		return bindingRequest[drafts.DraftView](t, router, "GET", "/api/v1/nodes/"+id+"/draft", "")
	}
	sourceBefore := read(ids[0])
	before := read(ids[1])
	for _, tc := range []struct {
		name, source, inbound, target, outbound, defaults string
		status                                            int
	}{
		{"missing source", "missing-source", "hy", ids[1], "target-out", `{}`, 404},
		{"missing inbound", ids[0], "missing-inbound", ids[1], "target-out", `{}`, 404},
		{"missing target", ids[0], "hy", "missing-target", "target-out", `{}`, 404},
		{"same node", ids[0], "hy", ids[0], "target-out", `{}`, 400},
		{"source outbound is not target outbound", ids[0], "hy", ids[1], "draft-compile-outbound", `{}`, 400},
		{"missing new choice", ids[0], "hy", ids[1], "target-out", `{"c-new-on":true}`, 400},
		{"existing choice forbidden", ids[0], "hy", ids[1], "target-out", `{"a-existing-on":false,"c-new-on":true,"d-new-off":false}`, 400},
		{"unrelated choice forbidden", ids[0], "hy", ids[1], "target-out", `{"c-new-on":true,"unrelated":false}`, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			body := fmt.Sprintf(`{"target_node_id":%q,"tag":"rejected-copy","port":15449,"default_outbound_id":%q,"binding_defaults":%s}`, tc.target, tc.outbound, tc.defaults)
			router.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1/nodes/"+tc.source+"/inbounds/"+tc.inbound+"/copy", strings.NewReader(body)))
			if rec.Code != tc.status || !reflect.DeepEqual(before, read(ids[1])) || !reflect.DeepEqual(sourceBefore, read(ids[0])) {
				t.Fatalf("rejected copy status=%d expected=%d, or persisted state changed", rec.Code, tc.status)
			}
		})
	}
	// A real later binding trigger verifies that the draft and earlier binding
	// have already been written inside this same SQLite transaction.
	trigger := fmt.Sprintf(`CREATE TRIGGER fail_copy_binding BEFORE INSERT ON node_client_bindings WHEN NEW.node_id='%s' AND NEW.client_id='d-new-off' BEGIN
 SELECT CASE WHEN (SELECT draft_version FROM node_drafts WHERE node_id=NEW.node_id)<>%d THEN RAISE(ABORT,'draft_not_written') END;
 SELECT CASE WHEN (SELECT instr(inbound_ids,'inbound-3') FROM node_client_bindings WHERE node_id=NEW.node_id AND client_id='a-existing-on')=0 THEN RAISE(ABORT,'earlier_binding_not_written') END;
 SELECT RAISE(ABORT,'copy_late_binding_failure'); END`, ids[1], before.Draft.Version+1)
	if _, err := db.Exec(trigger); err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(`{"target_node_id":%q,"tag":"copy-vless","port":15443,"default_outbound_id":"target-out","binding_defaults":{"c-new-on":true,"d-new-off":false}}`, ids[1])
	// Direct public service keeps the SQLite cause; HTTP below proves common mapping.
	_, err := controller.Services.InboundCopier.CopyInbound(context.Background(), ids[0], "draft-compile-inbound", ids[1], copyInputForTest())
	if err == nil || !strings.Contains(err.Error(), "copy_late_binding_failure") {
		t.Fatalf("did not reach real late failure: %v", err)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1/nodes/"+ids[0]+"/inbounds/draft-compile-inbound/copy", strings.NewReader(body)))
	if rec.Code != 500 {
		t.Fatalf("late failure status=%d", rec.Code)
	}
	if !reflect.DeepEqual(before, read(ids[1])) || !reflect.DeepEqual(sourceBefore, read(ids[0])) {
		t.Fatal("late failure did not roll back draft and bindings")
	}
	if _, err := db.Exec("DROP TRIGGER fail_copy_binding"); err != nil {
		t.Fatal(err)
	}
	type response struct {
		Draft     drafts.Draft          `json:"draft"`
		InboundID string                `json:"inbound_id"`
		Bindings  []bindingHTTPResponse `json:"bindings"`
	}
	v := bindingRequest[response](t, router, "POST", "/api/v1/nodes/"+ids[0]+"/inbounds/draft-compile-inbound/copy", body)
	if v.InboundID != "inbound-3" {
		t.Fatal("ID did not avoid dangling references")
	}
	if len(v.Bindings) != 4 || !reflect.DeepEqual(v.Bindings[0].InboundIDs, []string{"inbound-1", "inbound-1", "inbound-3"}) || !v.Bindings[0].Enabled || !reflect.DeepEqual(v.Bindings[1].InboundIDs, []string{"inbound-2", "old", "inbound-2", "inbound-3"}) || v.Bindings[1].Enabled || !v.Bindings[2].Enabled || v.Bindings[3].Enabled {
		t.Fatal("member merge or explicit enabled mismatch")
	}
	if !v.Bindings[0].CreatedAt.Equal(before.NodeClients[0].Binding.CreatedAt) {
		t.Fatal("existing creation time changed")
	}
	body = fmt.Sprintf(`{"target_node_id":%q,"tag":"copy-hy","port":15444,"default_outbound_id":"target-out","binding_defaults":{}}`, ids[1])
	h := bindingRequest[response](t, router, "POST", "/api/v1/nodes/"+ids[0]+"/inbounds/hy/copy", body)
	if h.InboundID != "inbound-4" || h.Draft.Document.Inbounds[2].Security.TLS.Certificates[0].OCSPStapling != ^uint64(0) {
		t.Fatal("HY2 typed copy mismatch")
	}
	saved := read(ids[1])
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1/nodes/"+ids[0]+"/inbounds/hy/copy", strings.NewReader(body)))
	if rec.Code != 409 || !reflect.DeepEqual(saved, read(ids[1])) {
		t.Fatal("conflict wrote target")
	}
	if !reflect.DeepEqual(sourceBefore, read(ids[0])) {
		t.Fatal("source changed")
	}
	var seq int
	var name, path string
	if err := db.QueryRow("PRAGMA database_list").Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenControllerDB(context.Background(), ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	deps.DB = reopened
	controller, err = BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	router = httpapi.BuildRouter(controller.Services)
	if !reflect.DeepEqual(saved, read(ids[1])) {
		t.Fatal("reopen lost persisted state")
	}
	status, compiled, apiErr := postDraftCompileThroughRouter(t, router, ids[1])
	if status != 200 || apiErr != nil {
		t.Fatalf("compile: %d %v", status, apiErr)
	}
	for _, b := range compiled.InboundBindings {
		if b.InboundID == "inbound-3" || b.InboundID == "inbound-4" {
			if !reflect.DeepEqual(b.ClientIDs, []string{"a-existing-on", "c-new-on"}) {
				t.Fatal("compile membership mismatch")
			}
		}
	}
	for _, identity := range compiled.ClientIdentities {
		if identity.CoreEmail != "stat-"+identity.ClientID {
			t.Fatal("stat identity not preserved")
		}
	}
	var final map[string]any
	if err := json.Unmarshal(compiled.JSON, &final); err != nil {
		t.Fatal(err)
	}
	for _, entry := range final["inbounds"].([]any) {
		row := entry.(map[string]any)
		tag := row["tag"]
		if tag != "copy-vless" && tag != "copy-hy" {
			continue
		}
		users := row["settings"].(map[string]any)["clients"].([]any)
		if len(users) != 2 {
			t.Fatal("disabled projected")
		}
		for i, id := range []string{"a-existing-on", "c-new-on"} {
			user := users[i].(map[string]any)
			if user["email"] != "stat-"+id {
				t.Fatal("wrong identity")
			}
			if tag == "copy-hy" && user["auth"] != "auth-"+id {
				t.Fatal("wrong HY2 credential")
			}
		}
	}

}

func copyInputForTest() templates.CopyInput {
	return templates.CopyInput{Tag: "copy-vless", Port: 15443, DefaultOutboundID: "target-out", BindingDefaults: map[string]bool{"c-new-on": true, "d-new-off": false}}
}
