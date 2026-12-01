//go:build linux

package app

import (
	"bytes"
	"context"
	"crypto/rand"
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
	"github.com/wcyws/xui/internal/controller/nodes"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

// Normal persisted inputs through the production router, not a hand-built
// native config. The opt-in proof uses the actual ordinary form submission
// and two fresh authenticated SSH target filesystems, then keeps the exact
// compile and download bytes for the isolated fixed official consumers.
func TestBuildControllerSingBoxHY2DraftAndExport(t *testing.T) {
	const (
		inboundID    = "inbound-1"
		selectedID   = "w2298-amber"
		selectedUUID = "03002759-1655-4d37-869b-95b5cfdb9a61"
		selectedAuth = "Cedar-2298:%41+@/?# 山谷/蓝"
		selectedStat = "opaque-stat-2298-amber"
		otherID      = "w2298-indigo"
		otherUUID    = "cd785ee9-5c85-42b9-8bc3-4f0d87e64876"
		otherAuth    = "Indigo-2298:不同+%40"
		otherStat    = "opaque-stat-2298-indigo"
		publicName   = "cedar-2298.example.test"
		certPath     = "/srv/w07-2298-cedar/leaf.crt"
		keyPath      = "/srv/w07-2298-cedar/leaf.key"
	)
	ctx := context.Background()
	proofDir := os.Getenv("XUI_HY2_PROOF_DIR")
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
	read := func(name string) []byte {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(proofDir, name))
		must(err)
		return b
	}
	write := func(name string, b []byte) {
		t.Helper()
		if proofDir != "" {
			must(os.WriteFile(filepath.Join(proofDir, name), b, 0600))
		}
	}
	cfg := ControllerConfig{DatabasePath: filepath.Join(dir, "controller.db"), DatabaseBusyTimeout: time.Second, SecretKeyFile: filepath.Join(dir, "secret-key")}
	secret := make([]byte, 32)
	_, err := rand.Read(secret)
	must(err)
	must(os.WriteFile(cfg.SecretKeyFile, []byte(base64.StdEncoding.EncodeToString(secret)), 0600))
	open := func() (*sql.DB, *Controller, http.Handler) {
		t.Helper()
		db, err := OpenControllerDB(ctx, cfg)
		must(err)
		_, err = RunControllerMigrations(ctx, db)
		must(err)
		codec, err := LoadControllerSecretCodec(cfg)
		must(err)
		c, err := BuildController(Dependencies{DB: db, SecretCodec: codec, SPA: http.NotFoundHandler(), HTTPServer: &buildControllerServer{}})
		must(err)
		return db, c, httpapi.BuildRouter(c.Services)
	}
	db, controller, router := open()
	defer func() { _ = closeControllerConnectionManager(controller); _ = db.Close() }()
	type reply struct {
		OK    bool             `json:"ok"`
		Data  json.RawMessage  `json:"data"`
		Error *common.APIError `json:"error"`
	}
	call := func(method, path string, input any, status int, label string) reply {
		t.Helper()
		var body []byte
		if input != nil {
			body, err = json.Marshal(input)
			must(err)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, path, bytes.NewReader(body)))
		var got reply
		must(json.Unmarshal(w.Body.Bytes(), &got))
		if label != "" {
			write(label+"-response.json", w.Body.Bytes())
			if input != nil {
				write(label+"-request.json", body)
			}
		}
		if w.Code != status || got.OK != (status == 200) {
			t.Fatalf("%s %s %s: HTTP %d, want %d: %s", label, method, path, w.Code, status, w.Body.String())
		}
		if label != "" {
			t.Logf("%s: HTTP %d", label, w.Code)
		}
		return got
	}
	type nodeTarget struct {
		id, credential, path string
		server               *targetCheckSSH
		trust                nodes.SSHTrustSnapshot
	}
	var targets []nodeTarget
	for i, alias := range []string{"Cedar 2298", "Juniper 2298"} {
		password := "w2298-synthetic-ssh-" + alias
		var server *targetCheckSSH
		var sshPort int
		if proofDir != "" {
			root := []string{"node-root", "wrong-root"}[i]
			server = startTargetCheckSSHWithPassword(t, filepath.Join(proofDir, root), strings.TrimSuffix(string(read("expected-fixed-command.txt")), "\n"), password)
			sshPort = server.listener.Addr().(*net.TCPAddr).Port
		} else {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			must(err)
			sshPort = listener.Addr().(*net.TCPAddr).Port
			must(listener.Close())
		}
		var cred, node struct {
			ID string `json:"id"`
		}
		must(json.Unmarshal(call("POST", "/api/v1/credentials", map[string]string{"name": alias, "type": "password", "username": "root", "secret": password}, 200, "").Data, &cred))
		must(json.Unmarshal(call("POST", "/api/v1/nodes", map[string]any{"alias": alias, "host": "127.0.0.1", "port": sshPort, "credential": cred.ID}, 200, "").Data, &node))
		path := "/api/v1/nodes/" + node.ID
		var savedTrust nodes.SSHTrustSnapshot
		if server != nil {
			var report struct{ DNS, Connect, Auth, Command bool }
			must(json.Unmarshal(call("POST", path+"/test-ssh", struct{}{}, 200, []string{"paired-ssh", "wrong-ssh"}[i]).Data, &report))
			trust, err := controller.nodeRepository.ReadSSHTrust(ctx, node.ID)
			must(err)
			if !report.DNS || !report.Connect || !report.Auth || !report.Command || !trust.Confirmed || trust.Endpoint != server.listener.Addr().String() || trust.CredentialID != cred.ID {
				t.Fatal("normal persisted selected Node SSH authentication/trust was not established")
			}
			savedTrust = trust
		}
		targets = append(targets, nodeTarget{node.ID, cred.ID, path, server, savedTrust})
	}
	if proofDir != "" && (targets[0].trust.Key == targets[1].trust.Key || targets[0].trust.Endpoint == targets[1].trust.Endpoint) {
		t.Fatal("the two authenticated targets must have independent host keys and endpoints")
	}
	for _, member := range []struct{ id, uuid, auth, stat string }{
		{selectedID, selectedUUID, selectedAuth, selectedStat},
		{otherID, otherUUID, otherAuth, otherStat},
	} {
		call("POST", "/api/v1/clients", map[string]string{"id": member.id, "name": member.id, "email": member.id + "@example.test", "vless_uuid": member.uuid, "hy2_auth": member.auth, "xray_user_stat_identity": member.stat}, 200, "")
	}
	patch := func(target nodeTarget, input any, label string) drafts.Draft {
		t.Helper()
		var saved drafts.Draft
		must(json.Unmarshal(call("PATCH", target.path+"/draft", input, 200, label).Data, &saved))
		return saved
	}
	get := func(target nodeTarget, label string) drafts.DraftView {
		t.Helper()
		var view drafts.DraftView
		must(json.Unmarshal(call("GET", target.path+"/draft", nil, 200, label).Data, &view))
		return view
	}
	bind := func(target nodeTarget, id string, enabled bool) {
		call("POST", "/api/v1/clients/"+id+"/assign", map[string]any{"node_id": target.id, "inbound_ids": []string{inboundID}, "enabled": enabled}, 200, "")
	}
	// Literal ordinary form contract; the isolated run consumes the actual
	// production React component's local amendment rather than this fallback.
	input := json.RawMessage(`{"inbounds":[{"id":"inbound-1","tag":"cedar-quic","protocol":"hysteria2","listen":"127.0.0.1","port":47491,"default_outbound_id":"outbound-1","protocol_config":{"version":2},"transport":{"Kind":"hysteria","Hysteria":{"Version":2}},"security":{"Kind":"tls","TLS":{"Certificates":[{"certificateFile":"/srv/w07-2298-cedar/leaf.crt","keyFile":"/srv/w07-2298-cedar/leaf.key"}]}}}],"outbounds":[{"id":"outbound-1","tag":"cedar-direct","protocol":"freedom","freedom":{}}]}`)
	if proofDir != "" {
		input = json.RawMessage(read("form-hy2-patch.json"))
	}
	policies := storetraffic.NewRepository(db)
	nodePolicies := make(map[string]traffic.NodeQuotaPolicy)
	clientPolicies := make(map[string]traffic.GlobalClientPolicy)
	for i, target := range targets {
		patch(target, json.RawMessage(`{"core":{"core_type":"sing-box","target_version":"1.14.4","api_address":"127.0.0.1:47492"}}`), "")
		saved := patch(target, input, []string{"paired-save", "wrong-save"}[i])
		if saved.Document.Inbounds[0].Protocol != ir.ProtocolHysteria2 || saved.Document.Inbounds[0].Transport.Hysteria.Version != 2 || saved.Document.Inbounds[0].Transport.Hysteria.UDPIdleTimeout != 0 {
			t.Fatal("ordinary HY2 form's original typed inputs not preserved")
		}
		bind(target, selectedID, true)
		bind(target, otherID, true)
		policy, err := policies.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: target.id, QuotaBytes: 2298123, Mode: trafficpolicy.NodeUsageModeSumInOut})
		must(err)
		nodePolicies[target.id] = policy
	}
	for _, id := range []string{selectedID, otherID} {
		policy, err := policies.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: id, QuotaBytes: 2298456, Enabled: true})
		must(err)
		clientPolicies[id] = policy
	}
	paired, wrong := targets[0], targets[1]
	var provider certificates.ProviderView
	must(json.Unmarshal(call("POST", "/api/v1/cloudflare/providers", map[string]string{"name": "w2298-local-only", "zone_id": "local-fixture-zone", "token": "synthetic-only"}, 200, "").Data, &provider))
	var hostname certificates.Hostname
	must(json.Unmarshal(call("POST", "/api/v1/hostnames", map[string]string{"node_id": paired.id, "provider_id": provider.ID, "fqdn": publicName}, 200, "").Data, &hostname))
	var profile certificates.Profile
	must(json.Unmarshal(call("POST", "/api/v1/certificate-profiles", map[string]string{"name": "cedar-2298-profile", "hostname_id": hostname.ID, "ca_directory": "https://ca.example.test/directory", "certificate_path": certPath, "private_key_path": keyPath}, 200, "").Data, &profile))
	call("POST", paired.path+"/inbounds/"+inboundID+"/hostname-binding", map[string]any{"hostname_id": hostname.ID, "profile_id": profile.ID, "certificate_index": 0}, 200, "hostname-binding")
	before := get(paired, "saved-read")
	wrongBefore := get(wrong, "wrong-read")
	if len(before.NodeClients) != 2 || len(wrongBefore.NodeClients) != 2 || before.Draft.LastAppliedRevision != "" {
		t.Fatal("ordinary saved states and the two explicit member bindings are required")
	}
	must(closeControllerConnectionManager(controller))
	must(db.Close())
	db, controller, router = open()
	if !reflect.DeepEqual(get(paired, "reopen"), before) || !reflect.DeepEqual(get(wrong, "wrong-reopen"), wrongBefore) {
		t.Fatal("same DB/key reopen lost saved value or binding")
	}
	viewBytes, err := json.Marshal(before)
	must(err)
	write("draft-view.json", viewBytes)
	compile := func(target nodeTarget, label string) httpdrafts.CompileDraftResponse {
		t.Helper()
		var got httpdrafts.CompileDraftResponse
		must(json.Unmarshal(call("POST", target.path+"/draft/compile", struct{}{}, 200, label).Data, &got))
		if got.CoreType != "sing-box" || got.TargetVersion != "1.14.4" || !got.Validation.Valid {
			t.Fatal("expected fixed sing-box compilation")
		}
		return got
	}
	compiled := compile(paired, "ordinary-compile")
	frozen, err := controller.Services.DraftCompiler.(*drafts.PreviewService).CompileFrozen(ctx, paired.id)
	must(err)
	const native = `{"inbounds":[{"type":"hysteria2","tag":"cedar-quic","listen":"127.0.0.1","listen_port":47491,"users":[{"name":"opaque-stat-2298-amber","password":"Cedar-2298:%41+@/?# 山谷/蓝"},{"name":"opaque-stat-2298-indigo","password":"Indigo-2298:不同+%40"}],"udp_timeout":"60s","tls":{"enabled":true,"certificate_path":"/srv/w07-2298-cedar/leaf.crt","key_path":"/srv/w07-2298-cedar/leaf.key"}}],"outbounds":[{"type":"direct","tag":"cedar-direct"}],"route":{"final":"cedar-direct"},"experimental":{"clash_api":{"external_controller":"127.0.0.1:47492"}}}`
	var want, actual any
	must(json.Unmarshal([]byte(native), &want))
	must(json.Unmarshal(compiled.JSON, &actual))
	if !reflect.DeepEqual(want, actual) || !reflect.DeepEqual(want, compiled.Config) ||
		!reflect.DeepEqual(compiled.ClientIdentities, []compiler.ClientIdentity{{ClientID: selectedID, CoreEmail: selectedStat}, {ClientID: otherID, CoreEmail: otherStat}}) ||
		!reflect.DeepEqual(compiled.InboundBindings, []compiler.InboundBinding{{InboundID: inboundID, Tag: "cedar-quic", Protocol: "hysteria2", ClientIDs: []string{selectedID, otherID}}}) ||
		!reflect.DeepEqual(compiled.Trace["client"][selectedID], []string{"/inbounds/0/users/0"}) ||
		!reflect.DeepEqual(compiled.Trace["client"][otherID], []string{"/inbounds/0/users/1"}) ||
		!bytes.Equal(frozen.Compiled.JSON, compiled.JSON) || !reflect.DeepEqual(frozen.Draft, before.Draft) {
		t.Fatalf("ordinary HY2 native bytes, stable identities or same source mismatch: %s", compiled.JSON)
	}
	write("ordinary-compiled.json", compiled.JSON)
	wrongCompiled := compile(wrong, "wrong-compile")
	if !bytes.Equal(wrongCompiled.JSON, compiled.JSON) {
		t.Fatal("identical native input and two different target filesystems must yield identical compiled bytes")
	}
	checkTarget := func(target nodeTarget, label string, status int, valid bool, marker string, exit int) {
		t.Helper()
		if target.server == nil {
			return
		}
		prior := len(target.server.observed())
		got := call("POST", target.path+"/draft/validate", struct{}{}, status, label)
		if status == 200 {
			var report ir.ValidationReport
			must(json.Unmarshal(got.Data, &report))
			if report.Valid != valid || valid && !reflect.DeepEqual(report, compiled.Validation) ||
				!valid && (len(report.Findings) != 1 || report.Findings[0].Code != "singbox.config_rejected" || report.Findings[0].Path != "config") {
				t.Fatalf("%s: wrong actual official report: %+v", label, report)
			}
		} else if got.Error == nil || got.Error.Code != common.APIUnavailable || len(got.Data) != 0 && string(got.Data) != "null" {
			t.Fatal("unavailable must not yield an official report")
		}
		obs := target.server.observed()
		if len(obs) != prior+1 || obs[prior].SHA256 != sha256.Sum256(compiled.JSON) || obs[prior].Length != len(compiled.JSON) || obs[prior].Stdout != marker || obs[prior].Exit != exit || obs[prior].StderrBytes != 0 {
			t.Fatalf("%s: selected target did not consume exact native bytes/return safe outcome: %+v", label, obs[prior:])
		}
		t.Logf("%s: same native SSH stdin %x (%d bytes), exit=%d marker=%q", label, obs[prior].SHA256, obs[prior].Length, exit, marker)
	}
	checkTarget(paired, "paired", 200, true, "xui-sing-box-check:passed\n", 0)
	checkTarget(wrong, "wrong-key", 200, false, "xui-sing-box-check:rejected\n", 0)
	if proofDir != "" {
		binary := filepath.Join(proofDir, "node-root/opt/xui/cores/sing-box/1.14.4/sing-box")
		must(os.Rename(binary, binary+".retained"))
		checkTarget(paired, "missing-binary", 503, false, "", 2)
		must(os.Rename(binary+".retained", binary))
		checkTarget(paired, "restored-binary", 200, true, "xui-sing-box-check:passed\n", 0)
	}
	pin := strings.Repeat("d", 64)
	if proofDir != "" {
		pin = strings.TrimSpace(string(read("pin-sha256.txt")))
	}
	socksPort := 47493
	manual := domainexport.Selection{NodeID: paired.id, InboundID: inboundID, Advertised: domainexport.Advertised{Host: "127.0.0.1", Port: 47491}, TLS: domainexport.TLSInput{ServerName: publicName, PinSHA256: pin}}
	formats := []string{"raw", "base64", "xray_json"}
	export := func(label, source, format, clientID string, selected domainexport.Selection) domainexport.ExportResult {
		t.Helper()
		var result domainexport.ExportResult
		request := domainexport.ExportRequest{ClientID: clientID, Source: source, Format: format, Selection: []domainexport.Selection{selected}}
		if format == "xray_json" {
			request.LocalSOCKSPort = &socksPort
		}
		data := call("POST", "/api/v1/subscriptions/export", request, 200, label+"-"+format).Data
		must(json.Unmarshal(data, &result))
		for _, forbidden := range []string{certPath, keyPath, selectedUUID, otherUUID, selectedStat, otherStat} {
			if bytes.Contains(data, []byte(forbidden)) {
				t.Fatalf("%s: server path, UUID or statistic identity exposed", label)
			}
		}
		return result
	}
	checkFormats := func(label, clientID, auth, host string, selection domainexport.Selection, draftVersion int64, wantFormats ...string) {
		t.Helper()
		var link string
		for _, format := range wantFormats {
			got := export(label, "saved_draft", format, clientID, selection)
			if got.Artifact == nil || len(got.Rows) != 1 {
				t.Fatalf("%s %s: missing artifact: %+v", label, format, got.Rows)
			}
			row := got.Rows[0]
			if row.Status != "exportable" || row.Protocol != "hysteria2" || row.URI == nil || row.Source == nil || row.Source.Kind != "saved_draft" ||
				row.Source.DraftVersion != draftVersion || !row.Source.Unapplied || row.Source.RevisionID != nil || !row.Binding.Present || !row.Binding.Enabled || !row.Binding.Selected ||
				row.CenterB.Eligible == nil || !*row.CenterB.Eligible || row.CenterA == nil || row.CenterA.QuotaBytes != 2298123 ||
				row.Identity.ChangedSinceSource == nil || *row.Identity.ChangedSinceSource || row.Runtime.State != "unapplied" || row.Endpoint.AdvertisedHost != host {
				t.Fatalf("%s: wrong selected actual source/identity/eligibility: %+v", label, row)
			}
			u, err := url.Parse(*row.URI)
			must(err)
			wantQuery := url.Values{"sni": {publicName}, "alpn": {"h3"}, "insecure": {"0"}}
			wantTLS := map[string]any{"serverName": publicName, "alpn": []any{"h3"}}
			if selection.TLS.PinSHA256 != "" {
				wantQuery.Set("pinSHA256", selection.TLS.PinSHA256)
				wantTLS["pinnedPeerCertSha256"] = selection.TLS.PinSHA256
			}
			if u.Scheme != "hysteria2" || u.User.Username() != auth || u.Hostname() != host || u.Port() != "47491" ||
				!reflect.DeepEqual(u.Query(), wantQuery) || link != "" && *row.URI != link {
				t.Fatalf("%s: URI lost the original HY2 authentication/TLS parameters: %s", label, *row.URI)
			}
			link = *row.URI
			a := got.Artifact
			switch format {
			case "raw":
				if a.Content != link+"\n" || a.Filename != "xui-links.txt" || a.MediaType != "text/plain; charset=utf-8" {
					t.Fatal("raw must be the exact same URI and LF")
				}
			case "base64":
				if a.Content != base64.StdEncoding.EncodeToString([]byte(link+"\n")) || a.Filename != "xui-subscription-base64.txt" {
					t.Fatal("Base64 must encode the exact raw file")
				}
			case "xray_json":
				var cfg any
				must(json.Unmarshal([]byte(a.Content), &cfg))
				want := map[string]any{"inbounds": []any{map[string]any{"tag": "socks", "listen": "127.0.0.1", "port": float64(socksPort), "protocol": "socks", "settings": map[string]any{"auth": "noauth", "udp": true}}},
					"outbounds": []any{map[string]any{"tag": "proxy", "protocol": "hysteria", "settings": map[string]any{"version": float64(2), "address": host, "port": float64(47491)},
						"streamSettings": map[string]any{"network": "hysteria", "security": "tls", "hysteriaSettings": map[string]any{"version": float64(2), "auth": auth}, "tlsSettings": wantTLS}}}}
				if !reflect.DeepEqual(cfg, want) || a.Filename != "xui-xray-client.json" || a.MediaType != "application/json" || !strings.HasSuffix(a.Content, "\n") {
					t.Fatalf("%s: unexpected Xray client projection: %s", label, a.Content)
				}
			}
			if (clientID == selectedID && strings.Contains(a.Content, otherAuth)) || (clientID == otherID && strings.Contains(a.Content, selectedAuth)) {
				t.Fatal("unselected authentication exposed")
			}
			write(label+"-"+a.Filename, []byte(a.Content))
		}
	}
	checkFormats("manual-pin", selectedID, selectedAuth, "127.0.0.1", manual, before.Draft.Version, formats...)
	unpinned := manual
	unpinned.TLS.PinSHA256 = ""
	checkFormats("manual-no-pin", selectedID, selectedAuth, "127.0.0.1", unpinned, before.Draft.Version, formats...)
	bound := manual
	bound.EndpointSource = "hostname_binding"
	bound.Advertised.Host, bound.TLS.ServerName = "", ""
	checkFormats("hostname-binding", selectedID, selectedAuth, publicName, bound, before.Draft.Version, formats...)
	checkFormats("other-member", otherID, otherAuth, "127.0.0.1", manual, before.Draft.Version, "raw")
	wrongPin := manual
	wrongPin.TLS.PinSHA256 = strings.Repeat("e", 64)
	checkFormats("manual-wrong-pin", selectedID, selectedAuth, "127.0.0.1", wrongPin, before.Draft.Version, "raw", "xray_json")
	noArtifact := func(label, source, clientID, reason string, selection domainexport.Selection) {
		t.Helper()
		for _, format := range formats {
			got := export(label, source, format, clientID, selection)
			if got.Artifact != nil || len(got.Rows) != 1 || got.Rows[0].URI != nil || got.Rows[0].Status == "exportable" {
				t.Fatalf("%s: must not produce an attachment: %+v", label, got.Rows)
			}
			found := false
			for _, r := range got.Rows[0].Reasons {
				found = found || r.Code == reason
			}
			if !found {
				t.Fatalf("%s: required diagnostic %s: %+v", label, reason, got.Rows)
			}
		}
	}
	missingName := manual
	missingName.TLS.ServerName = ""
	noArtifact("missing-sni", "saved_draft", selectedID, "server_name_required", missingName)
	noArtifact("no-applied", "applied", selectedID, "no_applied_revision", manual)

	// Explicit 60 and the original zero default are the same native timeout.
	withTimeout := append([]drafts.InboundConfig(nil), before.Draft.Document.Inbounds...)
	h := *withTimeout[0].Transport.Hysteria
	h.UDPIdleTimeout = 60
	withTimeout[0].Transport.Hysteria = &h
	saved60 := patch(paired, map[string]any{"inbounds": withTimeout}, "explicit-60-save")
	if saved60.Document.Inbounds[0].Transport.Hysteria.UDPIdleTimeout != 60 || !bytes.Equal(compile(paired, "explicit-60-compile").JSON, compiled.JSON) {
		t.Fatal("explicit 60 must be preserved and compile to the identical native bytes")
	}
	// Unsupported saved carrier values remain saved, but cannot produce an
	// alternate native interpretation or a downloadable fallback.
	for _, tc := range []struct {
		field string
		edit  func(*drafts.InboundConfig)
	}{
		{"transport.Hysteria.UDPIdleTimeout", func(in *drafts.InboundConfig) { in.Transport.Hysteria.UDPIdleTimeout = 42 }},
		{"transport.Hysteria.Auth", func(in *drafts.InboundConfig) { in.Transport.Hysteria.Auth = "not-member-auth" }},
		{"transport.Raw", func(in *drafts.InboundConfig) { in.Transport.Raw = &transport.RawSettings{} }},
		{"transport.Hysteria.Masquerade", func(in *drafts.InboundConfig) {
			in.Transport.Hysteria.Masquerade = &transport.HysteriaMasqueradeSettings{}
		}},
		{"security.Kind", func(in *drafts.InboundConfig) { in.Security.Kind = "none" }},
		{"security.TLS.ALPN", func(in *drafts.InboundConfig) { in.Security.TLS.ALPN = []string{"h3"} }},
	} {
		original, err := json.Marshal(before.Draft.Document.Inbounds)
		must(err)
		var in []drafts.InboundConfig
		must(json.Unmarshal(original, &in))
		tc.edit(&in[0])
		saved := patch(paired, map[string]any{"inbounds": in}, "")
		if !reflect.DeepEqual(saved.Document.Inbounds, in) || !reflect.DeepEqual(get(paired, "").Draft, saved) {
			t.Fatalf("%s: unsupported carrier value was silently lost", tc.field)
		}
		got := call("POST", paired.path+"/draft/compile", struct{}{}, 400, "")
		if got.Error == nil || !strings.Contains(got.Error.Message, "inbounds[0]."+tc.field) {
			t.Fatalf("missing explicit %s compilation rejection: %+v", tc.field, got.Error)
		}
		if tc.field == "transport.Hysteria.UDPIdleTimeout" {
			rejected := call("POST", "/api/v1/subscriptions/export", domainexport.ExportRequest{ClientID: selectedID, Source: "saved_draft", Format: "raw", Selection: []domainexport.Selection{manual}}, 400, "unsupported-export")
			if len(rejected.Data) != 0 && string(rejected.Data) != "null" {
				t.Fatal("unsupported saved source returned an artifact")
			}
		}
	}
	restored := patch(paired, map[string]any{"inbounds": before.Draft.Document.Inbounds}, "restore-ordinary")
	bind(paired, otherID, false)
	one := compile(paired, "disabled-other-compile")
	if !reflect.DeepEqual(one.InboundBindings[0].ClientIDs, []string{selectedID}) || len(one.ClientIdentities) != 1 || bytes.Contains(one.JSON, []byte(otherStat)) {
		t.Fatal("disabled Binding became a native member")
	}
	noArtifact("disabled-other", "saved_draft", otherID, "binding_disabled", manual)
	// With one ordinary inbound, a valid non-selection is an empty list.
	// The existing preview rejects enabled dangling IDs before projection.
	call("POST", "/api/v1/clients/"+otherID+"/assign", map[string]any{"node_id": paired.id, "inbound_ids": []string{}, "enabled": true}, 200, "")
	if unselected := compile(paired, "unselected-other-compile"); !bytes.Equal(unselected.JSON, one.JSON) {
		t.Fatal("a Binding that does not contain this inbound became a native member")
	}
	noArtifact("unselected-other", "saved_draft", otherID, "binding_inbound_unassigned", manual)
	bind(paired, otherID, true)
	if !bytes.Equal(compile(paired, "restored-compile").JSON, compiled.JSON) {
		t.Fatal("original two enabled members not restored")
	}
	last := get(paired, "")
	if !reflect.DeepEqual(last.Draft, restored) || len(last.NodeClients) != 2 {
		t.Fatal("saved ordinary value and two Binding records must remain")
	}
	push := call("POST", paired.path+"/push", struct{}{}, 503, "push")
	if push.Error == nil || !strings.Contains(push.Error.Message, "sing-box 业务下发暂不可用") || !reflect.DeepEqual(get(paired, ""), last) || !reflect.DeepEqual(get(wrong, ""), wrongBefore) {
		t.Fatal("original no-apply gate or saved state changed")
	}
	policies = storetraffic.NewRepository(db)
	for _, target := range targets {
		gotA, err := policies.GetNodeQuota(ctx, target.id)
		must(err)
		if !reflect.DeepEqual(gotA, nodePolicies[target.id]) {
			t.Fatal("saved Node A changed")
		}
		if target.server != nil {
			trust, err := controller.nodeRepository.ReadSSHTrust(ctx, target.id)
			must(err)
			if trust != target.trust {
				t.Fatal("the original SSH trust changed")
			}
		}
	}
	for id, expected := range clientPolicies {
		gotB, err := policies.GetClientPolicy(ctx, id)
		must(err)
		if !reflect.DeepEqual(gotB, expected) {
			t.Fatal("saved Client B changed")
		}
	}
	for _, table := range []string{"node_revisions", "tasks"} {
		var count int
		must(db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count))
		if count != 0 {
			t.Fatalf("%s has %d unexpected records", table, count)
		}
	}
	finalView, err := json.Marshal(last)
	must(err)
	write("final-draft-view.json", finalView)
	t.Log("saved HY2 source, two original members and stable names, exact native bytes, three artifact formats, original Push503/zero business revisions and Tasks")
}

// Run in a separate test process after the opt-in proof. The previous
// Controller and SSH sessions are gone; the saved key and DB are the sole
// source, with no re-seeding, compile override or new applied revision.
func TestBuildControllerSingBoxHY2ReopenOnly(t *testing.T) {
	dir := os.Getenv("XUI_HY2_PROOF_DIR")
	if dir == "" {
		t.Skip("requires the preceding isolated #2298 proof")
	}
	ctx := context.Background()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	cfg := ControllerConfig{DatabasePath: filepath.Join(dir, "controller.db"), DatabaseBusyTimeout: time.Second, SecretKeyFile: filepath.Join(dir, "secret-key")}
	read, err := os.ReadFile(filepath.Join(dir, "final-draft-view.json"))
	must(err)
	var expected drafts.DraftView
	must(json.Unmarshal(read, &expected))
	native, err := os.ReadFile(filepath.Join(dir, "ordinary-compiled.json"))
	must(err)
	db, err := OpenControllerDB(ctx, cfg)
	must(err)
	defer db.Close()
	_, err = RunControllerMigrations(ctx, db)
	must(err)
	codec, err := LoadControllerSecretCodec(cfg)
	must(err)
	controller, err := BuildController(Dependencies{DB: db, SecretCodec: codec, SPA: http.NotFoundHandler(), HTTPServer: &buildControllerServer{}})
	must(err)
	defer closeControllerConnectionManager(controller)
	router := httpapi.BuildRouter(controller.Services)
	status, actual, apiErr := getDraftThroughRouter(t, router, expected.Draft.NodeID)
	if status != 200 || apiErr != nil || !reflect.DeepEqual(actual, expected) {
		t.Fatal("new process did not reopen the exact saved HY2 view")
	}
	status, compiled, apiErr := postDraftCompileThroughRouter(t, router, expected.Draft.NodeID)
	if status != 200 || apiErr != nil || !bytes.Equal(compiled.JSON, native) || actual.Draft.LastAppliedRevision != "" {
		t.Fatal("new process did not produce the exact saved native bytes")
	}
	t.Logf("new process PID %d same DB/key, saved version %d, native SHA256=%x, no applied revision", os.Getpid(), actual.Draft.Version, sha256.Sum256(native))
}
