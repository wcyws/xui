package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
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

// Exercise the normal saved typed Draft through actual HTTP and SQLite. The
// optional proof files retain the HTTP native JSON token for a local official
// sing-box connection, not a reconstructed version of the server config.
func TestBuildControllerSingBoxDirectSourceIP(t *testing.T) {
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
	server := httptest.NewServer(httpapi.BuildRouter(controller.Services))
	defer server.Close()
	credential, err := controller.Services.CredentialCreator.CreateCredential(ctx, credentials.CreateCredentialInput{
		Name: "w2295-source-proof", Type: credentials.CredentialKindPassword, Username: "source-proof", Secret: []byte("synthetic-2295"),
	})
	must(err)
	node, err := controller.Services.NodeCreator.CreateNode(ctx, nodes.CreateNodeInput{
		Alias: "w2295-source-proof", Host: "127.0.0.1", Port: 39497, Credential: credential.ID,
	})
	must(err)
	const (
		apiAddress = "127.0.0.1:39496"
		rawPatch   = `{"inbounds":[{"id":"inbound-1","tag":"w2295-src-in","protocol":"vless","port":39495,"protocol_config":{"decryption":"none"},"transport":{"Kind":"raw","Raw":{}},"security":{"Kind":"none"},"listen":"127.0.0.1","default_outbound_id":"outbound-1"}],"outbounds":[{"id":"outbound-1","tag":"w2295-src-direct","protocol":"freedom","freedom":{}}]}`
		source4    = "192.0.2.53"
		source6    = "2001:0DB8:2295:7:0:0:0:53"
		missing4   = "192.0.2.207"
		field      = "outbounds[0].send_through"
	)
	proofDir, formDir := os.Getenv("XUI_SOURCE_BIND_PROOF_DIR"), os.Getenv("XUI_SOURCE_BIND_FORM_DIR")
	write := func(name string, body []byte) {
		t.Helper()
		if proofDir != "" {
			must(os.WriteFile(filepath.Join(proofDir, name), body, 0600))
		}
	}
	type envelope struct {
		OK    bool             `json:"ok"`
		Data  json.RawMessage  `json:"data"`
		Error *common.APIError `json:"error"`
	}
	request := func(name, method, path string, body []byte) (int, envelope) {
		t.Helper()
		req, err := http.NewRequest(method, server.URL+"/api/v1/nodes/"+node.ID+path, bytes.NewReader(body))
		must(err)
		req.Header.Set("Content-Type", "application/json")
		response, err := server.Client().Do(req)
		must(err)
		defer response.Body.Close()
		data, err := io.ReadAll(response.Body)
		must(err)
		write(name+"-response.json", data)
		var got envelope
		must(json.Unmarshal(data, &got))
		return response.StatusCode, got
	}
	patch := func(name string, body []byte) drafts.Draft {
		t.Helper()
		write(name+"-patch.json", body)
		status, got := request(name+"-save", http.MethodPatch, "/draft", body)
		if status != http.StatusOK || !got.OK {
			t.Fatalf("%s PATCH %d: %#v", name, status, got.Error)
		}
		var saved drafts.Draft
		must(json.Unmarshal(got.Data, &saved))
		return saved
	}
	sourcePatch := func(name, source, strategy string, explicit, fromForm bool) []byte {
		t.Helper()
		if formDir != "" && fromForm {
			data, err := os.ReadFile(filepath.Join(formDir, "form-"+name+"-patch.json"))
			must(err)
			return data
		}
		var doc map[string]any
		must(json.Unmarshal([]byte(rawPatch), &doc))
		out := doc["outbounds"].([]any)[0].(map[string]any)
		if explicit {
			out["send_through"] = source
		}
		if strategy != "" {
			out["freedom"] = map[string]any{"domain_strategy": strategy}
		}
		body, err := json.Marshal(doc)
		must(err)
		return body
	}
	patch("core", []byte(`{"core":{"core_type":"sing-box","target_version":"1.14.4","api_address":"`+apiAddress+`"}}`))
	savedBase := patch("unset", sourcePatch("unset", "", "", false, true))
	for _, member := range []clients.GlobalClient{
		{ID: "w2295-src-a", Name: "source A", Email: "source-a@example.test", VLESSUUID: "3bee8a8e-9cfc-437b-a7d1-9bda00002295", HY2Auth: "synthetic-2295-a", XrayUserStatIdentity: "w2295-src-stat-a"},
		{ID: "w2295-src-b", Name: "source B", Email: "source-b@example.test", VLESSUUID: "752ced2f-e564-4d4a-bbc1-0229500000b2", HY2Auth: "synthetic-2295-b", XrayUserStatIdentity: "w2295-src-stat-b"},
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
		status, got := request(name+"-get", http.MethodGet, "/draft", nil)
		var view drafts.DraftView
		must(json.Unmarshal(got.Data, &view))
		if status != http.StatusOK || !got.OK || !reflect.DeepEqual(view.Draft, saved) || view.Draft.LastAppliedRevision != "" {
			t.Fatalf("%s Save/GET: %d %#v %#v", name, status, got.Error, view.Draft)
		}
		return view
	}
	base := read("unset", savedBase)
	if len(base.NodeClients) != 2 {
		t.Fatal("original bindings missing")
	}
	checkRead := func(name, source, strategy string, saved drafts.Draft) {
		t.Helper()
		view := read(name, saved)
		want := base.Draft.Document
		want.Outbounds = append([]drafts.OutboundConfig(nil), want.Outbounds...)
		want.Outbounds[0].SendThrough = source
		want.Outbounds[0].Freedom.DomainStrategy = strategy
		if !reflect.DeepEqual(view.Draft.Document, want) || !reflect.DeepEqual(view.NodeClients, base.NodeClients) {
			t.Fatalf("%s expected only source/DNS settings to change, got %#v", name, view.Draft.Document)
		}
	}
	compile := func(name, core string) draftapi.CompileDraftResponse {
		t.Helper()
		status, result := request(name+"-compile", http.MethodPost, "/draft/compile", []byte(`{}`))
		var got draftapi.CompileDraftResponse
		if status != http.StatusOK || !result.OK {
			t.Fatalf("%s Compile: HTTP%d %#v", name, status, result.Error)
		}
		must(json.Unmarshal(result.Data, &got))
		if got.CoreType != core || !got.Validation.Valid || (core == "sing-box" && got.TargetVersion != "1.14.4") {
			t.Fatalf("%s Compile unexpected artifact: %#v", name, got)
		}
		write(name+"-compiled.json", got.JSON) // RawMessage from the actual HTTP response.
		return got
	}
	validate := func(name, wantField string) {
		t.Helper()
		status, got := request(name+"-validate", http.MethodPost, "/draft/validate", []byte(`{}`))
		if wantField == "" && os.Getenv("XUI_SOURCE_BIND_REQUIRE_CHECKER") == "" && status == http.StatusServiceUnavailable && got.Error != nil && got.Error.Code == common.APIUnavailable && strings.Contains(got.Error.Message, "official sing-box 1.14.4 checker is unavailable") {
			return // Normal development checkout may lack the fixed official checker.
		}
		var report struct {
			Valid    bool                    `json:"valid"`
			Findings []struct{ Path string } `json:"findings"`
		}
		if status == http.StatusOK && got.OK {
			must(json.Unmarshal(got.Data, &report))
			if (wantField == "" && report.Valid) || (wantField != "" && !report.Valid && len(report.Findings) == 1 && report.Findings[0].Path == wantField) {
				return
			}
		}
		t.Fatalf("%s Validate: HTTP%d %#v %#v", name, status, got.Error, report)
	}
	unset := compile("unset", "sing-box")
	const oldNative = `{"experimental":{"clash_api":{"external_controller":"127.0.0.1:39496"}},"inbounds":[{"listen":"127.0.0.1","listen_port":39495,"tag":"w2295-src-in","type":"vless","users":[{"name":"w2295-src-stat-a","uuid":"3bee8a8e-9cfc-437b-a7d1-9bda00002295"},{"name":"w2295-src-stat-b","uuid":"752ced2f-e564-4d4a-bbc1-0229500000b2"}]}],"outbounds":[{"tag":"w2295-src-direct","type":"direct"}],"route":{"final":"w2295-src-direct"}}`
	if string(unset.JSON) != oldNative {
		t.Fatalf("unset native changed: %s", unset.JSON)
	}
	validate("unset", "")
	for _, test := range []struct {
		name, source, strategy, nativeField string
		fromForm, explicit                  bool
	}{
		{"bound-v4", source4, "", "inet4_bind_address", true, true},
		{"bound-v6", source6, "", "inet6_bind_address", true, true},
		{"missing-v4", missing4, "", "inet4_bind_address", true, true},
		{"missing-v4-only", missing4, "ipv4_only", "inet4_bind_address", true, true},
		{"missing-v4-prefer", missing4, "prefer_ipv4", "inet4_bind_address", true, true},
		{"cleared", "", "", "", true, false},
		{"explicit-empty", "", "", "", false, true},
	} {
		saved := patch(test.name, sourcePatch(test.name, test.source, test.strategy, test.explicit, test.fromForm))
		checkRead(test.name, test.source, test.strategy, saved)
		got := compile(test.name, "sing-box")
		var want, native map[string]any
		must(json.Unmarshal([]byte(oldNative), &want))
		must(json.Unmarshal(got.JSON, &native))
		direct := want["outbounds"].([]any)[0].(map[string]any)
		if test.nativeField != "" {
			direct[test.nativeField] = test.source
		}
		if test.strategy != "" {
			want["dns"] = map[string]any{"servers": []any{map[string]any{"type": "local", "tag": "local"}}}
			direct["domain_resolver"] = map[string]any{"server": "local", "strategy": test.strategy}
		}
		if !reflect.DeepEqual(native, want) || !reflect.DeepEqual(got.Config, want) ||
			!reflect.DeepEqual(got.ClientIdentities, unset.ClientIdentities) || !reflect.DeepEqual(got.InboundBindings, unset.InboundBindings) ||
			!reflect.DeepEqual(got.OutboundIdentities, unset.OutboundIdentities) || !reflect.DeepEqual(got.Trace, unset.Trace) {
			t.Fatalf("%s native source/DNS or original identities changed: %s", test.name, got.JSON)
		}
		if test.source == "" && !bytes.Equal(got.JSON, unset.JSON) {
			t.Fatalf("%s changed original native bytes: %s", test.name, got.JSON)
		}
		validate(test.name, "")
		if test.name == "bound-v4" {
			status, push := request("push", http.MethodPost, "/push", []byte(`{}`))
			if status != http.StatusServiceUnavailable || push.Error == nil || !strings.Contains(push.Error.Message, "sing-box 业务下发暂不可用") {
				t.Fatalf("sing-box Push changed: HTTP%d %#v", status, push.Error)
			}
		}
		checkRead(test.name+"-after", test.source, test.strategy, saved)
		t.Logf("%s Save/GET/Compile/Validate: source %q, strategy %q, bindings unchanged", test.name, test.source, test.strategy)
	}
	for _, bad := range []struct{ name, source, strategy, wantField string }{
		{"network", "192.0.2.0/24", "", field}, {"interface", "eth-fixture0", "", field},
		{"domain", "source.example.test", "", field}, {"whitespace", "  ", "", field}, {"untrimmed", source4 + " ", "", field},
		{"wildcard-v4", "0.0.0.0", "", field}, {"wildcard-v6", "::", "", field},
		{"mapped-v6", "::ffff:192.0.2.53", "", field}, {"zone", "fe80::53%lo", "", field}, {"not-ip", "192.0.2.53:443", "", field},
		{"old-dns", source4, "UseIPv4", "outbounds[0].freedom.domain_strategy"},
	} {
		saved := patch(bad.name, sourcePatch(bad.name, bad.source, bad.strategy, true, false))
		checkRead(bad.name, bad.source, bad.strategy, saved)
		status, got := request(bad.name+"-compile", http.MethodPost, "/draft/compile", []byte(`{}`))
		if status != http.StatusBadRequest || got.Error == nil || got.Error.Code != common.APIInvalidArgument || !strings.Contains(got.Error.Message, bad.wantField) {
			t.Fatalf("%s Compile: HTTP%d %#v, want %s", bad.name, status, got.Error, bad.wantField)
		}
		validate(bad.name, bad.wantField)
		checkRead(bad.name+"-after", bad.source, bad.strategy, saved)
		t.Logf("%s Save/GET preserved, Compile/Validate rejected %s", bad.name, bad.wantField)
	}
	patch("xray-core", []byte(`{"core":{"core_type":"xray","target_version":"26.7.28","api_address":"`+apiAddress+`"}}`))
	const xraySource = "192.0.2.0/24" // Sing-box rejects this shape; Xray still consumes its existing string.
	xray := patch("xray", sourcePatch("xray", xraySource, "UseIPv4", true, false))
	if out := read("xray", xray).Draft.Document.Outbounds[0]; out.SendThrough != xraySource || out.Freedom.DomainStrategy != "UseIPv4" {
		t.Fatal("Xray source/DNS string did not survive Save/GET")
	}
	got := compile("xray", "xray")
	out := got.Config["outbounds"].([]any)[0].(map[string]any)
	if out["protocol"] != "freedom" || out["sendThrough"] != xraySource || out["settings"].(map[string]any)["domainStrategy"] != "UseIPv4" {
		t.Fatalf("Xray native freedom changed: %s", got.JSON)
	}
	for _, table := range []string{"node_revisions", "tasks"} {
		var count int
		must(db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count))
		if count != 0 {
			t.Fatalf("%s unexpectedly created %d rows", table, count)
		}
	}
	t.Log("exact unset/cleared bytes, Xray source and DNS unchanged, Push503, no revision/Task")
}
