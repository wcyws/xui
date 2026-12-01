//go:build linux

package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/certificates"
	"github.com/wcyws/xui/internal/controller/drafts"
	domainexport "github.com/wcyws/xui/internal/controller/export"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	httpdrafts "github.com/wcyws/xui/internal/controller/httpapi/drafts"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

// The public production router and SQLite proof runs normally. The opt-in
// local proof also consumes the real form's submissions, an authenticated
// SSH target with the fixed official program, and emits the original files for
// the fixed Xray consumer. No SSH or business application is simulated.
func TestBuildControllerSingBoxWSTLS(t *testing.T) {
	ctx := context.Background()
	proofDir := os.Getenv("XUI_WS_TLS_PROOF_DIR")
	dir := t.TempDir()
	if proofDir != "" {
		dir = proofDir
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	write := func(name string, data []byte) {
		t.Helper()
		if proofDir != "" {
			must(os.WriteFile(filepath.Join(proofDir, name), data, 0600))
		}
	}
	read := func(name string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(proofDir, name))
		must(err)
		return data
	}
	fixture := func(name string, fallback any) any {
		if proofDir == "" {
			return fallback
		}
		return json.RawMessage(read(name))
	}
	const (
		inboundID    = "inbound-1"
		wsPath       = "/w2296/saffron+A;v=7"
		publicName   = "saffron-2296.example.test"
		certPath     = "/srv/w07-2296/leaf.crt"
		keyPath      = "/srv/w07-2296/leaf.key"
		selectedID   = "w2296-zinnia"
		selectedUUID = "d851bcd7-d6a1-47ad-b707-fdcd8441df45"
		selectedName = "w2296-stat-zinnia"
		otherID      = "w2296-juniper"
		otherUUID    = "12f4d3ee-53cf-4e5f-a6d7-91cce831775d"
		otherName    = "w2296-stat-juniper"
		listenPort   = 45296
	)
	socksPort := 45298
	pin := strings.Repeat("b", 64)
	var server *targetCheckSSH
	var sshPort int
	if proofDir != "" {
		pin = strings.TrimSpace(string(read("pin-sha256.txt")))
		server = startTargetCheckSSH(t, filepath.Join(proofDir, "node-root"), strings.TrimSuffix(string(read("expected-fixed-command.txt")), "\n"))
		sshPort = server.listener.Addr().(*net.TCPAddr).Port
	} else {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		must(err)
		sshPort = listener.Addr().(*net.TCPAddr).Port
		must(listener.Close())
	}
	cfg := ControllerConfig{DatabasePath: filepath.Join(dir, "controller.db"), DatabaseBusyTimeout: time.Second, SecretKeyFile: filepath.Join(dir, "secret-key")}
	must(os.WriteFile(cfg.SecretKeyFile, []byte(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x29}, 32))), 0600))
	open := func() (*sql.DB, *Controller, http.Handler) {
		t.Helper()
		db, err := OpenControllerDB(ctx, cfg)
		must(err)
		_, err = RunControllerMigrations(ctx, db)
		must(err)
		codec, err := LoadControllerSecretCodec(cfg)
		must(err)
		controller, err := BuildController(Dependencies{DB: db, SecretCodec: codec, SPA: http.NotFoundHandler(), HTTPServer: &buildControllerServer{}})
		must(err)
		return db, controller, httpapi.BuildRouter(controller.Services)
	}
	db, controller, router := open()
	defer func() { _ = closeControllerConnectionManager(controller); _ = db.Close() }()
	call := func(method, path string, input any, status int, evidence string) json.RawMessage {
		t.Helper()
		var body []byte
		if input != nil {
			var err error
			body, err = json.Marshal(input)
			must(err)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, path, bytes.NewReader(body)))
		if evidence != "" {
			write(evidence+"-response.json", w.Body.Bytes())
			if input != nil {
				write(evidence+"-request.json", body)
			}
		}
		var env struct {
			OK    bool             `json:"ok"`
			Data  json.RawMessage  `json:"data"`
			Error *common.APIError `json:"error"`
		}
		must(json.Unmarshal(w.Body.Bytes(), &env))
		if w.Code != status || env.OK != (status == 200) {
			t.Fatalf("%s: %s %s HTTP %d, expected %d: %s", evidence, method, path, w.Code, status, w.Body.String())
		}
		t.Logf("%s %s %s: HTTP %d", evidence, method, path, w.Code)
		return env.Data
	}
	var cred, node struct {
		ID string `json:"id"`
	}
	must(json.Unmarshal(call("POST", "/api/v1/credentials", map[string]string{"name": "w2296-saffron", "type": "password", "username": "root", "secret": targetCheckPassword}, 200, ""), &cred))
	must(json.Unmarshal(call("POST", "/api/v1/nodes", map[string]any{"alias": "Saffron-2296", "host": "127.0.0.1", "port": sshPort, "credential": cred.ID}, 200, ""), &node))
	nodeURL := "/api/v1/nodes/" + node.ID
	draftURL := nodeURL + "/draft"
	if server != nil {
		var sshTest struct{ DNS, Connect, Auth, Command bool }
		must(json.Unmarshal(call("POST", nodeURL+"/test-ssh", struct{}{}, 200, "ssh-test"), &sshTest))
		if !sshTest.DNS || !sshTest.Connect || !sshTest.Auth || !sshTest.Command {
			t.Fatal("actual selected Node SSH trust was not established")
		}
	}
	trust, err := controller.nodeRepository.ReadSSHTrust(ctx, node.ID)
	must(err)
	if server != nil && (!trust.Confirmed || trust.Endpoint != server.listener.Addr().String() || trust.CredentialID != cred.ID) {
		t.Fatal("saved SSH trust does not identify the authenticated target")
	}
	for _, member := range []struct{ id, uuid, stat string }{{otherID, otherUUID, otherName}, {selectedID, selectedUUID, selectedName}} {
		call("POST", "/api/v1/clients", map[string]string{"id": member.id, "name": member.id, "email": member.id + "@example.test", "vless_uuid": member.uuid, "hy2_auth": "synthetic-" + member.id, "xray_user_stat_identity": member.stat}, 200, "")
	}
	patch := func(input any, name string) drafts.Draft {
		t.Helper()
		var saved drafts.Draft
		must(json.Unmarshal(call("PATCH", draftURL, input, 200, name), &saved))
		return saved
	}
	get := func(name string) drafts.DraftView {
		t.Helper()
		var view drafts.DraftView
		must(json.Unmarshal(call("GET", draftURL, nil, 200, name), &view))
		return view
	}
	patch(json.RawMessage(`{"core":{"core_type":"sing-box","target_version":"1.14.4","api_address":"127.0.0.1:45297"}}`), "core")
	raw := patch(fixture("form-raw-tls-patch.json", json.RawMessage(`{"inbounds":[{"id":"inbound-1","tag":"saffron-2296","protocol":"vless","port":45296,"listen":"127.0.0.1","default_outbound_id":"outbound-1","protocol_config":{"decryption":"none"},"transport":{"Kind":"raw","Raw":{}},"security":{"Kind":"tls","TLS":{"Certificates":[{"certificateFile":"/srv/w07-2296/manual.crt","keyFile":"/srv/w07-2296/manual.key"}]}}}],"outbounds":[{"id":"outbound-1","tag":"saffron-direct","protocol":"freedom","send_through":"127.0.0.1","freedom":{"domain_strategy":"prefer_ipv4"}}]}`)), "raw-tls-save")
	for _, id := range []string{otherID, selectedID} {
		call("POST", "/api/v1/clients/"+id+"/assign", map[string]any{"node_id": node.ID, "inbound_ids": []string{inboundID}, "enabled": true}, 200, "")
	}
	policies := storetraffic.NewRepository(db)
	nodePolicy, err := policies.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: node.ID, QuotaBytes: 2296001, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(err)
	clientPolicy, err := policies.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: selectedID, QuotaBytes: 2296002, Enabled: true})
	must(err)
	original := get("raw-tls-read")
	if !reflect.DeepEqual(original.Draft, raw) || len(original.NodeClients) != 2 {
		t.Fatal("raw form save/readback or two Binding identities lost")
	}
	var provider certificates.ProviderView
	must(json.Unmarshal(call("POST", "/api/v1/cloudflare/providers", map[string]string{"name": "w2296-only-local", "zone_id": "synthetic-zone-2296", "token": "synthetic-only"}, 200, ""), &provider))
	var hostname certificates.Hostname
	must(json.Unmarshal(call("POST", "/api/v1/hostnames", map[string]string{"node_id": node.ID, "provider_id": provider.ID, "fqdn": publicName}, 200, ""), &hostname))
	var profile certificates.Profile
	must(json.Unmarshal(call("POST", "/api/v1/certificate-profiles", map[string]string{"name": "saffron-2296-profile", "hostname_id": hostname.ID, "ca_directory": "https://ca.example.test/directory", "certificate_path": certPath, "private_key_path": keyPath}, 200, ""), &profile))
	var bound drafts.Draft
	must(json.Unmarshal(call("POST", nodeURL+"/inbounds/"+inboundID+"/hostname-binding", map[string]any{"hostname_id": hostname.ID, "profile_id": profile.ID, "certificate_index": 0}, 200, "hostname-binding"), &bound))
	compile := func(name string) httpdrafts.CompileDraftResponse {
		t.Helper()
		var got httpdrafts.CompileDraftResponse
		must(json.Unmarshal(call("POST", draftURL+"/compile", struct{}{}, 200, name), &got))
		if got.CoreType != "sing-box" || got.TargetVersion != "1.14.4" || !got.Validation.Valid {
			t.Fatal("not the fixed valid sing-box compilation")
		}
		return got
	}
	rawCompiled := compile("raw-tls-compile")
	nativeIn := rawCompiled.Config["inbounds"].([]any)[0].(map[string]any)
	if _, ok := nativeIn["transport"]; ok || !reflect.DeepEqual(nativeIn["tls"], map[string]any{"enabled": true, "certificate_path": certPath, "key_path": keyPath}) ||
		!reflect.DeepEqual(nativeIn["users"], []any{map[string]any{"name": otherName, "uuid": otherUUID}, map[string]any{"name": selectedName, "uuid": selectedUUID}}) {
		t.Fatal("ordinary RAW TLS, same-node bound certificate references or stable members changed")
	}
	checkTarget := func(name string, compiled httpdrafts.CompileDraftResponse, status int, valid bool, marker string, exit int) {
		t.Helper()
		if server == nil {
			return
		}
		prior := len(server.observed())
		data := call("POST", draftURL+"/validate", struct{}{}, status, name)
		if status == 200 {
			var report ir.ValidationReport
			must(json.Unmarshal(data, &report))
			if report.Valid != valid || (valid && !reflect.DeepEqual(report, compiled.Validation)) || (!valid && (len(report.Findings) != 1 || report.Findings[0].Code != "singbox.config_rejected" || report.Findings[0].Path != "config")) {
				t.Fatalf("%s: incorrect actual report: %+v", name, report)
			}
		} else if len(data) != 0 && string(data) != "null" {
			t.Fatalf("%s: unavailable gave a report", name)
		}
		obs := server.observed()
		if len(obs) != prior+1 {
			t.Fatalf("%s: expected one authenticated SSH check", name)
		}
		o := obs[prior]
		if o.SHA256 != sha256.Sum256(compiled.JSON) || o.Length != len(compiled.JSON) || o.Stdout != marker || o.Exit != exit || o.StderrBytes != 0 {
			t.Fatalf("%s: actual target did not consume exact bytes or return safe classification: %+v", name, o)
		}
		t.Logf("%s SSH stdin SHA256=%x bytes=%d exit=%d marker=%q stderr=%d", name, o.SHA256, o.Length, o.Exit, o.Stdout, o.StderrBytes)
	}
	checkTarget("raw-paired", rawCompiled, 200, true, "xui-sing-box-check:passed\n", 0)
	// Still reject non-ordinary gRPC settings or an invalid WS path at the
	// authored field before SSH, and keep the exact saved input for correction.
	for _, bad := range []struct {
		field string
		tr    transport.Config
	}{
		{"transport.GRPC.MultiMode", transport.Config{Kind: transport.KindGRPC, GRPC: &transport.GRPCSettings{ServiceName: "saffron", MultiMode: true}}},
		{"transport.WS.Path", transport.Config{Kind: transport.KindWS, WS: &transport.WSSettings{Path: "/saffron?query=1"}}},
	} {
		in := bound.Document.Inbounds[0]
		in.Transport = bad.tr
		badSaved := patch(map[string]any{"inbounds": []drafts.InboundConfig{in}}, "bad-"+bad.field+"-save")
		prior := 0
		if server != nil {
			prior = len(server.observed())
		}
		status, report, apiErr := postDraftValidateThroughRouter(t, router, node.ID)
		field := "inbounds[0]." + bad.field
		if status != 200 || apiErr != nil || report.Valid || len(report.Findings) != 1 || report.Findings[0].Path != field {
			t.Fatalf("%s: incorrect field finding: %d %+v %+v", field, status, report, apiErr)
		}
		status, compiled, apiErr := postDraftCompileThroughRouter(t, router, node.ID)
		if status != 400 || apiErr == nil || apiErr.Code != common.APIInvalidArgument || !strings.Contains(apiErr.Message, field) || !reflect.DeepEqual(compiled, httpdrafts.CompileDraftResponse{}) {
			t.Fatalf("%s: not the original compile field rejection: %d %+v", field, status, apiErr)
		}
		if !reflect.DeepEqual(get("bad-"+bad.field+"-read").Draft, badSaved) || (server != nil && len(server.observed()) != prior) {
			t.Fatal("unsupported draft changed or ran target checker")
		}
		t.Logf("%s: preserved, Validate finding, Compile400, no target execution", field)
	}
	wantDoc := bound.Document
	wantDoc.Inbounds = append([]drafts.InboundConfig(nil), bound.Document.Inbounds...)
	wantDoc.Inbounds[0].Transport = transport.Config{Kind: transport.KindWS, WS: &transport.WSSettings{Path: wsPath}}
	saved := patch(fixture("form-ws-tls-patch.json", map[string]any{"inbounds": wantDoc.Inbounds, "outbounds": wantDoc.Outbounds}), "ws-tls-save")
	if !reflect.DeepEqual(saved.Document, wantDoc) || saved.LastAppliedRevision != "" {
		t.Fatalf("ordinary WS transition did not preserve the bound RAW TLS document: %+v", saved.Document)
	}
	before := get("ws-tls-read")
	if !reflect.DeepEqual(before.Draft, saved) || !reflect.DeepEqual(before.NodeClients, original.NodeClients) {
		t.Fatal("exact saved draft or Binding lost")
	}
	must(closeControllerConnectionManager(controller))
	must(db.Close())
	db, controller, router = open()
	if !reflect.DeepEqual(get("ws-tls-reopen"), before) {
		t.Fatal("same SQLite/key reopen changed the saved draft or identities")
	}
	wire, err := json.Marshal(before)
	must(err)
	write("draft-view.json", wire)
	compiled := compile("ws-tls-compile")
	nativeIn["transport"] = map[string]any{"type": "ws", "path": wsPath}
	if !reflect.DeepEqual(compiled.Config, rawCompiled.Config) || !reflect.DeepEqual(compiled.ClientIdentities, rawCompiled.ClientIdentities) || !reflect.DeepEqual(compiled.InboundBindings, rawCompiled.InboundBindings) || !reflect.DeepEqual(compiled.OutboundIdentities, rawCompiled.OutboundIdentities) {
		t.Fatal("only the explicit native WS transport should differ from bound RAW TLS")
	}
	frozen, err := controller.Services.DraftCompiler.(*drafts.PreviewService).CompileFrozen(ctx, node.ID)
	must(err)
	if !bytes.Equal(compiled.JSON, frozen.Compiled.JSON) || !reflect.DeepEqual(frozen.Draft, saved) {
		t.Fatal("compiled bytes or source differ from the same saved Frozen")
	}
	write("compiled.json", compiled.JSON)
	checkTarget("paired", compiled, 200, true, "xui-sing-box-check:passed\n", 0)
	if server != nil {
		keyFile := filepath.Join(proofDir, "node-root", keyPath)
		key, err := os.ReadFile(keyFile)
		must(err)
		must(os.WriteFile(keyFile, read("wrong.key"), 0600))
		checkTarget("wrong-key", compiled, 200, false, "xui-sing-box-check:rejected\n", 0)
		must(os.WriteFile(keyFile, key, 0600))
		binary := filepath.Join(proofDir, "node-root/opt/xui/cores/sing-box/1.14.4/sing-box")
		must(os.Rename(binary, binary+".original"))
		checkTarget("missing-binary", compiled, 503, false, "", 2)
		must(os.Rename(binary+".original", binary))
		checkTarget("restored", compiled, 200, true, "xui-sing-box-check:passed\n", 0)
		observations, err := json.MarshalIndent(server.observed(), "", "  ")
		must(err)
		write("ssh-observations.json", observations)
	}

	// The existing exporter reads the same saved Binding and is read-only.
	db.SetMaxOpenConns(1)
	_, err = db.Exec("PRAGMA query_only=ON")
	must(err)
	formats := []string{"raw", "base64", "xray_json"}
	manual := domainexport.Selection{NodeID: node.ID, InboundID: inboundID, Advertised: domainexport.Advertised{Host: "127.0.0.1", Port: listenPort}, TLS: domainexport.TLSInput{ServerName: publicName, PinSHA256: pin}}
	export := func(label, source, format string, selection domainexport.Selection) domainexport.ExportResult {
		t.Helper()
		var result domainexport.ExportResult
		data := call("POST", "/api/v1/subscriptions/export", domainexport.ExportRequest{ClientID: selectedID, Source: source, Format: format, LocalSOCKSPort: &socksPort, Selection: []domainexport.Selection{selection}}, 200, label+"-"+format)
		must(json.Unmarshal(data, &result))
		for _, forbidden := range []string{certPath, keyPath, otherUUID, otherName, selectedName, "/srv/w07-2296/manual"} {
			if bytes.Contains(data, []byte(forbidden)) {
				t.Fatalf("%s: export exposed non-client data", label)
			}
		}
		return result
	}
	checkExports := func(label string, selection domainexport.Selection, host, name string, wantedFormats ...string) {
		t.Helper()
		var uri string
		for _, format := range wantedFormats {
			got := export(label, "saved_draft", format, selection)
			if got.Artifact == nil || len(got.Rows) != 1 {
				t.Fatalf("%s %s: missing artifact: %+v", label, format, got.Rows)
			}
			row := got.Rows[0]
			if row.Status != "exportable" || row.URI == nil || row.Source == nil || row.Source.Kind != "saved_draft" || row.Source.DraftVersion != saved.Version || !row.Source.Unapplied || row.Source.RevisionID != nil || !row.Binding.Present || !row.Binding.Enabled || !row.Binding.Selected || row.CenterB.Eligible == nil || !*row.CenterB.Eligible || row.CenterA == nil || row.CenterA.QuotaBytes != nodePolicy.QuotaBytes || row.Identity.ChangedSinceSource == nil || *row.Identity.ChangedSinceSource || row.Runtime.State != "unapplied" || row.InboundID != inboundID || row.Endpoint.AdvertisedHost != host || row.Endpoint.AdvertisedPort != selection.Advertised.Port {
				t.Fatalf("%s: wrong source, identity, endpoint or existing eligibility: %+v", label, row)
			}
			u, err := url.Parse(*row.URI)
			must(err)
			wantQ := url.Values{"type": {"ws"}, "path": {wsPath}, "security": {"tls"}, "encryption": {"none"}, "sni": {name}, "fp": {"chrome"}}
			wantTLS := map[string]any{"serverName": name, "fingerprint": "chrome"}
			if selection.TLS.PinSHA256 != "" {
				wantQ.Set("pcs", selection.TLS.PinSHA256)
				wantTLS["pinnedPeerCertSha256"] = selection.TLS.PinSHA256
			}
			if u.Scheme != "vless" || u.User.Username() != selectedUUID || u.Hostname() != host || !reflect.DeepEqual(u.Query(), wantQ) || (uri != "" && *row.URI != uri) {
				t.Fatalf("%s: incorrect same-member WS/TLS URI: %s", label, *row.URI)
			}
			uri = *row.URI
			switch format {
			case "raw":
				if got.Artifact.Content != uri+"\n" || got.Artifact.Filename != "xui-links.txt" {
					t.Fatal("raw original bytes")
				}
			case "base64":
				if got.Artifact.Content != base64.StdEncoding.EncodeToString([]byte(uri+"\n")) || got.Artifact.Filename != "xui-subscription-base64.txt" {
					t.Fatal("Base64 differs from raw bytes")
				}
			case "xray_json":
				var actual any
				must(json.Unmarshal([]byte(got.Artifact.Content), &actual))
				expected := map[string]any{"inbounds": []any{map[string]any{"tag": "socks", "listen": "127.0.0.1", "port": float64(socksPort), "protocol": "socks", "settings": map[string]any{"auth": "noauth", "udp": true}}}, "outbounds": []any{map[string]any{"tag": "proxy", "protocol": "vless", "settings": map[string]any{"address": host, "port": float64(selection.Advertised.Port), "id": selectedUUID, "encryption": "none"}, "streamSettings": map[string]any{"network": "ws", "wsSettings": map[string]any{"path": wsPath}, "security": "tls", "tlsSettings": wantTLS}}}}
				if !reflect.DeepEqual(actual, expected) || got.Artifact.Filename != "xui-xray-client.json" || !strings.HasSuffix(got.Artifact.Content, "\n") {
					t.Fatalf("%s: unexpected native client configuration: %s", label, got.Artifact.Content)
				}
			}
			write(label+"-"+got.Artifact.Filename, []byte(got.Artifact.Content))
		}
	}
	checkExports("manual-pin", manual, "127.0.0.1", publicName, formats...)
	boundSelection := domainexport.Selection{NodeID: node.ID, InboundID: inboundID, EndpointSource: "hostname_binding", Advertised: domainexport.Advertised{Port: 45396}}
	checkExports("bound-no-pin", boundSelection, publicName, publicName, formats...)
	noPin := manual
	noPin.TLS.PinSHA256 = ""
	checkExports("manual-no-pin", noPin, "127.0.0.1", publicName, "xray_json")
	wrongPin := manual
	wrongPin.TLS.PinSHA256 = strings.Repeat("a", 64)
	if wrongPin.TLS.PinSHA256 == pin {
		t.Fatal("negative pin equals selected leaf")
	}
	checkExports("manual-wrong-pin", wrongPin, "127.0.0.1", publicName, "xray_json")
	for _, format := range formats {
		for _, bad := range []struct {
			source, code string
			selection    domainexport.Selection
		}{{"applied", "no_applied_revision", manual}, {"saved_draft", "server_name_required", domainexport.Selection{NodeID: node.ID, InboundID: inboundID, Advertised: manual.Advertised}}} {
			got := export(bad.code, bad.source, format, bad.selection)
			if got.Artifact != nil || len(got.Rows) != 1 || got.Rows[0].URI != nil || got.Rows[0].Status != "blocked" {
				t.Fatalf("%s must not export", bad.code)
			}
			found := false
			for _, reason := range got.Rows[0].Reasons {
				if reason.Code == bad.code {
					found = true
				}
			}
			if !found {
				t.Fatalf("%s: missing original reason", bad.code)
			}
		}
	}
	_, err = db.Exec("PRAGMA query_only=OFF")
	must(err)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("POST", nodeURL+"/push", strings.NewReader(`{}`)))
	write("push-response.json", w.Body.Bytes())
	if w.Code != 503 || !strings.Contains(w.Body.String(), "sing-box 业务下发暂不可用") {
		t.Fatalf("original Push gate changed: %d %s", w.Code, w.Body.String())
	}
	if !reflect.DeepEqual(get("after-check-export-push"), before) {
		t.Fatal("read/check/export or Push changed saved draft or identity")
	}
	gotTrust, err := controller.nodeRepository.ReadSSHTrust(ctx, node.ID)
	must(err)
	policies = storetraffic.NewRepository(db)
	gotA, err := policies.GetNodeQuota(ctx, node.ID)
	must(err)
	gotB, err := policies.GetClientPolicy(ctx, selectedID)
	must(err)
	if gotTrust != trust || !reflect.DeepEqual(gotA, nodePolicy) || !reflect.DeepEqual(gotB, clientPolicy) {
		t.Fatal("SSH trust or A/B policy changed")
	}
	for _, table := range []string{"node_revisions", "tasks"} {
		var count int
		must(db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count))
		if count != 0 {
			t.Fatalf("%s has %d rows", table, count)
		}
	}
	t.Log("same DB/key, normal form source, selected Binding and native TLS/WS bytes, three formats, original Push503, A/B/trust and zero revisions/Tasks")
}
