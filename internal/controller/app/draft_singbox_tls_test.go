package app

import (
	"bytes"
	"context"
	"encoding/base64"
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
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/certificates"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/credentials"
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
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestBuildControllerSingBoxRAWTLSNodeReferences(t *testing.T) {
	ctx := context.Background()
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	controller, err := BuildController(deps)
	must(err)
	router := httpapi.BuildRouter(controller.Services)
	formProofDir := os.Getenv("XUI_TLS_PROOF_DIR")
	exportProofDir := os.Getenv("XUI_RAW_TLS_EXPORT_PROOF_DIR")
	proofDir := formProofDir
	if exportProofDir != "" {
		proofDir = exportProofDir
	}
	request := func(method, path string, body any, status int, evidence ...string) json.RawMessage {
		t.Helper()
		wire, err := json.Marshal(body)
		must(err)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, path, bytes.NewReader(wire)))
		if w.Code != status {
			t.Fatalf("%s %s: HTTP %d: %s", method, path, w.Code, w.Body.String())
		}
		if exportProofDir != "" && len(evidence) != 0 {
			must(os.WriteFile(filepath.Join(exportProofDir, evidence[0]+"-request.json"), wire, 0600))
			must(os.WriteFile(filepath.Join(exportProofDir, evidence[0]+"-response.json"), w.Body.Bytes(), 0600))
			t.Logf("%s HTTP %d", evidence[0], w.Code)
		}
		var envelope struct {
			OK    bool             `json:"ok"`
			Data  json.RawMessage  `json:"data"`
			Error *common.APIError `json:"error"`
		}
		must(json.Unmarshal(w.Body.Bytes(), &envelope))
		if status == http.StatusOK && !envelope.OK {
			t.Fatalf("%s %s: %s", method, path, w.Body.String())
		}
		if status == http.StatusBadRequest && (envelope.OK || envelope.Error == nil || envelope.Error.Code != common.APIInvalidArgument) {
			t.Fatalf("%s %s: expected INVALID_ARGUMENT: %s", method, path, w.Body.String())
		}
		return envelope.Data
	}
	pairDir := proofDir
	if pairDir == "" {
		pairDir = t.TempDir()
	}
	manualCert := filepath.Join(pairDir, "manual-aster.crt")
	manualKey := filepath.Join(pairDir, "manual-aster.key")
	boundCert := filepath.Join(pairDir, "bound-orchid.crt")
	boundKey := filepath.Join(pairDir, "bound-orchid.key")
	listenPort, apiPort, socksPort := 31891, 31892, 31893
	pin := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789ABCDEF"
	if exportProofDir != "" {
		// The local fixed-client proof supplies the actual leaf DER digest and
		// uses otherwise unused loopback ports. The export request supplies pin.
		wire, err := os.ReadFile(filepath.Join(exportProofDir, "pin-sha256.txt"))
		must(err)
		pin = strings.TrimSuffix(string(wire), "\n")
		var listeners []net.Listener
		for _, port := range []*int{&listenPort, &apiPort, &socksPort} {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			must(err)
			listeners = append(listeners, listener)
			*port = listener.Addr().(*net.TCPAddr).Port
		}
		for _, listener := range listeners {
			must(listener.Close())
		}
	}
	apiAddress := fmt.Sprintf("127.0.0.1:%d", apiPort)
	const (
		inboundID    = "inbound-1"
		inboundTag   = "orchid-raw-2289"
		outboundTag  = "orchid-direct-2289"
		publicName   = "orchid-2289.example.test"
		selectedID   = "tls2289-indigo"
		selectedUUID = "ec17f2d2-4ff8-4c56-9cdd-bb6aa7f99974"
		selectedName = "tls2289-stat-indigo"
		otherID      = "tls2289-apricot"
		otherUUID    = "0684d430-1f5f-4399-b88d-032fd8cf70fc"
		otherName    = "tls2289-stat-apricot"
	)
	write := func(name string, value any) {
		t.Helper()
		if proofDir != "" {
			wire, err := json.MarshalIndent(value, "", "  ")
			must(err)
			must(os.WriteFile(filepath.Join(proofDir, name), wire, 0600))
		}
	}
	fixture := func(name string, fallback any) any {
		t.Helper()
		if formProofDir == "" {
			return fallback
		}
		wire, err := os.ReadFile(filepath.Join(formProofDir, name))
		must(err)
		return json.RawMessage(wire)
	}
	credential, err := controller.Services.CredentialCreator.CreateCredential(ctx, credentials.CreateCredentialInput{
		Name: "tls2289-synthetic", Type: credentials.CredentialKindPassword, Username: "fixture", Secret: []byte("local-fixture-not-a-secret"),
	})
	must(err)
	// The saved-draft exporter can observe the Node. There is no SSH server
	// or real Node behind this closed loopback port.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	must(err)
	sshPort := listener.Addr().(*net.TCPAddr).Port
	must(listener.Close())
	node, err := controller.Services.NodeCreator.CreateNode(ctx, nodes.CreateNodeInput{
		Alias: "orchid-tls2289", Host: "127.0.0.1", Port: sshPort, Credential: credential.ID,
	})
	must(err)
	draftURL := "/api/v1/nodes/" + node.ID + "/draft"
	patch := func(body any) drafts.Draft {
		t.Helper()
		var saved drafts.Draft
		must(json.Unmarshal(request(http.MethodPatch, draftURL, body, http.StatusOK), &saved))
		return saved
	}
	patch(json.RawMessage(fmt.Sprintf(`{"core":{"core_type":"sing-box","target_version":"1.14.4","api_address":%q}}`, apiAddress)))
	rawPatch := json.RawMessage(fmt.Sprintf(`{"inbounds":[{"id":"inbound-1","tag":"orchid-raw-2289","protocol":"vless","port":%d,"protocol_config":{"decryption":"none"},"transport":{"Kind":"raw","Raw":{}},"security":{"Kind":"none"},"listen":"127.0.0.1","default_outbound_id":"outbound-1"}],"outbounds":[{"id":"outbound-1","tag":"orchid-direct-2289","protocol":"freedom","freedom":{}}]}`, listenPort))
	raw := patch(fixture("form-raw-patch.json", rawPatch))
	for _, member := range []clients.GlobalClient{
		{ID: selectedID, Name: "Indigo", Email: "indigo@orchid.example.test", VLESSUUID: selectedUUID, HY2Auth: "fixture-indigo", XrayUserStatIdentity: selectedName},
		{ID: otherID, Name: "Apricot", Email: "apricot@orchid.example.test", VLESSUUID: otherUUID, HY2Auth: "fixture-apricot", XrayUserStatIdentity: otherName},
	} {
		_, err := controller.Services.ClientCreator.CreateClient(ctx, member)
		must(err)
		_, err = controller.Services.ClientAssigner.AssignClientToNode(ctx, clients.NodeClientBinding{
			NodeID: node.ID, ClientID: member.ID, InboundIDs: []string{inboundID}, Enabled: true,
		})
		must(err)
	}
	policies := storetraffic.NewRepository(db)
	nodePolicy, err := policies.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: node.ID, QuotaBytes: 12345, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(err)
	clientPolicy, err := policies.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: selectedID, QuotaBytes: 54321, Enabled: true})
	must(err)
	status, original, apiErr := getDraftThroughRouter(t, router, node.ID)
	if status != 200 || apiErr != nil || !reflect.DeepEqual(original.Draft, raw) || len(original.NodeClients) != 2 {
		t.Fatalf("original RAW: %d %#v %#v", status, original, apiErr)
	}
	status, rawReport, apiErr := postDraftValidateThroughRouter(t, router, node.ID)
	if !(status == 200 && rawReport.Valid && apiErr == nil) &&
		!(status == 503 && apiErr != nil && apiErr.Code == common.APIUnavailable && strings.Contains(apiErr.Message, "official sing-box 1.14.4 checker is unavailable")) {
		t.Fatalf("ordinary None must retain the original checker boundary: %d %#v %#v", status, rawReport, apiErr)
	}
	t.Logf("production RAW None Validate: HTTP %d, valid=%t (original checker boundary)", status, rawReport.Valid)
	wantNative := func(cert, key string) map[string]any {
		return map[string]any{
			"inbounds": []any{map[string]any{"type": "vless", "tag": inboundTag, "listen": "127.0.0.1", "listen_port": float64(listenPort),
				"users": []any{map[string]any{"name": otherName, "uuid": otherUUID}, map[string]any{"name": selectedName, "uuid": selectedUUID}},
				"tls":   map[string]any{"enabled": true, "certificate_path": cert, "key_path": key}}},
			"outbounds":    []any{map[string]any{"type": "direct", "tag": outboundTag}},
			"route":        map[string]any{"final": outboundTag},
			"experimental": map[string]any{"clash_api": map[string]any{"external_controller": apiAddress}},
		}
	}
	compile := func(saved drafts.Draft, cert, key, name string) {
		t.Helper()
		status, got, apiErr := postDraftCompileThroughRouter(t, router, node.ID)
		if status != 200 || apiErr != nil {
			t.Fatalf("%s Compile: %d %#v", name, status, apiErr)
		}
		if got.CoreType != "sing-box" || got.TargetVersion != "1.14.4" || !got.Validation.Valid || !reflect.DeepEqual(got.Config, wantNative(cert, key)) ||
			!reflect.DeepEqual(got.ClientIdentities, []compiler.ClientIdentity{{ClientID: otherID, CoreEmail: otherName}, {ClientID: selectedID, CoreEmail: selectedName}}) ||
			!reflect.DeepEqual(got.InboundBindings, []compiler.InboundBinding{{InboundID: inboundID, Tag: inboundTag, Protocol: "vless", ClientIDs: []string{otherID, selectedID}}}) ||
			!reflect.DeepEqual(got.OutboundIdentities, []compiler.OutboundIdentity{{OutboundID: "outbound-1", Tag: outboundTag, Protocol: "direct"}}) {
			t.Fatalf("%s native/mappings: %#v", name, got)
		}
		frozen, err := controller.Services.DraftCompiler.(*drafts.PreviewService).CompileFrozen(ctx, node.ID)
		must(err)
		if !bytes.Equal(got.JSON, frozen.Compiled.JSON) || !reflect.DeepEqual(frozen.Draft, saved) {
			t.Fatal("HTTP native bytes differ from the Frozen provider or source Draft")
		}
		if proofDir != "" {
			must(os.WriteFile(filepath.Join(proofDir, name+"-compiled.json"), frozen.Compiled.JSON, 0600))
			write(name+"-compile-response.json", got)
		}
		t.Logf("%s: Compile 200 with exact native TLS paths, no transport/server_name, stable identities, direct and loopback", name)
	}
	doc := raw.Document
	doc.Inbounds = append([]drafts.InboundConfig(nil), doc.Inbounds...)
	doc.Inbounds[0].Security = security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{Certificates: []security.TLSCertificate{{CertificateFile: manualCert, KeyFile: manualKey}}}}
	tls := patch(fixture("form-tls-patch.json", map[string]any{"inbounds": doc.Inbounds}))
	if tls.Version != raw.Version+1 || !reflect.DeepEqual(tls.Document, doc) {
		t.Fatalf("TLS Save did not retain the exact typed reference: %#v", tls)
	}
	compile(tls, manualCert, manualKey, "manual-tls")

	exportRequest := func(source, format string, selection domainexport.Selection) domainexport.ExportRequest {
		return domainexport.ExportRequest{ClientID: selectedID, Source: source, Format: format, LocalSOCKSPort: &socksPort, Selection: []domainexport.Selection{selection}}
	}
	exportResult := func(name, source, format string, selection domainexport.Selection) domainexport.ExportResult {
		t.Helper()
		var got domainexport.ExportResult
		data := request(http.MethodPost, "/api/v1/subscriptions/export", exportRequest(source, format, selection), http.StatusOK, name+"-"+format)
		must(json.Unmarshal(data, &got))
		// Neither the server's certificate files nor the other member's
		// authentication or statistics identity belongs in this response.
		for _, forbidden := range []string{manualCert, manualKey, boundCert, boundKey, otherUUID, otherName, selectedName, "fixture-indigo", "fixture-apricot", "synthetic-token-only", "local-fixture-not-a-secret"} {
			if bytes.Contains(data, []byte(forbidden)) {
				t.Fatalf("%s %s exposed non-client data", name, format)
			}
		}
		return got
	}
	bindingSelection := domainexport.Selection{NodeID: node.ID, InboundID: inboundID, EndpointSource: "hostname_binding", Advertised: domainexport.Advertised{Port: 41891}}
	expectNoArtifact := func(name, source, format string, selection domainexport.Selection, status, code, path string) domainexport.Row {
		t.Helper()
		got := exportResult(name, source, format, selection)
		if got.Artifact != nil || len(got.Rows) != 1 || got.Rows[0].URI != nil || got.Rows[0].Status != status {
			t.Fatalf("%s %s must not give an artifact: %#v", name, format, got)
		}
		for _, reason := range got.Rows[0].Reasons {
			if reason.Code == code && reason.Path == path {
				return got.Rows[0]
			}
		}
		t.Fatalf("%s %s did not preserve %s at %s: %#v", name, format, code, path, got.Rows[0].Reasons)
		return domainexport.Row{}
	}
	expectNoArtifact("binding-missing", "saved_draft", "raw", bindingSelection, "blocked", "hostname_binding_missing", "")

	var provider certificates.ProviderView
	must(json.Unmarshal(request("POST", "/api/v1/cloudflare/providers", map[string]string{"name": "orchid-fixture", "zone_id": "synthetic-zone", "token": "synthetic-token-only"}, 200), &provider))
	var hostname certificates.Hostname
	must(json.Unmarshal(request("POST", "/api/v1/hostnames", map[string]string{"node_id": node.ID, "provider_id": provider.ID, "fqdn": publicName}, 200), &hostname))
	var profile certificates.Profile
	must(json.Unmarshal(request("POST", "/api/v1/certificate-profiles", map[string]string{"name": "orchid-profile", "hostname_id": hostname.ID, "ca_directory": "https://ca.example.test/directory", "certificate_path": boundCert, "private_key_path": boundKey}, 200), &profile))
	var bound drafts.Draft
	must(json.Unmarshal(request("POST", "/api/v1/nodes/"+node.ID+"/inbounds/"+inboundID+"/hostname-binding", map[string]any{"hostname_id": hostname.ID, "profile_id": profile.ID, "certificate_index": 0}, 200), &bound))
	doc.Inbounds[0].AdvertisedAddress = publicName
	doc.Inbounds[0].Security.TLS.ServerName = publicName
	doc.Inbounds[0].Security.TLS.Certificates[0].CertificateFile = boundCert
	doc.Inbounds[0].Security.TLS.Certificates[0].KeyFile = boundKey
	if bound.Version != tls.Version+1 || !reflect.DeepEqual(bound.Document, doc) || bound.LastAppliedRevision != "" {
		t.Fatalf("hostname binding changed more than its exact fields: %#v", bound)
	}

	// Close and reopen the same actual SQLite file, then compose the same router.
	var seq int
	var dbName, dbPath string
	must(db.QueryRow("PRAGMA database_list").Scan(&seq, &dbName, &dbPath))
	must(db.Close())
	db, err = OpenControllerDB(ctx, ControllerConfig{DatabasePath: dbPath, DatabaseBusyTimeout: time.Second})
	must(err)
	defer db.Close()
	deps.DB = db
	controller, err = BuildController(deps)
	must(err)
	router = httpapi.BuildRouter(controller.Services)
	status, reopened, apiErr := getDraftThroughRouter(t, router, node.ID)
	if status != 200 || apiErr != nil || !reflect.DeepEqual(reopened.Draft, bound) || !reflect.DeepEqual(reopened.NodeClients, original.NodeClients) {
		t.Fatalf("same database reopen: %d %#v %#v", status, reopened, apiErr)
	}
	write("tls-bound-draft-view.json", reopened)
	compile(bound, boundCert, boundKey, "bound-tls")
	status, report, apiErr := postDraftValidateThroughRouter(t, router, node.ID)
	if status != 503 || apiErr == nil || apiErr.Code != common.APIUnavailable || !strings.Contains(apiErr.Message, "目标节点") || !strings.Contains(apiErr.Message, "未") || !strings.Contains(apiErr.Message, "官方校验") || !reflect.DeepEqual(report, ir.ValidationReport{}) {
		t.Fatalf("TLS Validate must report unavailable at the Node boundary, not checker rejection/success: %d %#v %#v", status, report, apiErr)
	}
	t.Logf("production TLS Validate: %d %s (zero report)", status, apiErr.Message)
	write("tls-validate-error.json", apiErr)

	// Exercise the same real providers on a query-only connection. Saving,
	// compilation and explicit binding above are normal independent operations.
	db.SetMaxOpenConns(1)
	_, err = db.Exec("PRAGMA query_only=ON")
	must(err)
	assertTLSExport := func(name string, selection domainexport.Selection, wantHost, wantName string, formats ...string) {
		t.Helper()
		wantURI := "vless://" + selectedUUID + "@" + net.JoinHostPort(wantHost, fmt.Sprint(selection.Advertised.Port)) + "?encryption=none&fp=chrome"
		wantTLS := map[string]any{"serverName": wantName, "fingerprint": "chrome"}
		if selection.TLS.PinSHA256 != "" {
			wantURI += "&pcs=" + selection.TLS.PinSHA256
			wantTLS["pinnedPeerCertSha256"] = selection.TLS.PinSHA256
		}
		wantURI += "&security=tls&sni=" + wantName + "&type=tcp#orchid-tls2289%20%2F%20inbound-1"
		for _, format := range formats {
			got := exportResult(name, "saved_draft", format, selection)
			if got.Artifact == nil || len(got.Rows) != 1 {
				t.Fatalf("%s %s did not produce the selected ordinary TLS artifact: %#v", name, format, got)
			}
			row := got.Rows[0]
			if row.Status != "exportable" || row.URI == nil || *row.URI != wantURI || row.Source == nil || row.Source.Kind != "saved_draft" || row.Source.DraftVersion != bound.Version || !row.Source.Unapplied || row.Source.RevisionID != nil ||
				!row.Binding.Present || !row.Binding.Enabled || !row.Binding.Selected || row.CenterB.Eligible == nil || !*row.CenterB.Eligible || row.CenterA == nil || row.CenterA.QuotaBytes != nodePolicy.QuotaBytes ||
				row.Identity.ChangedSinceSource == nil || *row.Identity.ChangedSinceSource || row.InboundID != inboundID || row.Runtime.State != "unapplied" || len(row.Reasons) != 0 ||
				row.Endpoint.AdvertisedHost != wantHost || row.Endpoint.AdvertisedPort != selection.Advertised.Port || row.Endpoint.ListenPort == nil || *row.Endpoint.ListenPort != listenPort {
				t.Fatalf("%s %s did not preserve the selected source, endpoint and eligibility: %#v", name, format, row)
			}
			switch format {
			case "raw":
				if got.Artifact.Filename != "xui-links.txt" || got.Artifact.MediaType != "text/plain; charset=utf-8" || got.Artifact.Content != wantURI+"\n" {
					t.Fatalf("%s TLS raw artifact: %#v", name, got.Artifact)
				}
			case "base64":
				if got.Artifact.Filename != "xui-subscription-base64.txt" || got.Artifact.MediaType != "text/plain; charset=utf-8" || got.Artifact.Content != base64.StdEncoding.EncodeToString([]byte(wantURI+"\n")) {
					t.Fatalf("%s TLS Base64 artifact: %#v", name, got.Artifact)
				}
			case "xray_json":
				var actual any
				must(json.Unmarshal([]byte(got.Artifact.Content), &actual))
				expected := map[string]any{
					"inbounds":  []any{map[string]any{"tag": "socks", "listen": "127.0.0.1", "port": float64(socksPort), "protocol": "socks", "settings": map[string]any{"auth": "noauth", "udp": true}}},
					"outbounds": []any{map[string]any{"tag": "proxy", "protocol": "vless", "settings": map[string]any{"address": wantHost, "port": float64(selection.Advertised.Port), "id": selectedUUID, "encryption": "none"}, "streamSettings": map[string]any{"network": "raw", "security": "tls", "tlsSettings": wantTLS}}},
				}
				if got.Artifact.Filename != "xui-xray-client.json" || got.Artifact.MediaType != "application/json" || !reflect.DeepEqual(actual, expected) || !strings.HasSuffix(got.Artifact.Content, "\n") || strings.HasSuffix(got.Artifact.Content, "\n\n") {
					t.Fatalf("%s TLS native artifact: %#v", name, got.Artifact)
				}
			}
			write(name+"-export-"+format+".json", got)
			if exportProofDir != "" {
				// Save the returned content byte-for-byte, not a reconstructed JSON.
				must(os.WriteFile(filepath.Join(exportProofDir, name+"-"+got.Artifact.Filename), []byte(got.Artifact.Content), 0600))
			}
		}
	}
	formats := []string{"raw", "base64", "xray_json"}
	assertTLSExport("tls", bindingSelection, publicName, publicName, formats...)
	boundPin := bindingSelection
	boundPin.TLS.PinSHA256 = pin
	assertTLSExport("binding-pin", boundPin, publicName, publicName, "raw")
	const manualName = "manual-2291.example.test"
	manual := domainexport.Selection{NodeID: node.ID, InboundID: inboundID, EndpointSource: "manual", Advertised: domainexport.Advertised{Host: "127.0.0.1", Port: listenPort}, TLS: domainexport.TLSInput{ServerName: manualName, PinSHA256: pin}}
	assertTLSExport("manual-pin", manual, "127.0.0.1", manualName, formats...)
	noPin := manual
	noPin.TLS.PinSHA256 = ""
	assertTLSExport("manual-no-pin", noPin, "127.0.0.1", manualName, "xray_json")
	wrongPin := manual
	wrongPin.TLS.PinSHA256 = strings.Repeat("a", 64)
	if wrongPin.TLS.PinSHA256 == pin {
		t.Fatal("wrong-pin fixture must differ from the selected pin")
	}
	assertTLSExport("manual-wrong-pin", wrongPin, "127.0.0.1", manualName, "xray_json")
	wrongName := manual
	wrongName.TLS.ServerName = "different-name-2291.example.test"
	assertTLSExport("manual-pin-name-mismatch", wrongName, "127.0.0.1", wrongName.TLS.ServerName, "xray_json")
	for _, format := range formats {
		missingName := manual
		missingName.TLS.ServerName = ""
		expectNoArtifact("missing-name", "saved_draft", format, missingName, "blocked", "server_name_required", "")
		trimmedName := manual
		trimmedName.TLS.ServerName = " " + manualName + "\t"
		expectNoArtifact("nonliteral-name", "saved_draft", format, trimmedName, "unsupported", "unsupported_parameter", "selection.tls.server_name")
		row := expectNoArtifact("no-applied", "applied", format, bindingSelection, "blocked", "no_applied_revision", "")
		if row.Source != nil {
			t.Fatalf("applied must not borrow the saved source: %#v", row)
		}
	}
	invalidPin := manual
	invalidPin.TLS.PinSHA256 = "not-a-digest"
	request(http.MethodPost, "/api/v1/subscriptions/export", exportRequest("saved_draft", "raw", invalidPin), http.StatusBadRequest, "invalid-pin")
	shortID := "12345678"
	invalidSID := manual
	invalidSID.TLS.RealityShortID = &shortID
	request(http.MethodPost, "/api/v1/subscriptions/export", exportRequest("saved_draft", "xray_json", invalidSID), http.StatusBadRequest, "inapplicable-reality-sid")
	mixed := bindingSelection
	mixed.TLS.ServerName = manualName
	request(http.MethodPost, "/api/v1/subscriptions/export", exportRequest("saved_draft", "raw", mixed), http.StatusBadRequest, "mixed-endpoint-source")
	_, err = db.Exec("PRAGMA query_only=OFF")
	must(err)
	push := httptest.NewRecorder()
	router.ServeHTTP(push, httptest.NewRequest(http.MethodPost, "/api/v1/nodes/"+node.ID+"/push", strings.NewReader(`{}`)))
	if push.Code != http.StatusServiceUnavailable || !strings.Contains(push.Body.String(), "sing-box 业务下发暂不可用") {
		t.Fatalf("ordinary TLS must retain the production Push gate: %d %s", push.Code, push.Body.String())
	}
	write("tls-push-response.json", json.RawMessage(push.Body.Bytes()))
	status, after, apiErr := getDraftThroughRouter(t, router, node.ID)
	if status != 200 || apiErr != nil || !reflect.DeepEqual(after, reopened) {
		t.Fatalf("read/compile/validate/export/Push changed the saved source: %#v", after)
	}

	// Each unsupported authored TLS shape remains saved verbatim and is
	// rejected at the same production Validate/Compile field-error boundary.
	for _, negative := range []struct {
		field string
		edit  func(*drafts.InboundConfig)
	}{
		{"transport.WS.Host", func(in *drafts.InboundConfig) {
			in.Transport = transport.Config{Kind: transport.KindWS, WS: &transport.WSSettings{Path: "/orchid", Host: "unsupported.example.test"}}
		}},
		{"transport.GRPC.Authority", func(in *drafts.InboundConfig) {
			in.Transport = transport.Config{Kind: transport.KindGRPC, GRPC: &transport.GRPCSettings{ServiceName: "orchid", Authority: "unsupported.example.test"}}
		}},
		{"security.Kind", func(in *drafts.InboundConfig) { in.Security.Kind = security.KindReality }},
		{"security.TLS", func(in *drafts.InboundConfig) { in.Security.Kind = security.KindNone }},
		{"security.TLS", func(in *drafts.InboundConfig) { in.Security.TLS = nil }},
		{"security.Reality", func(in *drafts.InboundConfig) { in.Security.Reality = &security.RealitySettings{} }},
		{"security.TLS.Certificates", func(in *drafts.InboundConfig) { in.Security.TLS.Certificates = nil }},
		{"security.TLS.Certificates", func(in *drafts.InboundConfig) {
			in.Security.TLS.Certificates = append(in.Security.TLS.Certificates, security.TLSCertificate{CertificateFile: manualCert, KeyFile: manualKey})
		}},
		{"security.TLS.Certificates[0].certificateFile", func(in *drafts.InboundConfig) { in.Security.TLS.Certificates[0].CertificateFile = "relative.crt" }},
		{"security.TLS.Certificates[0].keyFile", func(in *drafts.InboundConfig) { in.Security.TLS.Certificates[0].KeyFile = "" }},
		{"security.TLS.Certificates[0].usage", func(in *drafts.InboundConfig) { in.Security.TLS.Certificates[0].Usage = "verify" }},
		{"security.TLS.Certificates[0].ocspStapling", func(in *drafts.InboundConfig) { in.Security.TLS.Certificates[0].OCSPStapling = 1 }},
		{"security.TLS.Certificates[0].oneTimeLoading", func(in *drafts.InboundConfig) { in.Security.TLS.Certificates[0].OneTimeLoading = true }},
		{"security.TLS.Certificates[0].buildChain", func(in *drafts.InboundConfig) { in.Security.TLS.Certificates[0].BuildChain = true }},
		{"security.TLS.ALPN", func(in *drafts.InboundConfig) { in.Security.TLS.ALPN = []string{"h2"} }},
		{"security.TLS.MinVersion", func(in *drafts.InboundConfig) { in.Security.TLS.MinVersion = "1.2" }},
		{"security.TLS.MaxVersion", func(in *drafts.InboundConfig) { in.Security.TLS.MaxVersion = "1.3" }},
		{"security.TLS.CipherSuites", func(in *drafts.InboundConfig) { in.Security.TLS.CipherSuites = "synthetic-cipher" }},
		{"security.TLS.AllowInsecure", func(in *drafts.InboundConfig) { in.Security.TLS.AllowInsecure = true }},
		{"security.TLS.Fingerprint", func(in *drafts.InboundConfig) { in.Security.TLS.Fingerprint = "chrome" }},
		{"security.TLS.RejectUnknownSNI", func(in *drafts.InboundConfig) { in.Security.TLS.RejectUnknownSNI = true }},
		{"security.TLS.DisableSystemRoot", func(in *drafts.InboundConfig) { in.Security.TLS.DisableSystemRoot = true }},
		{"security.TLS.EnableSessionResumption", func(in *drafts.InboundConfig) { in.Security.TLS.EnableSessionResumption = true }},
		{"security.TLS.CurvePreferences", func(in *drafts.InboundConfig) { in.Security.TLS.CurvePreferences = []string{"X25519"} }},
		{"security.TLS.PinnedPeerCertSHA256", func(in *drafts.InboundConfig) { in.Security.TLS.PinnedPeerCertSHA256 = "fixture-only" }},
		{"security.TLS.VerifyPeerCertByName", func(in *drafts.InboundConfig) { in.Security.TLS.VerifyPeerCertByName = "fixture.example.test" }},
		{"security.TLS.ECHServerKeys", func(in *drafts.InboundConfig) { in.Security.TLS.ECHServerKeys = "fixture-only" }},
		{"security.TLS.ECHConfigList", func(in *drafts.InboundConfig) { in.Security.TLS.ECHConfigList = "fixture-only" }},
	} {
		in := bound.Document.Inbounds[0]
		settings := *in.Security.TLS
		settings.Certificates = append([]security.TLSCertificate(nil), settings.Certificates...)
		in.Security.TLS = &settings
		negative.edit(&in)
		bad := patch(map[string]any{"inbounds": []drafts.InboundConfig{in}})
		field := "inbounds[0]." + negative.field
		status, report, apiErr := postDraftValidateThroughRouter(t, router, node.ID)
		if status != 200 || apiErr != nil || report.Valid || len(report.Findings) != 1 || report.Findings[0].Path != field ||
			report.Findings[0].ObjectID != inboundID || report.Findings[0].ObjectType != "inbound" {
			t.Fatalf("%s must give the original field finding before the checker boundary: %d %#v %#v", field, status, report, apiErr)
		}
		status, compiled, apiErr := postDraftCompileThroughRouter(t, router, node.ID)
		if status != 400 || apiErr == nil || apiErr.Code != common.APIInvalidArgument || !strings.Contains(apiErr.Message, field) || !reflect.DeepEqual(compiled, httpdrafts.CompileDraftResponse{}) {
			t.Fatalf("%s must reject with no compiled artifact: %d %#v %#v", field, status, compiled, apiErr)
		}
		frozen, err := controller.Services.DraftCompiler.(*drafts.PreviewService).CompileFrozen(ctx, node.ID)
		if err == nil || !reflect.DeepEqual(frozen, drafts.FrozenCompilation{}) {
			t.Fatalf("%s produced a Frozen artifact: %#v %v", field, frozen, err)
		}
		status, read, apiErr := getDraftThroughRouter(t, router, node.ID)
		wantDoc := bound.Document
		wantDoc.Inbounds = []drafts.InboundConfig{in}
		if status != 200 || apiErr != nil || !reflect.DeepEqual(read.Draft, bad) || !reflect.DeepEqual(read.Draft.Document, wantDoc) ||
			!reflect.DeepEqual(read.NodeClients, reopened.NodeClients) || read.Draft.LastAppliedRevision != "" {
			t.Fatalf("%s was not preserved in the saved source: %#v", field, read)
		}
		t.Logf("rejected and preserved %s; no compiled artifact", field)
	}
	bound.Document.Inbounds[0].Security.TLS.Certificates[0].Usage = "encipherment"
	restored := patch(map[string]any{"inbounds": bound.Document.Inbounds})
	compile(restored, boundCert, boundKey, "bound-encipherment")
	policies = storetraffic.NewRepository(db)
	gotNode, err := policies.GetNodeQuota(ctx, node.ID)
	must(err)
	gotClient, err := policies.GetClientPolicy(ctx, selectedID)
	must(err)
	if !reflect.DeepEqual(gotNode, nodePolicy) || !reflect.DeepEqual(gotClient, clientPolicy) {
		t.Fatal("A/B policies changed")
	}
	// Explicit fixture edits check that a valid TLS shape cannot override
	// current B or Binding. They are not effects of an export request.
	disabledPolicy := clientPolicy
	disabledPolicy.Enabled = false
	_, err = policies.PutClientPolicy(ctx, disabledPolicy)
	must(err)
	_, err = db.Exec("PRAGMA query_only=ON")
	must(err)
	row := expectNoArtifact("current-b-disabled", "saved_draft", "xray_json", manual, "blocked", "center_client_disabled", "")
	if row.CenterB.Eligible == nil || *row.CenterB.Eligible || !row.Binding.Enabled {
		t.Fatalf("B qualification not preserved: %#v", row)
	}
	_, err = db.Exec("PRAGMA query_only=OFF")
	must(err)
	_, err = policies.PutClientPolicy(ctx, clientPolicy)
	must(err)
	request(http.MethodPost, "/api/v1/clients/"+selectedID+"/assign", map[string]any{"node_id": node.ID, "inbound_ids": []string{inboundID}, "enabled": false}, http.StatusOK)
	_, err = db.Exec("PRAGMA query_only=ON")
	must(err)
	row = expectNoArtifact("current-binding-disabled", "saved_draft", "raw", manual, "blocked", "binding_disabled", "")
	if !row.Binding.Present || row.Binding.Enabled || !row.Binding.Selected || row.CenterB.Eligible == nil || !*row.CenterB.Eligible {
		t.Fatalf("current Binding not preserved: %#v", row)
	}
	_, err = db.Exec("PRAGMA query_only=OFF")
	must(err)
	request(http.MethodPost, "/api/v1/clients/"+selectedID+"/assign", map[string]any{"node_id": node.ID, "inbound_ids": []string{inboundID}, "enabled": true}, http.StatusOK)
	for _, table := range []string{"node_revisions", "tasks"} {
		var count int
		must(db.QueryRow("SELECT count(*) FROM " + table).Scan(&count))
		if count != 0 {
			t.Fatalf("%s unexpectedly has %d rows", table, count)
		}
	}
	t.Log("same-node hostname binding, same SQLite reopen, selected TLS three formats and explicit pin; query-only export, original restrictions, Push 503 and no revisions/Tasks")
}
