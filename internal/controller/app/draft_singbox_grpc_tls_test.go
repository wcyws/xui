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
	"strconv"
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

// Same production router/SQLite and authenticated target fixture as the RAW
// and WS TLS proofs. The opt-in run consumes the normal form's exact local
// submissions, executes the real official target check and retains the native
// bytes and actual download artifacts for the fixed client consumer.
func TestBuildControllerSingBoxGRPCTLS(t *testing.T) {
	const (
		inboundID    = "inbound-1"
		serviceName  = "W2297.Alder/溪谷 +%2F"
		publicName   = "alder-2297.example.test"
		certPath     = "/srv/w07-2297/leaf.crt"
		keyPath      = "/srv/w07-2297/leaf.key"
		selectedID   = "w2297-yew"
		selectedUUID = "0e7fa520-368a-417b-939f-7fa2f9ed2bf8"
		selectedName = "w2297-stat-yew"
		otherID      = "w2297-birch"
		otherUUID    = "ba80b94c-ada9-47c9-a204-7ce71d66fe9a"
		otherName    = "w2297-stat-birch"
		listenPort   = 46297
	)
	socksPort := 46300
	ctx := context.Background()
	proofDir := os.Getenv("XUI_GRPC_TLS_PROOF_DIR")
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
		if proofDir != "" {
			return json.RawMessage(read(name))
		}
		return fallback
	}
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
	must(os.WriteFile(cfg.SecretKeyFile, []byte(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x37}, 32))), 0600))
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
	call := func(method, path string, input any, status int, label string) json.RawMessage {
		t.Helper()
		var body []byte
		if input != nil {
			var err error
			body, err = json.Marshal(input)
			must(err)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, path, bytes.NewReader(body)))
		if label != "" {
			write(label+"-response.json", w.Body.Bytes())
			if input != nil {
				write(label+"-request.json", body)
			}
		}
		var env struct {
			OK    bool             `json:"ok"`
			Data  json.RawMessage  `json:"data"`
			Error *common.APIError `json:"error"`
		}
		must(json.Unmarshal(w.Body.Bytes(), &env))
		if w.Code != status || env.OK != (status == 200) {
			t.Fatalf("%s: %s %s HTTP %d, expected %d: %s", label, method, path, w.Code, status, w.Body.String())
		}
		t.Logf("%s %s %s: HTTP %d", label, method, path, w.Code)
		return env.Data
	}
	var cred, node struct {
		ID string `json:"id"`
	}
	must(json.Unmarshal(call("POST", "/api/v1/credentials", map[string]string{"name": "w2297-alder", "type": "password", "username": "root", "secret": targetCheckPassword}, 200, ""), &cred))
	must(json.Unmarshal(call("POST", "/api/v1/nodes", map[string]any{"alias": "Alder-2297", "host": "127.0.0.1", "port": sshPort, "credential": cred.ID}, 200, ""), &node))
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
		t.Fatal("saved trust does not identify the authenticated target")
	}
	for _, member := range []struct{ id, uuid, stat string }{{otherID, otherUUID, otherName}, {selectedID, selectedUUID, selectedName}} {
		call("POST", "/api/v1/clients", map[string]string{"id": member.id, "name": member.id, "email": member.id + "@example.test", "vless_uuid": member.uuid, "hy2_auth": "synthetic-" + member.id, "xray_user_stat_identity": member.stat}, 200, "")
	}
	patch := func(input any, label string) drafts.Draft {
		t.Helper()
		var saved drafts.Draft
		must(json.Unmarshal(call("PATCH", draftURL, input, 200, label), &saved))
		return saved
	}
	get := func(label string) drafts.DraftView {
		t.Helper()
		var view drafts.DraftView
		must(json.Unmarshal(call("GET", draftURL, nil, 200, label), &view))
		return view
	}
	patch(json.RawMessage(`{"core":{"core_type":"sing-box","target_version":"1.14.4","api_address":"127.0.0.1:46298"}}`), "core")
	raw := patch(fixture("form-raw-tls-patch.json", json.RawMessage(`{"inbounds":[{"id":"inbound-1","tag":"alder-2297","protocol":"vless","port":46297,"listen":"127.0.0.1","default_outbound_id":"outbound-1","protocol_config":{"decryption":"none"},"transport":{"Kind":"raw","Raw":{}},"security":{"Kind":"tls","TLS":{"Certificates":[{"certificateFile":"/srv/w07-2297/manual.crt","keyFile":"/srv/w07-2297/manual.key"}]}}}],"outbounds":[{"id":"outbound-1","tag":"alder-direct","protocol":"freedom","send_through":"127.0.0.1","freedom":{"domain_strategy":"prefer_ipv6"}}]}`)), "raw-tls-save")
	for _, id := range []string{otherID, selectedID} {
		call("POST", "/api/v1/clients/"+id+"/assign", map[string]any{"node_id": node.ID, "inbound_ids": []string{inboundID}, "enabled": true}, 200, "")
	}
	policies := storetraffic.NewRepository(db)
	nodePolicy, err := policies.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: node.ID, QuotaBytes: 2297003, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(err)
	clientPolicy, err := policies.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: selectedID, QuotaBytes: 2297009, Enabled: true})
	must(err)
	otherPolicy, err := policies.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: otherID, QuotaBytes: 2297013, Enabled: true})
	must(err)
	original := get("raw-tls-read")
	if !reflect.DeepEqual(original.Draft, raw) || len(original.NodeClients) != 2 {
		t.Fatal("ordinary RAW save/readback or two persisted Bindings lost")
	}
	var provider certificates.ProviderView
	must(json.Unmarshal(call("POST", "/api/v1/cloudflare/providers", map[string]string{"name": "w2297-only-local", "zone_id": "synthetic-zone-2297", "token": "synthetic-only"}, 200, ""), &provider))
	var hostname certificates.Hostname
	must(json.Unmarshal(call("POST", "/api/v1/hostnames", map[string]string{"node_id": node.ID, "provider_id": provider.ID, "fqdn": publicName}, 200, ""), &hostname))
	var profile certificates.Profile
	must(json.Unmarshal(call("POST", "/api/v1/certificate-profiles", map[string]string{"name": "alder-2297-profile", "hostname_id": hostname.ID, "ca_directory": "https://ca.example.test/directory", "certificate_path": certPath, "private_key_path": keyPath}, 200, ""), &profile))
	var bound drafts.Draft
	must(json.Unmarshal(call("POST", nodeURL+"/inbounds/"+inboundID+"/hostname-binding", map[string]any{"hostname_id": hostname.ID, "profile_id": profile.ID, "certificate_index": 0}, 200, "hostname-binding"), &bound))
	compile := func(label string) httpdrafts.CompileDraftResponse {
		t.Helper()
		var got httpdrafts.CompileDraftResponse
		must(json.Unmarshal(call("POST", draftURL+"/compile", struct{}{}, 200, label), &got))
		if got.CoreType != "sing-box" || got.TargetVersion != "1.14.4" || !got.Validation.Valid {
			t.Fatal("not the fixed valid sing-box compilation")
		}
		return got
	}
	rawCompiled := compile("raw-tls-compile")
	nativeIn := rawCompiled.Config["inbounds"].([]any)[0].(map[string]any)
	if _, ok := nativeIn["transport"]; ok || !reflect.DeepEqual(nativeIn["tls"], map[string]any{"enabled": true, "certificate_path": certPath, "key_path": keyPath}) ||
		!reflect.DeepEqual(nativeIn["users"], []any{map[string]any{"name": otherName, "uuid": otherUUID}, map[string]any{"name": selectedName, "uuid": selectedUUID}}) {
		t.Fatal("bound RAW TLS or actual native members changed")
	}
	checkTarget := func(label string, compiled httpdrafts.CompileDraftResponse, status int, valid bool, marker string, exit int) {
		t.Helper()
		if server == nil {
			return // The opt-in proof runs the real target, not a fake checker.
		}
		prior := len(server.observed())
		data := call("POST", draftURL+"/validate", struct{}{}, status, label)
		if status == 200 {
			var report ir.ValidationReport
			must(json.Unmarshal(data, &report))
			if report.Valid != valid || (valid && !reflect.DeepEqual(report, compiled.Validation)) || (!valid && (len(report.Findings) != 1 || report.Findings[0].Code != "singbox.config_rejected" || report.Findings[0].Path != "config")) {
				t.Fatalf("%s: incorrect actual official report: %+v", label, report)
			}
		} else if len(data) != 0 && string(data) != "null" {
			t.Fatalf("%s: unavailable gave a report", label)
		}
		obs := server.observed()
		if len(obs) != prior+1 {
			t.Fatalf("%s: expected the actual authenticated SSH check", label)
		}
		o := obs[prior]
		if o.SHA256 != sha256.Sum256(compiled.JSON) || o.Length != len(compiled.JSON) || o.Stdout != marker || o.Exit != exit || o.StderrBytes != 0 {
			t.Fatalf("%s: target did not consume the exact saved native bytes or safe classification: %+v", label, o)
		}
		t.Logf("%s SSH stdin SHA256=%x bytes=%d exit=%d marker=%q stderr=%d", label, o.SHA256, o.Length, o.Exit, o.Stdout, o.StderrBytes)
	}
	checkTarget("raw-paired", rawCompiled, 200, true, "xui-sing-box-check:passed\n", 0)
	formats := []string{"raw", "base64", "xray_json"}
	manual := domainexport.Selection{NodeID: node.ID, InboundID: inboundID, Advertised: domainexport.Advertised{Host: "127.0.0.1", Port: listenPort}, TLS: domainexport.TLSInput{ServerName: publicName, PinSHA256: pin}}
	export := func(label, source, format, clientID string, selection domainexport.Selection) domainexport.ExportResult {
		t.Helper()
		var got domainexport.ExportResult
		data := call("POST", "/api/v1/subscriptions/export", domainexport.ExportRequest{ClientID: clientID, Source: source, Format: format, LocalSOCKSPort: &socksPort, Selection: []domainexport.Selection{selection}}, 200, label+"-"+format)
		must(json.Unmarshal(data, &got))
		for _, forbidden := range []string{certPath, keyPath, selectedName, otherName, "/srv/w07-2297/manual"} {
			if bytes.Contains(data, []byte(forbidden)) {
				t.Fatalf("%s: non-client data exposed", label)
			}
		}
		unselectedUUID := otherUUID
		if clientID == otherID {
			unselectedUUID = selectedUUID
		}
		if bytes.Contains(data, []byte(unselectedUUID)) {
			t.Fatal("unselected member authentication exposed")
		}
		return got
	}
	checkExports := func(label, service, clientID, uuid, host, name string, selection domainexport.Selection, saved drafts.Draft, wantedFormats ...string) {
		t.Helper()
		var uri string
		for _, format := range wantedFormats {
			got := export(label, "saved_draft", format, clientID, selection)
			if got.Artifact == nil || len(got.Rows) != 1 {
				t.Fatalf("%s %s: missing artifact: %+v", label, format, got.Rows)
			}
			row := got.Rows[0]
			if row.Status != "exportable" || row.URI == nil || row.Source == nil || row.Source.Kind != "saved_draft" || row.Source.DraftVersion != saved.Version || !row.Source.Unapplied || row.Source.RevisionID != nil || !row.Binding.Present || !row.Binding.Enabled || !row.Binding.Selected || row.CenterB.Eligible == nil || !*row.CenterB.Eligible || row.CenterA == nil || row.CenterA.QuotaBytes != nodePolicy.QuotaBytes || row.Identity.ChangedSinceSource == nil || *row.Identity.ChangedSinceSource || row.Runtime.State != "unapplied" || row.InboundID != inboundID || row.Endpoint.AdvertisedHost != host || row.Endpoint.AdvertisedPort != selection.Advertised.Port {
				t.Fatalf("%s: wrong source, identity, endpoint or existing eligibility: %+v", label, row)
			}
			u, err := url.Parse(*row.URI)
			must(err)
			wantQ := url.Values{"type": {"grpc"}, "mode": {"gun"}, "security": {"tls"}, "encryption": {"none"}, "sni": {name}, "fp": {"chrome"}}
			wantTLS := map[string]any{"serverName": name, "fingerprint": "chrome"}
			wantGRPC := map[string]any{"multiMode": false}
			if service != "" {
				wantQ.Set("serviceName", service)
				wantGRPC["serviceName"] = service
			}
			if selection.TLS.PinSHA256 != "" {
				wantQ.Set("pcs", selection.TLS.PinSHA256)
				wantTLS["pinnedPeerCertSha256"] = selection.TLS.PinSHA256
			}
			if u.Scheme != "vless" || u.User.Username() != uuid || u.Host != net.JoinHostPort(host, strconv.Itoa(selection.Advertised.Port)) || !reflect.DeepEqual(u.Query(), wantQ) || (uri != "" && *row.URI != uri) {
				t.Fatalf("%s: incorrect same-member gRPC/TLS URI: %s", label, *row.URI)
			}
			uri = *row.URI
			switch format {
			case "raw":
				if got.Artifact.Content != uri+"\n" || got.Artifact.Filename != "xui-links.txt" || got.Artifact.MediaType != "text/plain; charset=utf-8" {
					t.Fatal("raw original bytes")
				}
			case "base64":
				if got.Artifact.Content != base64.StdEncoding.EncodeToString([]byte(uri+"\n")) || got.Artifact.Filename != "xui-subscription-base64.txt" || got.Artifact.MediaType != "text/plain; charset=utf-8" {
					t.Fatal("Base64 differs from raw bytes")
				}
			case "xray_json":
				var actual any
				must(json.Unmarshal([]byte(got.Artifact.Content), &actual))
				expected := map[string]any{"inbounds": []any{map[string]any{"tag": "socks", "listen": "127.0.0.1", "port": float64(socksPort), "protocol": "socks", "settings": map[string]any{"auth": "noauth", "udp": true}}}, "outbounds": []any{map[string]any{"tag": "proxy", "protocol": "vless", "settings": map[string]any{"address": host, "port": float64(selection.Advertised.Port), "id": uuid, "encryption": "none"}, "streamSettings": map[string]any{"network": "grpc", "grpcSettings": wantGRPC, "security": "tls", "tlsSettings": wantTLS}}}}
				if !reflect.DeepEqual(actual, expected) || got.Artifact.Filename != "xui-xray-client.json" || got.Artifact.MediaType != "application/json" || !strings.HasSuffix(got.Artifact.Content, "\n") {
					t.Fatalf("%s: unexpected native client configuration: %s", label, got.Artifact.Content)
				}
			}
			write(label+"-"+got.Artifact.Filename, []byte(got.Artifact.Content))
		}
	}
	noArtifact := func(label, source, format, clientID string, selection domainexport.Selection, status, code, field string) {
		t.Helper()
		got := export(label, source, format, clientID, selection)
		if got.Artifact != nil || len(got.Rows) != 1 || got.Rows[0].URI != nil || got.Rows[0].Status != status {
			t.Fatalf("%s: must not produce an artifact: %+v", label, got)
		}
		for _, reason := range got.Rows[0].Reasons {
			if reason.Code == code && reason.Path == field {
				return
			}
		}
		t.Fatalf("%s: missing exact diagnostic: %+v", label, got.Rows[0].Reasons)
	}
	var last drafts.DraftView
	previous := bound.Version
	for _, tc := range []struct{ label, service, form string }{
		{"ordinary", serviceName, "form-grpc-tls-patch.json"},
		{"empty", "", "form-empty-grpc-tls-patch.json"},
		{"leading-slash", "/alder", "form-leading-slash-grpc-tls-patch.json"},
		{"whitespace", " alder ", "form-whitespace-grpc-tls-patch.json"},
	} {
		wantDoc := bound.Document
		wantDoc.Inbounds = append([]drafts.InboundConfig(nil), bound.Document.Inbounds...)
		wantDoc.Inbounds[0].Transport = transport.Config{Kind: transport.KindGRPC, GRPC: &transport.GRPCSettings{ServiceName: tc.service}}
		saved := patch(fixture(tc.form, map[string]any{"inbounds": wantDoc.Inbounds, "outbounds": wantDoc.Outbounds}), tc.label+"-save")
		if saved.Version != previous+1 || !reflect.DeepEqual(saved.Document, wantDoc) || saved.LastAppliedRevision != "" {
			t.Fatalf("%s: gRPC transition did not preserve the exact bound TLS document", tc.label)
		}
		previous = saved.Version
		last = get(tc.label + "-read")
		if !reflect.DeepEqual(last.Draft, saved) || !reflect.DeepEqual(last.NodeClients, original.NodeClients) {
			t.Fatal("exact saved draft or Binding lost")
		}
		if tc.label == "ordinary" || tc.label == "empty" {
			must(closeControllerConnectionManager(controller))
			must(db.Close())
			db, controller, router = open()
			if !reflect.DeepEqual(get(tc.label+"-reopen"), last) {
				t.Fatal("same SQLite/key reopen changed saved draft or identities")
			}
			wire, err := json.Marshal(last)
			must(err)
			write(tc.label+"-draft-view.json", wire)
			if tc.label == "ordinary" {
				write("draft-view.json", wire) // existing XrayPage proof input
			}
		}
		compiled := compile(tc.label + "-compile")
		nativeIn["transport"] = map[string]any{"type": "grpc", "service_name": tc.service}
		if !reflect.DeepEqual(compiled.Config, rawCompiled.Config) || !reflect.DeepEqual(compiled.ClientIdentities, rawCompiled.ClientIdentities) || !reflect.DeepEqual(compiled.InboundBindings, rawCompiled.InboundBindings) || !reflect.DeepEqual(compiled.OutboundIdentities, rawCompiled.OutboundIdentities) {
			t.Fatal("only the explicit native gRPC transport should differ from bound RAW TLS")
		}
		frozen, err := controller.Services.DraftCompiler.(*drafts.PreviewService).CompileFrozen(ctx, node.ID)
		must(err)
		if !bytes.Equal(compiled.JSON, frozen.Compiled.JSON) || !reflect.DeepEqual(frozen.Draft, saved) {
			t.Fatal("compiled bytes or source differ from the same saved Frozen")
		}
		write(tc.label+"-compiled.json", compiled.JSON)
		pairedLabel := tc.label + "-paired"
		if tc.label == "ordinary" {
			pairedLabel = "paired" // existing XrayPage proof input
		}
		checkTarget(pairedLabel, compiled, 200, true, "xui-sing-box-check:passed\n", 0)
		if server != nil && tc.label == "ordinary" {
			keyFile := filepath.Join(proofDir, "node-root", keyPath)
			wrongKey := filepath.Join(filepath.Dir(keyFile), "wrong.key")
			must(os.Rename(keyFile, keyFile+".original"))
			must(os.Rename(wrongKey, keyFile))
			checkTarget("wrong-key", compiled, 200, false, "xui-sing-box-check:rejected\n", 0)
			must(os.Rename(keyFile, wrongKey))
			must(os.Rename(keyFile+".original", keyFile))
			binary := filepath.Join(proofDir, "node-root/opt/xui/cores/sing-box/1.14.4/sing-box")
			must(os.Rename(binary, binary+".original"))
			checkTarget("missing-binary", compiled, 503, false, "", 2)
			must(os.Rename(binary+".original", binary))
			checkTarget("restored", compiled, 200, true, "xui-sing-box-check:passed\n", 0)
		}
		db.SetMaxOpenConns(1)
		_, err = db.Exec("PRAGMA query_only=ON")
		must(err)
		if tc.label == "ordinary" || tc.label == "empty" {
			checkExports(tc.label+"-manual-pin", tc.service, selectedID, selectedUUID, "127.0.0.1", publicName, manual, saved, formats...)
			boundSelection := domainexport.Selection{NodeID: node.ID, InboundID: inboundID, EndpointSource: "hostname_binding", Advertised: domainexport.Advertised{Port: 46497}}
			checkExports(tc.label+"-bound-other", tc.service, otherID, otherUUID, publicName, publicName, boundSelection, saved, formats...)
			noPin := manual
			noPin.TLS.PinSHA256 = ""
			checkExports(tc.label+"-manual-no-pin", tc.service, selectedID, selectedUUID, "127.0.0.1", publicName, noPin, saved, "xray_json")
			wrongPin := manual
			wrongPin.TLS.PinSHA256 = strings.Repeat("a", 64)
			if wrongPin.TLS.PinSHA256 == pin {
				t.Fatal("negative pin equals selected leaf")
			}
			checkExports(tc.label+"-manual-wrong-pin", tc.service, selectedID, selectedUUID, "127.0.0.1", publicName, wrongPin, saved, "xray_json")
			for _, format := range formats {
				noArtifact(tc.label+"-no-applied", "applied", format, selectedID, manual, "blocked", "no_applied_revision", "")
				missingName := noPin
				missingName.TLS.ServerName = ""
				noArtifact(tc.label+"-missing-name", "saved_draft", format, selectedID, missingName, "blocked", "server_name_required", "")
				trimmedName := noPin
				trimmedName.TLS.ServerName = " " + publicName + "\t"
				noArtifact(tc.label+"-nonliteral-name", "saved_draft", format, selectedID, trimmedName, "unsupported", "unsupported_parameter", "selection.tls.server_name")
			}
		} else {
			for _, format := range formats {
				noArtifact(tc.label, "saved_draft", format, selectedID, manual, "unsupported", "unsupported_parameter", "compiled.inbounds[0].transport.service_name")
			}
		}
		_, err = db.Exec("PRAGMA query_only=OFF")
		must(err)
		if !reflect.DeepEqual(get(tc.label+"-after-export"), last) {
			t.Fatal("validate/export changed the saved source or Binding")
		}
	}
	if server != nil {
		observations, err := json.MarshalIndent(server.observed(), "", "  ")
		must(err)
		write("ssh-observations.json", observations)
	}
	// The original current eligibility is independent of the saved TLS source.
	// Explicitly disable the other synthetic Client B, restore an exportable
	// service name, then check that the same member is still blocked.
	validDoc := bound.Document
	validDoc.Inbounds = append([]drafts.InboundConfig(nil), bound.Document.Inbounds...)
	validDoc.Inbounds[0].Transport = transport.Config{Kind: transport.KindGRPC, GRPC: &transport.GRPCSettings{ServiceName: serviceName}}
	patch(map[string]any{"inbounds": validDoc.Inbounds}, "restore-ordinary")
	last = get("restored-ordinary-read")
	policies = storetraffic.NewRepository(db)
	otherPolicy.Enabled = false
	otherPolicy, err = policies.PutClientPolicy(ctx, otherPolicy)
	must(err)
	for _, format := range formats {
		noArtifact("disabled-other", "saved_draft", format, otherID, manual, "blocked", "center_client_disabled", "")
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("POST", nodeURL+"/push", strings.NewReader(`{}`)))
	write("push-response.json", w.Body.Bytes())
	if w.Code != 503 || !strings.Contains(w.Body.String(), "sing-box 业务下发暂不可用") {
		t.Fatalf("original Push gate changed: %d %s", w.Code, w.Body.String())
	}
	if !reflect.DeepEqual(get("after-check-export-push"), last) || !reflect.DeepEqual(last.NodeClients, original.NodeClients) {
		t.Fatal("read/check/export or Push changed saved draft or identity")
	}
	gotTrust, err := controller.nodeRepository.ReadSSHTrust(ctx, node.ID)
	must(err)
	gotA, err := policies.GetNodeQuota(ctx, node.ID)
	must(err)
	gotB, err := policies.GetClientPolicy(ctx, selectedID)
	must(err)
	gotOtherB, err := policies.GetClientPolicy(ctx, otherID)
	must(err)
	if gotTrust != trust || !reflect.DeepEqual(gotA, nodePolicy) || !reflect.DeepEqual(gotB, clientPolicy) || !reflect.DeepEqual(gotOtherB, otherPolicy) {
		t.Fatal("SSH trust or A/B policy changed")
	}
	for _, table := range []string{"node_revisions", "tasks"} {
		var count int
		must(db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count))
		if count != 0 {
			t.Fatalf("%s has %d rows", table, count)
		}
	}
	t.Log("same SQLite/key, exact gRPC nonempty/empty names, two actual Bindings and TLS source, unsupported literal names, original Push503, A/B/trust and zero revisions/Tasks")
}
