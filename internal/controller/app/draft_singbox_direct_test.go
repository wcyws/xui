package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	draftapi "github.com/wcyws/xui/internal/controller/httpapi/drafts"
	"github.com/wcyws/xui/internal/controller/nodes"
)

// Use the production router/SQLite providers, just as the WS and RAW TLS
// proofs do. The optional proof directory keeps the actual compiler bytes and
// HTTP results for the fixed official checker and the isolated domain request.
func TestBuildControllerSingBoxDirectDomainStrategy(t *testing.T) {
	ctx := context.Background()
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(err)
	router := httpapi.BuildRouter(controller.Services)
	credential, err := controller.Services.CredentialCreator.CreateCredential(ctx, credentials.CreateCredentialInput{
		Name: "direct-dns-2294-proof", Type: credentials.CredentialKindPassword, Username: "proof", Secret: []byte("synthetic-direct-only"),
	})
	must(err)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	must(err)
	sshPort := listener.Addr().(*net.TCPAddr).Port
	must(listener.Close())
	node, err := controller.Services.NodeCreator.CreateNode(ctx, nodes.CreateNodeInput{
		Alias: "direct-dns-2294-proof", Host: "127.0.0.1", Port: sshPort, Credential: credential.ID,
	})
	must(err)
	const (
		apiAddress = "127.0.0.1:38442"
		rawPatch   = `{"inbounds":[{"id":"inbound-1","tag":"w2294-in","protocol":"vless","port":38441,"protocol_config":{"decryption":"none"},"transport":{"Kind":"raw","Raw":{}},"security":{"Kind":"none"},"listen":"127.0.0.1","default_outbound_id":"outbound-1"}],"outbounds":[{"id":"outbound-1","tag":"w2294-direct","protocol":"freedom","freedom":{}}]}`
		memberA    = "w2294-member-a"
		uuidA      = "4b1b21ae-d523-4839-ab46-be8271252294"
		memberB    = "w2294-member-b"
		uuidB      = "ec4e635c-8b3a-4a47-ae6c-5bafc8692294"
		field      = "outbounds[0].freedom.domain_strategy"
	)
	proofDir := os.Getenv("XUI_DIRECT_PROOF_DIR")
	formDir := os.Getenv("XUI_DIRECT_FORM_DIR")
	write := func(name string, body []byte) {
		t.Helper()
		if proofDir != "" {
			must(os.WriteFile(filepath.Join(proofDir, name), body, 0600))
		}
	}
	record := func(name string, data any) {
		t.Helper()
		body, err := json.Marshal(data)
		must(err)
		write(name, body)
	}
	patch := func(name string, body []byte) drafts.Draft {
		t.Helper()
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodPatch, "/api/v1/nodes/"+node.ID+"/draft", bytes.NewReader(body)))
		write(name+"-patch.json", body)
		write(name+"-save-response.json", response.Body.Bytes())
		var envelope struct {
			OK   bool         `json:"ok"`
			Data drafts.Draft `json:"data"`
		}
		must(json.Unmarshal(response.Body.Bytes(), &envelope))
		if response.Code != http.StatusOK || !envelope.OK {
			t.Fatalf("%s PATCH %d: %s", name, response.Code, response.Body.String())
		}
		return envelope.Data
	}
	strategyPatch := func(name, strategy string, explicit bool, fromForm bool) []byte {
		t.Helper()
		if formDir != "" && fromForm {
			data, err := os.ReadFile(filepath.Join(formDir, "form-"+name+"-patch.json"))
			must(err)
			return data
		}
		if !explicit {
			return []byte(rawPatch)
		}
		return []byte(strings.Replace(rawPatch, `"freedom":{}`, fmt.Sprintf(`"freedom":{"domain_strategy":%q}`, strategy), 1))
	}
	patch("core", []byte(`{"core":{"core_type":"sing-box","target_version":"1.14.4","api_address":"`+apiAddress+`"}}`))
	base := patch("unset", strategyPatch("unset", "", false, true))
	for _, member := range []clients.GlobalClient{
		{ID: memberA, Name: "original A", Email: "a@example.test", VLESSUUID: uuidA, HY2Auth: "synthetic-a", XrayUserStatIdentity: "w2294-stat-a"},
		{ID: memberB, Name: "original B", Email: "b@example.test", VLESSUUID: uuidB, HY2Auth: "synthetic-b", XrayUserStatIdentity: "w2294-stat-b"},
	} {
		_, err := controller.Services.ClientCreator.CreateClient(ctx, member)
		must(err)
		_, err = controller.Services.ClientAssigner.AssignClientToNode(ctx, clients.NodeClientBinding{
			NodeID: node.ID, ClientID: member.ID, InboundIDs: []string{"inbound-1"}, Enabled: true,
		})
		must(err)
	}
	read := func(name string, saved drafts.Draft) drafts.DraftView {
		t.Helper()
		status, got, apiErr := getDraftThroughRouter(t, router, node.ID)
		if status != http.StatusOK || apiErr != nil || !reflect.DeepEqual(got.Draft, saved) || got.Draft.LastAppliedRevision != "" {
			t.Fatalf("%s saved/GET %d: %#v %#v", name, status, got.Draft, apiErr)
		}
		record(name+"-draft-view.json", got)
		return got
	}
	baseView := read("unset", base)
	if len(baseView.NodeClients) != 2 {
		t.Fatalf("missing original bindings: %#v", baseView.NodeClients)
	}
	checkRead := func(name, strategy string, saved drafts.Draft) {
		t.Helper()
		got := read(name, saved)
		want := base.Document
		want.Outbounds = append([]drafts.OutboundConfig(nil), want.Outbounds...)
		want.Outbounds[0].Freedom.DomainStrategy = strategy
		if !reflect.DeepEqual(got.Draft.Document, want) || !reflect.DeepEqual(got.NodeClients, baseView.NodeClients) {
			t.Fatalf("%s: expected only domain_strategy %q to change, got %#v", name, strategy, got.Draft.Document)
		}
	}
	compile := func(name string) draftapi.CompileDraftResponse {
		t.Helper()
		status, got, apiErr := postDraftCompileThroughRouter(t, router, node.ID)
		record(name+"-compile-result.json", map[string]any{"status": status, "data": got, "error": apiErr})
		if status != http.StatusOK || apiErr != nil || got.CoreType != "sing-box" || got.TargetVersion != "1.14.4" || !got.Validation.Valid {
			t.Fatalf("%s Compile: %d %#v", name, status, apiErr)
		}
		native, err := controller.Services.DraftCompiler.CompilePreview(ctx, node.ID)
		must(err)
		if !bytes.Equal(got.JSON, native.JSON) {
			t.Fatal("HTTP preview differs from the production compiler bytes")
		}
		write(name+"-compiled.json", native.JSON)
		return got
	}
	validate := func(name string, valid bool) {
		t.Helper()
		status, report, apiErr := postDraftValidateThroughRouter(t, router, node.ID)
		record(name+"-validate-result.json", map[string]any{"status": status, "data": report, "error": apiErr})
		if valid {
			if status == http.StatusOK && apiErr == nil && report.Valid {
				return
			}
			// The production checker intentionally returns unavailable when the
			// official center binary is absent in an ordinary checkout. The
			// isolated proof invocation requires the actual fixed checker.
			if os.Getenv("XUI_DIRECT_REQUIRE_CHECKER") == "" && status == http.StatusServiceUnavailable && apiErr != nil && apiErr.Code == common.APIUnavailable && strings.Contains(apiErr.Message, "official sing-box 1.14.4 checker is unavailable") {
				return
			}
		} else if status == http.StatusOK && apiErr == nil && !report.Valid && len(report.Findings) == 1 && report.Findings[0].Path == field {
			return
		}
		t.Fatalf("%s Validate: %d %#v %#v", name, status, report, apiErr)
	}
	unset := compile("unset")
	const oldNative = `{"experimental":{"clash_api":{"external_controller":"127.0.0.1:38442"}},"inbounds":[{"listen":"127.0.0.1","listen_port":38441,"tag":"w2294-in","type":"vless","users":[{"name":"w2294-stat-a","uuid":"4b1b21ae-d523-4839-ab46-be8271252294"},{"name":"w2294-stat-b","uuid":"ec4e635c-8b3a-4a47-ae6c-5bafc8692294"}]}],"outbounds":[{"tag":"w2294-direct","type":"direct"}],"route":{"final":"w2294-direct"}}`
	if string(unset.JSON) != oldNative {
		t.Fatalf("unset native changed: %s", unset.JSON)
	}
	validate("unset", true)
	for _, strategy := range []string{"ipv4_only", "ipv6_only", "prefer_ipv4", "prefer_ipv6"} {
		saved := patch(strategy, strategyPatch(strategy, strategy, true, true))
		checkRead(strategy, strategy, saved)
		got := compile(strategy)
		var want map[string]any
		must(json.Unmarshal([]byte(oldNative), &want))
		want["dns"] = map[string]any{"servers": []any{map[string]any{"type": "local", "tag": "local"}}}
		want["outbounds"].([]any)[0].(map[string]any)["domain_resolver"] = map[string]any{"server": "local", "strategy": strategy}
		if !reflect.DeepEqual(got.Config, want) || !reflect.DeepEqual(got.ClientIdentities, unset.ClientIdentities) ||
			!reflect.DeepEqual(got.InboundBindings, unset.InboundBindings) || !reflect.DeepEqual(got.OutboundIdentities, unset.OutboundIdentities) ||
			!reflect.DeepEqual(got.Trace, unset.Trace) {
			t.Fatalf("%s expected only native local DNS and direct resolver, got %s", strategy, got.JSON)
		}
		validate(strategy, true)
		checkRead(strategy+"-after", strategy, saved)
		t.Logf("Save/GET/Compile/Validate %q: exact local DNS and direct resolver; bindings unchanged", strategy)
	}
	push := httptest.NewRecorder()
	router.ServeHTTP(push, httptest.NewRequest(http.MethodPost, "/api/v1/nodes/"+node.ID+"/push", strings.NewReader(`{}`)))
	write("push-response.json", push.Body.Bytes())
	if push.Code != http.StatusServiceUnavailable || !strings.Contains(push.Body.String(), "sing-box 业务下发暂不可用") {
		t.Fatalf("sing-box Push changed: %d %s", push.Code, push.Body.String())
	}
	for _, name := range []string{"cleared", "explicit-empty"} {
		saved := patch(name, strategyPatch(name, "", name == "explicit-empty", name == "cleared"))
		checkRead(name, "", saved)
		if got := compile(name); !bytes.Equal(got.JSON, unset.JSON) {
			t.Fatalf("%s changed the original native bytes: %s", name, got.JSON)
		}
		validate(name, true)
	}
	for _, bad := range []struct{ name, value string }{
		{"old-use-ipv4", "UseIPv4"}, {"old-force-ipv4", "ForceIPv4"}, {"old-asis", "AsIs"},
		{"unknown", "future_family"}, {"whitespace", "prefer_ipv6 "}, {"case", "IPv4_only"},
	} {
		saved := patch(bad.name, strategyPatch(bad.name, bad.value, true, false))
		checkRead(bad.name, bad.value, saved)
		validate(bad.name, false)
		status, _, apiErr := postDraftCompileThroughRouter(t, router, node.ID)
		record(bad.name+"-compile-result.json", map[string]any{"status": status, "error": apiErr})
		if status != http.StatusBadRequest || apiErr == nil || apiErr.Code != common.APIInvalidArgument || !strings.Contains(apiErr.Message, field) {
			t.Fatalf("%q Compile: %d %#v, want the original field error", bad.value, status, apiErr)
		}
		checkRead(bad.name+"-after", bad.value, saved)
		t.Logf("unsupported %q: preserved in Save/GET, Compile HTTP400 and Validate field %s", bad.value, field)
	}
	// Explicitly select the Xray core in this synthetic draft: the Xray value
	// continues through its own existing compiler, without a cross-core mapping.
	patch("xray-core", []byte(`{"core":{"core_type":"xray","target_version":"26.7.28","api_address":"`+apiAddress+`"}}`))
	xray := patch("xray", strategyPatch("xray", "UseIPv4", true, false))
	if read("xray", xray).Draft.Document.Outbounds[0].Freedom.DomainStrategy != "UseIPv4" {
		t.Fatal("Xray strategy did not survive Save/GET")
	}
	status, got, apiErr := postDraftCompileThroughRouter(t, router, node.ID)
	record("xray-compile-result.json", map[string]any{"status": status, "data": got, "error": apiErr})
	if status != http.StatusOK || apiErr != nil || got.CoreType != "xray" || !got.Validation.Valid {
		t.Fatalf("Xray Compile: %d %#v", status, apiErr)
	}
	if out := got.Config["outbounds"].([]any)[0].(map[string]any); out["protocol"] != "freedom" || out["settings"].(map[string]any)["domainStrategy"] != "UseIPv4" {
		t.Fatalf("Xray native freedom changed: %s", got.JSON)
	}
	for _, table := range []string{"node_revisions", "tasks"} {
		var count int
		must(db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count))
		if count != 0 {
			t.Fatalf("%s unexpectedly created %d rows", table, count)
		}
	}
	t.Log("unset/clear/empty native unchanged, Xray UseIPv4 unchanged, Push503, no revision/Task")
}
