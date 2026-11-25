package app

import (
	"bytes"
	"context"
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

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	domainexport "github.com/wcyws/xui/internal/controller/export"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	"github.com/wcyws/xui/internal/controller/nodes"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestBuildControllerSingBoxWSPathDraftAndExport(t *testing.T) {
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
		Name: "w07-proof", Type: credentials.CredentialKindPassword, Username: "proof", Secret: []byte("synthetic-proof-only"),
	})
	must(err)
	// The original exporter may try to read a Node observation. Use a closed
	// loopback port, not a configured SSH server or VM.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	must(err)
	sshPort := listener.Addr().(*net.TCPAddr).Port
	must(listener.Close())
	node, err := controller.Services.NodeCreator.CreateNode(ctx, nodes.CreateNodeInput{
		Alias: "w07-static-proof", Host: "127.0.0.1", Port: sshPort, Credential: credential.ID,
	})
	must(err)
	draftURL := "/api/v1/nodes/" + node.ID + "/draft"
	const (
		wsPath       = "/ws-w07/edge+A;v=2"
		selectedID   = "w07-member-b"
		selectedUUID = "c74237cf-45be-4afa-9684-0b9b4f7e2921"
		selectedName = "w07-stat-b"
		rawPatch     = `{"inbounds":[{"id":"inbound-1","tag":"w07-vless","protocol":"vless","port":29281,"protocol_config":{"decryption":"none"},"transport":{"Kind":"raw","Raw":{}},"security":{"Kind":"none"},"listen":"127.0.0.1","default_outbound_id":"outbound-1"}],"outbounds":[{"id":"outbound-1","tag":"w07-direct","protocol":"freedom","freedom":{}}]}`
	)
	proofDir := os.Getenv("XUI_WS_PROOF_DIR")
	grpcProofDir := os.Getenv("XUI_GRPC_PROOF_DIR")
	// Optional trace runs feed the actual React form submissions into PATCH.
	fixture := func(dir, name, fallback string) []byte {
		if dir == "" {
			return []byte(fallback)
		}
		body, err := os.ReadFile(filepath.Join(dir, name))
		must(err)
		return body
	}
	write := func(dir, name string, body []byte) {
		if dir != "" {
			must(os.WriteFile(filepath.Join(dir, name), body, 0600))
		}
	}
	patch := func(body []byte) drafts.Draft {
		t.Helper()
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPatch, draftURL, bytes.NewReader(body)))
		var envelope struct {
			OK   bool         `json:"ok"`
			Data drafts.Draft `json:"data"`
		}
		must(json.Unmarshal(recorder.Body.Bytes(), &envelope))
		if recorder.Code != http.StatusOK || !envelope.OK {
			t.Fatalf("PATCH %d: %s", recorder.Code, recorder.Body.String())
		}
		return envelope.Data
	}
	patch([]byte(`{"core":{"core_type":"sing-box","target_version":"1.14.4","api_address":"127.0.0.1:29282"}}`))
	raw := patch(fixture(proofDir, "form-raw-patch.json", rawPatch))
	for _, member := range []clients.GlobalClient{
		{ID: "w07-member-a", Name: "unselected", Email: "a@example.test", VLESSUUID: "7234adf2-7216-4c42-942c-c12db02d6033", HY2Auth: "synthetic-a", XrayUserStatIdentity: "w07-stat-a"},
		{ID: selectedID, Name: "selected", Email: "b@example.test", VLESSUUID: selectedUUID, HY2Auth: "synthetic-b", XrayUserStatIdentity: selectedName},
	} {
		_, err := controller.Services.ClientCreator.CreateClient(ctx, member)
		must(err)
		_, err = controller.Services.ClientAssigner.AssignClientToNode(ctx, clients.NodeClientBinding{
			NodeID: node.ID, ClientID: member.ID, InboundIDs: []string{"inbound-1"}, Enabled: true,
		})
		must(err)
	}
	policies := storetraffic.NewRepository(db)
	nodePolicy, err := policies.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: node.ID, QuotaBytes: 1024, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(err)
	clientPolicy, err := policies.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: selectedID, QuotaBytes: 2048, Enabled: true})
	must(err)

	compile := func(dir, name string) map[string]any {
		t.Helper()
		status, got, apiErr := postDraftCompileThroughRouter(t, router, node.ID)
		if status != http.StatusOK || apiErr != nil || got.CoreType != "sing-box" || got.TargetVersion != "1.14.4" || !got.Validation.Valid {
			t.Fatalf("Compile %s: %d %#v", name, status, apiErr)
		}
		// Keep exact bytes from the real provider for the official checker.
		comp, err := controller.Services.DraftCompiler.CompilePreview(ctx, node.ID)
		must(err)
		if !bytes.Equal(got.JSON, comp.JSON) {
			t.Fatal("HTTP preview differs from real compiler JSON")
		}
		write(dir, name+"-compiled.json", comp.JSON)
		return got.Config
	}
	rawConfig := compile(proofDir, "raw")
	var want map[string]any
	must(json.Unmarshal([]byte(`{"inbounds":[{"type":"vless","tag":"w07-vless","listen":"127.0.0.1","listen_port":29281,"users":[{"name":"w07-stat-a","uuid":"7234adf2-7216-4c42-942c-c12db02d6033"},{"name":"w07-stat-b","uuid":"c74237cf-45be-4afa-9684-0b9b4f7e2921"}]}],"outbounds":[{"type":"direct","tag":"w07-direct"}],"route":{"final":"w07-direct"},"experimental":{"clash_api":{"external_controller":"127.0.0.1:29282"}}}`), &want))
	if !reflect.DeepEqual(rawConfig, want) {
		t.Fatalf("RAW native: %#v, want %#v", rawConfig, want)
	}
	t.Log("RAW Compile: no transport, both persisted identities, direct and loopback API")

	wsBody := fixture(proofDir, "form-ws-patch.json", strings.Replace(rawPatch, `"Kind":"raw","Raw":{}`, `"Kind":"ws","WS":{"Path":"/ws-w07/edge+A;v=2"}`, 1))
	ws := patch(wsBody)
	status, view, apiErr := getDraftThroughRouter(t, router, node.ID)
	if status != http.StatusOK || apiErr != nil || !reflect.DeepEqual(view.Draft, ws) || ws.Version != raw.Version+1 ||
		ws.Document.Inbounds[0].ID != raw.Document.Inbounds[0].ID ||
		ws.Document.Inbounds[0].Transport.WS == nil || ws.Document.Inbounds[0].Transport.WS.Path != wsPath {
		t.Fatalf("saved/read-back WS Draft: %d %#v", status, view.Draft)
	}
	if len(view.NodeClients) != 2 || view.NodeClients[1].ClientID != selectedID ||
		view.NodeClients[1].XrayUserStatIdentity != selectedName || !view.NodeClients[1].Binding.Enabled ||
		!reflect.DeepEqual(view.NodeClients[1].Binding.InboundIDs, []string{"inbound-1"}) {
		t.Fatalf("WS Save changed the selected binding: %#v", view.NodeClients)
	}
	viewJSON, err := json.Marshal(view)
	must(err)
	write(proofDir, "ws-draft-view.json", viewJSON)
	wsConfig := compile(proofDir, "ws")
	want["inbounds"].([]any)[0].(map[string]any)["transport"] = map[string]any{"type": "ws", "path": wsPath}
	if !reflect.DeepEqual(wsConfig, want) {
		t.Fatalf("WS native: %#v, want only transport added to %#v", wsConfig, rawConfig)
	}
	t.Logf("WS Save/GET/Compile: draft %d → %d, same identity/direct, native path %q", raw.Version, ws.Version, wsPath)

	// In a worker checkout the production fixed checker may be unavailable.
	// The trace command checks the exact saved compiler bytes using the fixed
	// official binary without modifying the shared install.
	if proofDir != "" {
		status, report, apiErr := postDraftValidateThroughRouter(t, router, node.ID)
		if !(status == http.StatusOK && report.Valid && apiErr == nil) &&
			!(status == http.StatusServiceUnavailable && apiErr != nil && apiErr.Code == common.APIUnavailable) {
			t.Fatalf("production Validate: %d %#v %#v", status, report, apiErr)
		}
		t.Logf("production Validate status=%d (valid=%t); direct official check uses ws-compiled.json", status, report.Valid)
	}

	exportResult := func(format string) domainexport.ExportResult {
		t.Helper()
		port := 29283
		body, err := json.Marshal(domainexport.ExportRequest{ClientID: selectedID, Source: "saved_draft", Format: format,
			LocalSOCKSPort: &port, Selection: []domainexport.Selection{{NodeID: node.ID, InboundID: "inbound-1",
				Advertised: domainexport.Advertised{Host: "public.example.test", Port: 29281}}}})
		must(err)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/subscriptions/export", bytes.NewReader(body)))
		var envelope struct {
			OK   bool                      `json:"ok"`
			Data domainexport.ExportResult `json:"data"`
		}
		must(json.Unmarshal(recorder.Body.Bytes(), &envelope))
		got := envelope.Data
		if recorder.Code != http.StatusOK || !envelope.OK || len(got.Rows) != 1 {
			t.Fatalf("export %s: %d %s", format, recorder.Code, recorder.Body.String())
		}
		return got
	}
	download := func(format string, version int64) domainexport.ExportResult {
		t.Helper()
		got := exportResult(format)
		if got.Artifact == nil ||
			got.Rows[0].Status != "exportable" || got.Rows[0].Source == nil || !got.Rows[0].Source.Unapplied ||
			got.Rows[0].Source.Kind != "saved_draft" || got.Rows[0].Source.DraftVersion != version ||
			got.Rows[0].Source.RevisionID != nil || got.Rows[0].Runtime.State != "unapplied" || got.Rows[0].URI == nil ||
			!got.Rows[0].Binding.Present || !got.Rows[0].Binding.Enabled || !got.Rows[0].Binding.Selected ||
			got.Rows[0].Identity.ChangedSinceSource == nil || *got.Rows[0].Identity.ChangedSinceSource ||
			got.Rows[0].CenterB.Eligible == nil || !*got.Rows[0].CenterB.Eligible {
			t.Fatalf("export %s: %#v", format, got)
		}
		return got
	}
	links := download("raw", ws.Version)
	link := *links.Rows[0].URI
	u, err := url.Parse(link)
	must(err)
	if u.User.Username() != selectedUUID || u.Query().Get("type") != "ws" || u.Query().Get("path") != wsPath ||
		u.Query().Get("security") != "none" || u.Query().Get("encryption") != "none" || links.Artifact.Content != link+"\n" {
		t.Fatalf("WS URI did not preserve selected member/path: %s", link)
	}
	b64 := download("base64", ws.Version)
	decoded, err := base64.StdEncoding.DecodeString(b64.Artifact.Content)
	must(err)
	if string(decoded) != links.Artifact.Content {
		t.Fatal("Base64 differs from raw links")
	}
	native := download("xray_json", ws.Version)
	var nativeConfig struct {
		Outbounds []struct {
			Settings map[string]any `json:"settings"`
			Stream   map[string]any `json:"streamSettings"`
		} `json:"outbounds"`
	}
	must(json.Unmarshal([]byte(native.Artifact.Content), &nativeConfig))
	if len(nativeConfig.Outbounds) != 1 || nativeConfig.Outbounds[0].Settings["id"] != selectedUUID ||
		!reflect.DeepEqual(nativeConfig.Outbounds[0].Stream, map[string]any{"network": "ws", "security": "none", "wsSettings": map[string]any{"path": wsPath}}) {
		t.Fatalf("wrong Xray client projection: %s", native.Artifact.Content)
	}
	write(proofDir, "ws-links.txt", []byte(links.Artifact.Content))
	write(proofDir, "ws-base64.txt", []byte(b64.Artifact.Content))
	write(proofDir, "ws-xray-client.json", []byte(native.Artifact.Content))
	t.Logf("saved_draft RAW/Base64/Xray JSON: selected %s/%s, path %q, unapplied", selectedName, selectedID, wsPath)

	// The same ordinary draft and the same enabled bindings now accept only
	// the gRPC service name. Compare the full saved document and native config,
	// including the explicitly empty string, against the preceding WS draft.
	const serviceName = "  w07-grpc.leaf  "
	previous := ws
	for _, example := range []struct{ name, field string }{{"grpc", serviceName}, {"empty-grpc", ""}} {
		tr := transport.Config{Kind: transport.KindGRPC, GRPC: &transport.GRPCSettings{ServiceName: example.field}}
		trJSON, err := json.Marshal(tr)
		must(err)
		fallback := strings.Replace(rawPatch, `{"Kind":"raw","Raw":{}}`, string(trJSON), 1)
		saved := patch(fixture(grpcProofDir, "form-"+example.name+"-patch.json", fallback))
		wantDoc := previous.Document
		wantDoc.Inbounds = append([]drafts.InboundConfig(nil), wantDoc.Inbounds...)
		wantDoc.Inbounds[0].Transport = tr
		status, read, apiErr := getDraftThroughRouter(t, router, node.ID)
		if status != http.StatusOK || apiErr != nil || !reflect.DeepEqual(read.Draft, saved) ||
			!reflect.DeepEqual(saved.Document, wantDoc) || saved.Version != previous.Version+1 ||
			saved.NodeID != previous.NodeID || saved.LastAppliedRevision != "" ||
			!reflect.DeepEqual(read.NodeClients, view.NodeClients) {
			t.Fatalf("%s did not preserve the saved document/bindings: %#v", example.name, read)
		}
		viewJSON, err := json.Marshal(read)
		must(err)
		write(grpcProofDir, example.name+"-draft-view.json", viewJSON)
		gotConfig := compile(grpcProofDir, example.name)
		want["inbounds"].([]any)[0].(map[string]any)["transport"] = map[string]any{"type": "grpc", "service_name": example.field}
		if !reflect.DeepEqual(gotConfig, want) {
			t.Fatalf("%s native: %#v, want only the ordinary gRPC transport in %#v", example.name, gotConfig, want)
		}
		t.Logf("%s Save/GET/Compile: draft %d → %d, same complete document except transport, name/UUID/direct/API preserved; service_name=%q", example.name, previous.Version, saved.Version, example.field)
		status, report, apiErr := postDraftValidateThroughRouter(t, router, node.ID)
		if !(status == http.StatusOK && report.Valid && apiErr == nil) &&
			!(status == http.StatusServiceUnavailable && apiErr != nil && apiErr.Code == common.APIUnavailable && strings.Contains(apiErr.Message, "official sing-box 1.14.4 checker is unavailable")) {
			t.Fatalf("production %s Validate: %d %#v %#v", example.name, status, report, apiErr)
		}
		t.Logf("production %s Validate status=%d valid=%t error=%v; direct official check uses %s-compiled.json", example.name, status, report.Valid, apiErr, example.name)
		for _, format := range []string{"raw", "base64", "xray_json"} {
			got := exportResult(format)
			row := got.Rows[0]
			if got.Artifact != nil || row.URI != nil || row.Status != "unsupported" || row.Source == nil ||
				row.Source.DraftVersion != saved.Version || !row.Source.Unapplied || !row.Binding.Enabled ||
				len(row.Reasons) != 1 || row.Reasons[0].Code != "unsupported_parameter" || row.Reasons[0].Path != "compiled.inbounds[0].transport.type" {
				t.Fatalf("gRPC must remain unsupported in %s: %#v", format, got)
			}
		}
		previous = saved
	}
	t.Log("gRPC exports: raw/Base64/Xray JSON unsupported, no URI or artifact (nonempty and empty service name)")
	push := httptest.NewRecorder()
	router.ServeHTTP(push, httptest.NewRequest(http.MethodPost, "/api/v1/nodes/"+node.ID+"/push", strings.NewReader(`{}`)))
	if push.Code != http.StatusServiceUnavailable || !strings.Contains(push.Body.String(), "sing-box 业务下发暂不可用") {
		t.Fatalf("ordinary gRPC must retain production Push 503: %d %s", push.Code, push.Body.String())
	}
	t.Log("production Push: HTTP 503; no revision or Task")

	// Non-neutral Xray-only gRPC values and a wrong active arm remain saved,
	// visible at the same field-error seam as the ordinary RAW/WS rejections.
	for _, negative := range []struct{ field, transportJSON string }{
		{"GRPC.Authority", `{"Kind":"grpc","GRPC":{"ServiceName":"do-not-reset","Authority":"advanced.example.test"}}`},
		{"GRPC.MultiMode", `{"Kind":"grpc","GRPC":{"ServiceName":"do-not-reset","MultiMode":true}}`},
		{"GRPC.IdleTimeout", `{"Kind":"grpc","GRPC":{"ServiceName":"do-not-reset","IdleTimeout":-1}}`},
		{"GRPC.HealthCheckTimeout", `{"Kind":"grpc","GRPC":{"ServiceName":"do-not-reset","HealthCheckTimeout":1}}`},
		{"GRPC.PermitWithoutStream", `{"Kind":"grpc","GRPC":{"ServiceName":"do-not-reset","PermitWithoutStream":true}}`},
		{"GRPC.InitialWindowsSize", `{"Kind":"grpc","GRPC":{"ServiceName":"do-not-reset","InitialWindowsSize":1}}`},
		{"GRPC.UserAgent", `{"Kind":"grpc","GRPC":{"ServiceName":"do-not-reset","UserAgent":"advanced"}}`},
		{"WS", `{"Kind":"grpc","GRPC":{"ServiceName":"do-not-reset"},"WS":{"Path":"/preserve"}}`},
		{"Raw", `{"Kind":"grpc","GRPC":{"ServiceName":"do-not-reset"},"Raw":{}}`},
		{"GRPC", `{"Kind":"grpc"}`},
		{"GRPC", `{"Kind":"raw","Raw":{},"GRPC":{"ServiceName":"do-not-reset"}}`},
	} {
		in := previous.Document.Inbounds[0]
		in.Transport = transport.Config{}
		must(json.Unmarshal([]byte(negative.transportJSON), &in.Transport))
		body, err := json.Marshal(map[string]any{"inbounds": []drafts.InboundConfig{in}})
		must(err)
		bad := patch(body)
		field := "inbounds[0].transport." + negative.field
		status, report, apiErr := postDraftValidateThroughRouter(t, router, node.ID)
		if status != http.StatusOK || apiErr != nil || report.Valid || len(report.Findings) != 1 || report.Findings[0].Path != field {
			t.Fatalf("expected field rejection %s: %d %#v %#v", field, status, report, apiErr)
		}
		status, _, apiErr = postDraftCompileThroughRouter(t, router, node.ID)
		if status != http.StatusBadRequest || apiErr == nil || apiErr.Code != common.APIInvalidArgument || !strings.Contains(apiErr.Message, field) {
			t.Fatalf("unsupported field %s compiled: %d %#v", field, status, apiErr)
		}
		status, read, apiErr := getDraftThroughRouter(t, router, node.ID)
		if status != http.StatusOK || apiErr != nil || !reflect.DeepEqual(read.Draft, bad) ||
			!reflect.DeepEqual(read.Draft.Document.Inbounds[0], in) || read.Draft.LastAppliedRevision != "" ||
			!reflect.DeepEqual(read.NodeClients, view.NodeClients) {
			t.Fatalf("unsupported input was not preserved: %#v", read.Draft)
		}
		if negative.field == "GRPC.Authority" || negative.field == "WS" {
			viewJSON, err := json.Marshal(read)
			must(err)
			write(grpcProofDir, "rejected-"+negative.field+"-draft-view.json", viewJSON)
		}
		t.Logf("rejected %s; saved gRPC/other arm and bindings remain", field)
	}

	// Existing RAW export must still be TCP. Then reject a saved advanced WS
	// field and invalid path without discarding either from the saved Draft.
	rawAgain := patch(fixture(proofDir, "form-raw-patch.json", rawPatch))
	rawLinks := download("raw", rawAgain.Version)
	rawURI, err := url.Parse(*rawLinks.Rows[0].URI)
	must(err)
	if rawURI.User.Username() != selectedUUID || rawURI.Query().Get("type") != "tcp" || rawURI.Query().Has("path") {
		t.Fatalf("RAW URI changed: %s", rawURI)
	}
	write(proofDir, "raw-links.txt", []byte(rawLinks.Artifact.Content))
	for _, negative := range []struct{ body, field string }{
		{strings.Replace(string(wsBody), `"Path":"`, `"Host":"advanced.example.test","Path":"`, 1), "inbounds[0].transport.WS.Host"},
		{strings.Replace(string(wsBody), wsPath, "/ws?ed=2048", 1), "inbounds[0].transport.WS.Path"},
		{strings.Replace(string(wsBody), wsPath, "/ws#part", 1), "inbounds[0].transport.WS.Path"},
		{strings.Replace(string(wsBody), wsPath, "/ws%2Fother", 1), "inbounds[0].transport.WS.Path"},
	} {
		bad := patch([]byte(negative.body))
		status, report, apiErr := postDraftValidateThroughRouter(t, router, node.ID)
		if status != http.StatusOK || apiErr != nil || report.Valid || len(report.Findings) != 1 || report.Findings[0].Path != negative.field {
			t.Fatalf("expected field rejection %s: %d %#v %#v", negative.field, status, report, apiErr)
		}
		status, _, apiErr = postDraftCompileThroughRouter(t, router, node.ID)
		if status != http.StatusBadRequest || apiErr == nil {
			t.Fatalf("unsupported field compiled: %d %#v", status, apiErr)
		}
		status, read, apiErr := getDraftThroughRouter(t, router, node.ID)
		if status != http.StatusOK || apiErr != nil || !reflect.DeepEqual(read.Draft, bad) || read.Draft.LastAppliedRevision != "" {
			t.Fatalf("unsupported input was not preserved: %#v", read.Draft)
		}
		t.Logf("rejected %s; saved advanced input remains", negative.field)
	}
	gotNodePolicy, err := policies.GetNodeQuota(ctx, node.ID)
	must(err)
	gotClientPolicy, err := policies.GetClientPolicy(ctx, selectedID)
	must(err)
	if !reflect.DeepEqual(gotNodePolicy, nodePolicy) || !reflect.DeepEqual(gotClientPolicy, clientPolicy) {
		t.Fatal("A/B policy changed by configuration/export")
	}
	for _, table := range []string{"node_revisions", "tasks"} {
		var count int
		must(db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count))
		if count != 0 {
			t.Fatalf("%s unexpectedly created %d rows", table, count)
		}
	}
}
