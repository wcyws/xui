package app

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/templates"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func templateInput(node, id, name string) string {
	return fmt.Sprintf(`{"type":"outbound","name":%q,"source_node_id":%q,"source_outbound_id":%q}`, name, node, id)
}
func instantiateInput(node, tag, dep, dial string) string {
	return fmt.Sprintf(`{"target_node_id":%q,"tag":%q,"dependency_outbound_id":%q,"dialer_proxy_outbound_id":%q}`, node, tag, dep, dial)
}
func TestOutboundTemplateSixCompleteSnapshotsProductionCRUD(t *testing.T) {
	_, db, controller, ids := inboundCopyFixture(t)
	router := httpapi.BuildRouter(controller.Services)
	source := draftCompileDocument()
	source.Outbounds = nil
	for i, p := range []ir.ProtocolKind{ir.ProtocolFreedom, ir.ProtocolBlackhole, ir.ProtocolSocks, ir.ProtocolHTTP, ir.ProtocolHysteria2, ir.ProtocolWireGuard} {
		source.Outbounds = append(source.Outbounds, drafts.OutboundConfig{
			OutboundConfig: ir.OutboundConfig{ID: fmt.Sprint("source-", i), Tag: fmt.Sprint("source-tag-", i), Protocol: p, ProtocolConfig: json.RawMessage(`{"max":18446744073709551615,"order":[2,1],"zero":0}`), UIOnlyFields: map[string]string{"sentinel": "typed metadata"}},
			XMUX:           advanced.XMUXConfig{MaxConcurrency: "2-1", HKeepAlivePeriod: 9223372036854775807},
			Mux:            advanced.MuxConfig{Enabled: true, Concurrency: 32767, XudpConcurrency: -32768, XudpProxyUDP443: "reject"},
			Sockopt:        advanced.SockoptConfig{TCPFastOpen: map[string]any{"nested": []any{false, 0.0}}, HappyEyeballs: &advanced.HappyEyeballsConfig{TryDelayMs: ^uint64(0)}, CustomSockopt: []advanced.CustomSockoptConfig{{Value: "ordered-b"}, {Value: "ordered-a"}}},
			Freedom:        outbound.FreedomConfig{Fragment: &outbound.FreedomFragment{Length: &outbound.FreedomRange{From: 0, To: 7}}, FinalRules: []outbound.FreedomFinalRule{{IP: []string{"b", "a"}}}},
			VLESS:          outbound.VLESSConfig{ServiceUUID: "inactive identity stays", Transport: transport.Config{XHTTP: &transport.XHTTPSettings{ScMaxBufferedPosts: pointerForTemplateTest(int64(9223372036854775807))}}, Security: security.SecurityConfig{Reality: &security.RealitySettings{ShortIDs: []string{"b", "a"}}}, FinalMask: advanced.FinalMaskConfig{TCP: []advanced.TCPMask{{Type: "header-http", Settings: pointerForTemplateTest(json.RawMessage(`{"max":18446744073709551615,"zero":0}`))}}}},
			Socks:          outbound.SocksConfig{Address: "127.0.0.1", Port: 31001, Username: " socks:%41 用户 ", Password: " secret-socks ", UserLevel: 0},
			HTTP:           outbound.HTTPConfig{Address: "127.0.0.1", Port: 31002, Username: " http:%41 用户 ", Password: " secret-http ", UserLevel: 0},
			Hysteria2:      outbound.Hysteria2Config{Address: "127.0.0.1", Port: 31003, Transport: transport.Config{Hysteria: &transport.HysteriaSettings{Version: 2, Auth: " secret-hy2 ", Masquerade: &transport.HysteriaMasqueradeSettings{Type: pointerForTemplateTest("string"), Content: pointerForTemplateTest(" secret-content ")}}}, Security: security.SecurityConfig{TLS: &security.TLSSettings{ALPN: []string{"h3", "h2", "h3"}, Certificates: []security.TLSCertificate{{CertificateFile: "/fixture/b", OCSPStapling: ^uint64(0)}, {CertificateFile: "/fixture/a"}}}}},
			WireGuard:      outbound.WireGuardConfig{PrivateKey: " secret-wg ", Peers: []outbound.WireGuardPeerConfig{{Endpoint: "b:1", PreSharedKey: " psk-b "}, {Endpoint: "a:2", PreSharedKey: " psk-a "}}, Addresses: []string{"b", "a"}, Reserved: []byte{0, 2, 1}},
		})
	}
	original := patchDraftThroughRouter(t, router, ids[0], source)
	targetBefore := patchDraftThroughRouter(t, router, ids[1], draftCompileDocument())
	// Nonzero independent state must survive all template commands.
	if _, err := db.Exec(`UPDATE node_drafts SET last_applied_revision='applied-sentinel' WHERE node_id=?`, ids[1]); err != nil {
		t.Fatal(err)
	}
	targetBefore.LastAppliedRevision = "applied-sentinel"
	for i := range source.Outbounds {
		body := templateInput(ids[0], fmt.Sprint("source-", i), "complete snapshot")
		v := bindingRequest[templates.TemplateView](t, router, "POST", "/api/v1/templates", body)
		if v.Version != 1 || v.Source.DraftVersion != original.Version || v.Protocol != source.Outbounds[i].Protocol {
			t.Fatal("source provenance differs")
		}
		list := bindingRequest[[]templates.TemplateView](t, router, "GET", "/api/v1/templates", "")
		if len(list) != 1 {
			t.Fatal("list did not read actual repository")
		}
		got := bindingRequest[templates.TemplateView](t, router, "GET", "/api/v1/templates/"+v.ID, "")
		if !reflect.DeepEqual(got, v) {
			t.Fatal("get differs")
		}
		preview, _ := json.Marshal(got)
		for _, secret := range []string{"secret-socks", "secret-http", "secret-hy2", "secret-wg", "inactive identity", "psk-b"} {
			if strings.Contains(string(preview), secret) {
				t.Fatal("preview exposed authentication")
			}
		}
		var payload []byte
		if err := db.QueryRow(`SELECT payload FROM templates WHERE id=?`, v.ID).Scan(&payload); err != nil {
			t.Fatal(err)
		}
		var snapshot templates.OutboundSnapshot
		if err := json.Unmarshal(payload, &snapshot); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(snapshot.Outbound, original.Document.Outbounds[i]) {
			t.Fatal("complete typed snapshot lost a field")
		}
		copy := bindingRequest[templates.InstantiateResult](t, router, "POST", "/api/v1/templates/"+v.ID+"/instantiate", instantiateInput(ids[1], fmt.Sprint("copied-", i), "", ""))
		want := original.Document.Outbounds[i]
		want.ID = copy.OutboundID
		want.Tag = fmt.Sprint("copied-", i)
		if copy.TemplateID != v.ID || copy.TemplateVersion != 1 || copy.Draft.Version != targetBefore.Version+1 || !reflect.DeepEqual(copy.Draft.Document.Outbounds[len(copy.Draft.Document.Outbounds)-1], want) {
			t.Fatal("instantiated complete value differs")
		}
		expectedDoc := targetBefore.Document
		expectedDoc.Outbounds = append(expectedDoc.Outbounds, want)
		if !reflect.DeepEqual(copy.Draft.Document, expectedDoc) || copy.Draft.LastAppliedRevision != targetBefore.LastAppliedRevision || !copy.Draft.CreatedAt.Equal(targetBefore.CreatedAt) {
			t.Fatal("target other state changed")
		}
		targetBefore = copy.Draft
		update := bindingRequest[templates.TemplateView](t, router, "PATCH", "/api/v1/templates/"+v.ID, body)
		if update.Version != 2 || !update.CreatedAt.Equal(v.CreatedAt) {
			t.Fatal("update version/time differs")
		}
		afterUpdate := bindingRequest[drafts.DraftView](t, router, "GET", "/api/v1/nodes/"+ids[1]+"/draft", "")
		if !reflect.DeepEqual(afterUpdate.Draft, targetBefore) {
			t.Fatal("template update changed an instance")
		}
		bindingRequest[templates.DeleteReport](t, router, "DELETE", "/api/v1/templates/"+v.ID, "")
		afterDelete := bindingRequest[drafts.DraftView](t, router, "GET", "/api/v1/nodes/"+ids[1]+"/draft", "")
		if !reflect.DeepEqual(afterDelete.Draft, targetBefore) {
			t.Fatal("definition deletion changed an instance")
		}
	}
	unchanged := bindingRequest[drafts.DraftView](t, router, "GET", "/api/v1/nodes/"+ids[0]+"/draft", "")
	if !reflect.DeepEqual(unchanged.Draft, original) {
		t.Fatal("template commands changed source")
	}
}
func TestOutboundTemplateSnapshotIndependenceCurrentVersionAndSaveFailure(t *testing.T) {
	_, db, controller, ids := inboundCopyFixture(t)
	router := httpapi.BuildRouter(controller.Services)
	source := draftCompileDocument()
	source.Outbounds[0].HTTP = outbound.HTTPConfig{Address: "127.0.0.1", Port: 31001, Username: "first-user", Password: "first-password"}
	source.Outbounds[0].Protocol = ir.ProtocolHTTP
	original := patchDraftThroughRouter(t, router, ids[0], source)
	before := patchDraftThroughRouter(t, router, ids[1], draftCompileDocument())
	body := templateInput(ids[0], source.Outbounds[0].ID, "independent")
	v := bindingRequest[templates.TemplateView](t, router, "POST", "/api/v1/templates", body)
	source.Outbounds[0].HTTP.Port = 31002
	patchDraftThroughRouter(t, router, ids[0], source)
	first := bindingRequest[templates.InstantiateResult](t, router, "POST", "/api/v1/templates/"+v.ID+"/instantiate", instantiateInput(ids[1], "first", "", ""))
	if first.Draft.Document.Outbounds[1].HTTP.Port != 31001 || first.TemplateVersion != 1 {
		t.Fatal("snapshot followed source")
	}
	bindingRequest[templates.TemplateView](t, router, "PATCH", "/api/v1/templates/"+v.ID, body)
	second := bindingRequest[templates.InstantiateResult](t, router, "POST", "/api/v1/templates/"+v.ID+"/instantiate", instantiateInput(ids[1], "second", "", ""))
	if second.TemplateVersion != 2 || second.Draft.Document.Outbounds[2].HTTP.Port != 31002 || second.Draft.Document.Outbounds[1].HTTP.Port != 31001 || second.Draft.Version != before.Version+2 {
		t.Fatal("current version or old instance changed")
	}
	if _, err := db.Exec(`CREATE TRIGGER template_save_failure BEFORE UPDATE ON node_drafts BEGIN SELECT RAISE(ABORT,'template_save_cause'); END`); err != nil {
		t.Fatal(err)
	}
	zero, err := controller.Services.TemplateService.InstantiateTemplate(context.Background(), v.ID, templates.InstantiateInput{TargetNodeID: ids[1], Tag: "fails"})
	if err == nil || !strings.Contains(err.Error(), "template_save_cause") || !reflect.DeepEqual(zero, templates.InstantiateResult{}) {
		t.Fatal("save failure lost cause or returned partial result")
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1/templates/"+v.ID+"/instantiate", strings.NewReader(instantiateInput(ids[1], "fails", "", ""))))
	after := bindingRequest[drafts.DraftView](t, router, "GET", "/api/v1/nodes/"+ids[1]+"/draft", "")
	if rec.Code != 500 || !reflect.DeepEqual(after.Draft, second.Draft) {
		t.Fatal("save failure partially committed")
	}
	missing := httptest.NewRecorder()
	router.ServeHTTP(missing, httptest.NewRequest(http.MethodPost, "/api/v1/templates", strings.NewReader(templateInput("unsaved", original.Document.Outbounds[0].ID, "missing"))))
	var count int
	db.QueryRow(`SELECT count(*) FROM node_drafts WHERE node_id='unsaved'`).Scan(&count)
	if missing.Code != 404 || count != 0 {
		t.Fatal("create initialized missing saved source")
	}
}

func pointerForTemplateTest[T any](value T) *T { return &value }

func TestOutboundTemplateExplicitReferencesAndReservedIdentity(t *testing.T) {
	_, _, controller, ids := inboundCopyFixture(t)
	router := httpapi.BuildRouter(controller.Services)
	source := draftCompileDocument()
	source.Outbounds[0].DependencyOutboundID = "same-source-string"
	source.Outbounds[0].Sockopt.DialerProxy = "same-source-string"
	patchDraftThroughRouter(t, router, ids[0], source)
	v := bindingRequest[templates.TemplateView](t, router, "POST", "/api/v1/templates", templateInput(ids[0], source.Outbounds[0].ID, "references"))
	target := draftCompileDocument()
	target.Inbounds[0].DefaultOutboundID = "outbound-1"
	target.Inbounds[0].Sockopt.DialerProxy = "reserved-inbound-tag"
	target.Outbounds = []drafts.OutboundConfig{
		{OutboundConfig: ir.OutboundConfig{ID: "dependency", Tag: "dep-tag", Protocol: ir.ProtocolFreedom, DependencyOutboundID: "outbound-2"}},
		{OutboundConfig: ir.OutboundConfig{ID: "dialer", Tag: "dial-tag", Protocol: ir.ProtocolFreedom}},
	}
	target.Outbounds[0].Sockopt.DialerProxy = "reserved-outbound-tag"
	before := patchDraftThroughRouter(t, router, ids[1], target)
	for _, tc := range []struct {
		tag, dep, dial string
		status         int
	}{
		{"reserved-inbound-tag", "dependency", "dialer", 409}, {"reserved-outbound-tag", "dependency", "dialer", 409},
		{"dep-tag", "dependency", "dialer", 409}, {"new", "missing", "dialer", 404}, {"new", "dependency", "", 400},
	} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1/templates/"+v.ID+"/instantiate", strings.NewReader(instantiateInput(ids[1], tc.tag, tc.dep, tc.dial))))
		after := bindingRequest[drafts.DraftView](t, router, "GET", "/api/v1/nodes/"+ids[1]+"/draft", "")
		if rec.Code != tc.status || !reflect.DeepEqual(before, after.Draft) {
			t.Fatalf("reference rejection status=%d want=%d or wrote", rec.Code, tc.status)
		}
	}
	result := bindingRequest[templates.InstantiateResult](t, router, "POST", "/api/v1/templates/"+v.ID+"/instantiate", instantiateInput(ids[1], "new", "dependency", "dialer"))
	got := result.Draft.Document.Outbounds[2]
	if result.TemplateID != v.ID || got.ID != "outbound-3" || got.DependencyOutboundID != "dependency" || got.Sockopt.DialerProxy != "dial-tag" {
		t.Fatal("explicit independent mapping or reserved ID differs")
	}
	// Source and target may be the same saved node; template instantiation has no cross-node constraint.
	same := bindingRequest[templates.InstantiateResult](t, router, "POST", "/api/v1/templates/"+v.ID+"/instantiate", instantiateInput(ids[0], "same-node", source.Outbounds[0].ID, source.Outbounds[0].ID))
	if same.Draft.NodeID != ids[0] {
		t.Fatal("same-node target was rejected")
	}
}

func TestOutboundTemplateDefinitionFailuresAndInvalidSnapshot(t *testing.T) {
	_, db, controller, ids := inboundCopyFixture(t)
	router := httpapi.BuildRouter(controller.Services)
	source := draftCompileDocument()
	patchDraftThroughRouter(t, router, ids[0], source)
	input := templates.TemplateInput{Type: "outbound", Name: "snapshot", SourceNodeID: ids[0], SourceOutboundID: source.Outbounds[0].ID}
	if _, err := db.Exec(`CREATE TRIGGER fail_template_insert BEFORE INSERT ON templates BEGIN SELECT RAISE(ABORT,'template_insert_failure'); END`); err != nil {
		t.Fatal(err)
	}
	got, err := controller.Services.TemplateService.CreateTemplate(context.Background(), input)
	if err == nil || !strings.Contains(err.Error(), "template_insert_failure") || !reflect.DeepEqual(got, templates.TemplateView{}) {
		t.Fatal("create cause/zero result differs")
	}
	var count int
	if err = db.QueryRow(`SELECT count(*) FROM templates`).Scan(&count); err != nil || count != 0 {
		t.Fatal("failed create persisted")
	}
	db.Exec(`DROP TRIGGER fail_template_insert`)
	v := bindingRequest[templates.TemplateView](t, router, "POST", "/api/v1/templates", templateInput(ids[0], source.Outbounds[0].ID, "snapshot"))
	var before string
	db.QueryRow(`SELECT hex(payload) FROM templates WHERE id=?`, v.ID).Scan(&before)
	if _, err = db.Exec(`CREATE TRIGGER fail_template_update BEFORE UPDATE ON templates BEGIN SELECT RAISE(ABORT,'template_update_failure'); END`); err != nil {
		t.Fatal(err)
	}
	got, err = controller.Services.TemplateService.UpdateTemplate(context.Background(), v.ID, input)
	if err == nil || !strings.Contains(err.Error(), "template_update_failure") || !reflect.DeepEqual(got, templates.TemplateView{}) {
		t.Fatal("update cause/zero result differs")
	}
	var after string
	db.QueryRow(`SELECT hex(payload) FROM templates WHERE id=?`, v.ID).Scan(&after)
	if before != after {
		t.Fatal("failed update changed version")
	}
	db.Exec(`DROP TRIGGER fail_template_update`)
	if _, err = db.Exec(`UPDATE templates SET payload=? WHERE id=?`, []byte(`{"legacy":"opaque-secret"}`), v.ID); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/v1/templates", "/api/v1/templates/" + v.ID} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != 500 || strings.Contains(rec.Body.String(), "opaque-secret") || strings.Contains(rec.Body.String(), `"data"`) {
			t.Fatal("invalid snapshot became fake success or exposed payload")
		}
	}
}

func TestOutboundTemplateInactiveDownloadAndOrdinaryVLESS(t *testing.T) {
	_, db, controller, ids := inboundCopyFixture(t)
	router := httpapi.BuildRouter(controller.Services)
	source := draftCompileDocument()
	id, level := "remote-auth", uint32(0)
	source.Outbounds[0].VLESS = outbound.VLESSConfig{ID: &id, Level: &level, DownloadSettings: &outbound.XHTTPDownloadSettings{Address: "saved-download", Sockopt: &advanced.SockoptConfig{DialerProxy: "source-tag"}}}
	original := patchDraftThroughRouter(t, router, ids[0], source)
	target := draftCompileDocument()
	target.Outbounds[0].VLESS.DownloadSettings = &outbound.XHTTPDownloadSettings{Sockopt: &advanced.SockoptConfig{DialerProxy: "dangling-download"}}
	before := patchDraftThroughRouter(t, router, ids[1], target)
	v := bindingRequest[templates.TemplateView](t, router, "POST", "/api/v1/templates", templateInput(ids[0], source.Outbounds[0].ID, "inactive-download"))
	if v.References.DownloadDialerProxyRequired == nil || !*v.References.DownloadDialerProxyRequired {
		t.Fatal("inactive download reference not required")
	}
	for _, body := range []string{instantiateInput(ids[1], "copy", "", ""), strings.TrimSuffix(instantiateInput(ids[1], "dangling-download", "", ""), "}") + fmt.Sprintf(`,"download_dialer_proxy_outbound_id":%q}`, target.Outbounds[0].ID)} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1/templates/"+v.ID+"/instantiate", strings.NewReader(body)))
		after := bindingRequest[drafts.DraftView](t, router, "GET", "/api/v1/nodes/"+ids[1]+"/draft", "")
		if (rec.Code != 400 && rec.Code != 409) || !reflect.DeepEqual(before, after.Draft) {
			t.Fatal("missing mapping or dangling tag was accepted", rec.Code)
		}
	}
	input := templates.InstantiateInput{TargetNodeID: ids[1], Tag: "mapped", DownloadDialerProxyOutboundID: target.Outbounds[0].ID}
	copied, err := controller.Services.TemplateService.InstantiateTemplate(context.Background(), v.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	want := original.Document.Outbounds[0]
	want.ID = copied.OutboundID
	want.Tag = input.Tag
	want.VLESS.DownloadSettings.Sockopt.DialerProxy = target.Outbounds[0].Tag
	if !reflect.DeepEqual(copied.Draft.Document.Outbounds[1], want) {
		t.Fatal("complete inactive download mapping differs")
	}
	source.Outbounds[0].Protocol = ir.ProtocolVLESS
	source.Outbounds[0].VLESS.Transport = transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}
	source.Outbounds[0].VLESS.Security = security.SecurityConfig{Kind: security.KindNone}
	patchDraftThroughRouter(t, router, ids[0], source)
	ordinary := bindingRequest[templates.TemplateView](t, router, "POST", "/api/v1/templates", templateInput(ids[0], source.Outbounds[0].ID, "ordinary"))
	if ordinary.Protocol != ir.ProtocolVLESS {
		t.Fatal("ordinary VLESS not opened")
	}
	// Same-node target is valid and maps the saved download reference explicitly.
	same, err := controller.Services.TemplateService.InstantiateTemplate(context.Background(), ordinary.ID, templates.InstantiateInput{TargetNodeID: ids[0], Tag: "same-node", DownloadDialerProxyOutboundID: source.Outbounds[0].ID})
	if err != nil || same.Draft.NodeID != ids[0] {
		t.Fatal("ordinary same-node instance rejected", err)
	}
	source.Outbounds[0].VLESS.ServiceUUID = "internal"
	patchDraftThroughRouter(t, router, ids[0], source)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1/templates", strings.NewReader(templateInput(ids[0], source.Outbounds[0].ID, "internal"))))
	if rec.Code != 400 {
		t.Fatal("internal VLESS opened")
	}
	var payload []byte
	db.QueryRow(`SELECT payload FROM templates WHERE id=?`, ordinary.ID).Scan(&payload)
	var snap templates.OutboundSnapshot
	json.Unmarshal(payload, &snap)
	snap.Outbound.VLESS.ServiceUUID = "internal"
	payload, _ = json.Marshal(snap)
	if _, err := db.Exec(`UPDATE templates SET payload=? WHERE id=?`, payload, ordinary.ID); err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/templates/"+ordinary.ID, nil))
	if rec.Code != 500 {
		t.Fatal("invalid persisted snapshot opened")
	}
}
