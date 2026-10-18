package app

import (
	"context"
	"fmt"
	"github.com/wcyws/xui/internal/controller/templates"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestOutboundCopySavedThroughProductionRouter(t *testing.T) {
	_, _, controller, ids := inboundCopyFixture(t)
	router := httpapi.BuildRouter(controller.Services)
	source := draftCompileDocument()
	source.Outbounds = []drafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: "saved-source", Tag: "source-direct", Protocol: ir.ProtocolFreedom}, Freedom: outbound.FreedomConfig{DomainStrategy: "UseIP", UserLevel: 7}}}
	original := patchDraftThroughRouter(t, router, ids[0], source)
	target := draftCompileDocument()
	before := patchDraftThroughRouter(t, router, ids[1], target)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/nodes/"+ids[0]+"/outbounds/saved-source/copy", strings.NewReader(`{"target_node_id":"`+ids[1]+`","tag":"target-copy","dependency_outbound_id":"","dialer_proxy_outbound_id":""}`)))
	if rec.Code != 200 {
		t.Fatalf("copy HTTP=%d body=%s", rec.Code, rec.Body.String())
	}
	read := bindingRequest[drafts.DraftView](t, router, "GET", "/api/v1/nodes/"+ids[1]+"/draft", "")
	want := drafts.OutboundConfig{OutboundConfig: ir.OutboundConfig{ID: "outbound-1", Tag: "target-copy", Protocol: ir.ProtocolFreedom}, Freedom: outbound.FreedomConfig{DomainStrategy: "UseIP", UserLevel: 7}}
	if read.Draft.Version != before.Version+1 || len(read.Draft.Document.Outbounds) != 2 || !reflect.DeepEqual(read.Draft.Document.Outbounds[1], want) {
		t.Fatal("saved independent copy differs")
	}
	unchanged := bindingRequest[drafts.DraftView](t, router, "GET", "/api/v1/nodes/"+ids[0]+"/draft", "")
	if !reflect.DeepEqual(unchanged.Draft, original) {
		t.Fatal("source changed")
	}
}

func TestOutboundCopyTargetReferencesAndSaveFailure(t *testing.T) {
	_, db, controller, ids := inboundCopyFixture(t)
	router := httpapi.BuildRouter(controller.Services)
	source := draftCompileDocument()
	source.Outbounds[0].ID = "saved-source"
	source.Outbounds[0].DependencyOutboundID = "source-dep"
	source.Outbounds[0].Sockopt.DialerProxy = "source-dialer"
	patchDraftThroughRouter(t, router, ids[0], source)
	target := draftCompileDocument()
	target.Outbounds = []drafts.OutboundConfig{
		{OutboundConfig: ir.OutboundConfig{ID: "target-dep", Tag: "dependency", Protocol: ir.ProtocolFreedom, DependencyOutboundID: "outbound-2"}},
		{OutboundConfig: ir.OutboundConfig{ID: "target-dial", Tag: "dialer", Protocol: ir.ProtocolFreedom}},
	}
	target.Inbounds[0].DefaultOutboundID = "outbound-1"
	target.Inbounds[0].Sockopt.DialerProxy = "reserved-dangling"
	before := patchDraftThroughRouter(t, router, ids[1], target)
	request := func(tag, dep, dial string) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		body := fmt.Sprintf(`{"target_node_id":%q,"tag":%q,"dependency_outbound_id":%q,"dialer_proxy_outbound_id":%q}`, ids[1], tag, dep, dial)
		router.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1/nodes/"+ids[0]+"/outbounds/saved-source/copy", strings.NewReader(body)))
		return rec
	}
	for _, tc := range []struct {
		tag, dep, dial string
		status         int
	}{
		{"reserved-dangling", "target-dep", "target-dial", 409},
		{"copy", "missing", "target-dial", 404},
		{"copy", "target-dep", "", 400},
	} {
		rec := request(tc.tag, tc.dep, tc.dial)
		read := bindingRequest[drafts.DraftView](t, router, "GET", "/api/v1/nodes/"+ids[1]+"/draft", "")
		if rec.Code != tc.status || !reflect.DeepEqual(read.Draft, before) {
			t.Fatalf("rejected reference HTTP=%d, expected %d, or wrote", rec.Code, tc.status)
		}
	}
	// The new SaveTx write boundary fails in real SQLite, without changing old providers.
	if _, err := db.Exec(`CREATE TRIGGER fail_outbound_copy BEFORE UPDATE ON node_drafts BEGIN SELECT RAISE(ABORT,'outbound_copy_save_failure'); END`); err != nil {
		t.Fatal(err)
	}
	zero, err := controller.Services.OutboundCopier.CopyOutbound(context.Background(), ids[0], "saved-source", ids[1], templates.OutboundCopyInput{Tag: "copy", DependencyOutboundID: "target-dep", DialerProxyOutboundID: "target-dial"})
	if err == nil || !strings.Contains(err.Error(), "outbound_copy_save_failure") || !reflect.DeepEqual(zero, templates.OutboundCopyResult{}) {
		t.Fatal("save failure lost cause or returned a result")
	}
	rec := request("copy", "target-dep", "target-dial")
	read := bindingRequest[drafts.DraftView](t, router, "GET", "/api/v1/nodes/"+ids[1]+"/draft", "")
	if rec.Code != 500 || !reflect.DeepEqual(read.Draft, before) {
		t.Fatal("save failure committed a copy")
	}
	if _, err := db.Exec(`DROP TRIGGER fail_outbound_copy`); err != nil {
		t.Fatal(err)
	}
	rec = request("copy", "target-dep", "target-dial")
	read = bindingRequest[drafts.DraftView](t, router, "GET", "/api/v1/nodes/"+ids[1]+"/draft", "")
	if rec.Code != 200 || read.Draft.Version != before.Version+1 {
		t.Fatal("copy did not save")
	}
	copy := read.Draft.Document.Outbounds[2]
	if copy.ID != "outbound-3" || copy.DependencyOutboundID != "target-dep" || copy.Sockopt.DialerProxy != "dialer" || !reflect.DeepEqual(read.Draft.Document.Outbounds[:2], before.Document.Outbounds) || !reflect.DeepEqual(read.Draft.Document.Inbounds, before.Document.Inbounds) {
		t.Fatal("known dangling reference or explicit mapping changed")
	}
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1/nodes/"+ids[1]+"/draft/compile", strings.NewReader(`{}`)))
	if rec.Code != 500 {
		t.Fatal("copy concealed existing missing reference")
	}
}

func TestOutboundCopyOrdinaryVLESSDownloadMappingsAndWriteRollback(t *testing.T) {
	_, db, controller, ids := inboundCopyFixture(t)
	router := httpapi.BuildRouter(controller.Services)
	source := draftCompileDocument()
	id := "worker-upstream"
	source.Outbounds[0].ID = "saved-vless"
	source.Outbounds[0].Protocol = ir.ProtocolVLESS
	source.Outbounds[0].DependencyOutboundID = "source-dependency"
	source.Outbounds[0].Sockopt.DialerProxy = "source-common"
	source.Outbounds[0].VLESS = outbound.VLESSConfig{ID: &id, Transport: transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{}}, Security: security.SecurityConfig{Kind: security.KindNone}, DownloadSettings: &outbound.XHTTPDownloadSettings{Sockopt: &advanced.SockoptConfig{DialerProxy: "source-download"}}}
	original := patchDraftThroughRouter(t, router, ids[0], source)
	target := draftCompileDocument()
	target.Outbounds = []drafts.OutboundConfig{
		{OutboundConfig: ir.OutboundConfig{ID: "dependency", Tag: "dep-tag", Protocol: ir.ProtocolFreedom}},
		{OutboundConfig: ir.OutboundConfig{ID: "common", Tag: "common-tag", Protocol: ir.ProtocolFreedom}},
		{OutboundConfig: ir.OutboundConfig{ID: "download", Tag: "download-tag", Protocol: ir.ProtocolFreedom}, VLESS: outbound.VLESSConfig{DownloadSettings: &outbound.XHTTPDownloadSettings{Sockopt: &advanced.SockoptConfig{DialerProxy: "inactive-dangling"}}}},
	}
	before := patchDraftThroughRouter(t, router, ids[1], target)
	request := func(tag, download string, optional bool) *httptest.ResponseRecorder {
		body := fmt.Sprintf(`{"target_node_id":%q,"tag":%q,"dependency_outbound_id":"dependency","dialer_proxy_outbound_id":"common"`, ids[1], tag)
		if optional {
			body += fmt.Sprintf(`,"download_dialer_proxy_outbound_id":%q`, download)
		}
		body += "}"
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1/nodes/"+ids[0]+"/outbounds/saved-vless/copy", strings.NewReader(body)))
		return rec
	}
	for _, tc := range []struct {
		tag, download string
		optional      bool
		status        int
	}{{"copy", "", false, 400}, {"copy", "", true, 400}, {"copy", "missing", true, 404}, {"inactive-dangling", "download", true, 409}} {
		rec := request(tc.tag, tc.download, tc.optional)
		after := bindingRequest[drafts.DraftView](t, router, "GET", "/api/v1/nodes/"+ids[1]+"/draft", "")
		if rec.Code != tc.status || !reflect.DeepEqual(before, after.Draft) {
			t.Fatalf("download failure wrote or HTTP=%d want=%d", rec.Code, tc.status)
		}
	}
	// AFTER UPDATE proves the target write completed before the readback failure.
	if _, err := db.Exec(`CREATE TRIGGER corrupt_copy_readback AFTER UPDATE ON node_drafts WHEN NEW.node_id='` + ids[1] + `' BEGIN UPDATE node_drafts SET document='{"schema_version":"unsupported-fixture"}' WHERE node_id=NEW.node_id; END`); err != nil {
		t.Fatal(err)
	}
	zero, err := controller.Services.OutboundCopier.CopyOutbound(context.Background(), ids[0], "saved-vless", ids[1], templates.OutboundCopyInput{Tag: "copy", DependencyOutboundID: "dependency", DialerProxyOutboundID: "common", DownloadDialerProxyOutboundID: "download"})
	if err == nil || !strings.Contains(err.Error(), "schema_version is unsupported") || !reflect.DeepEqual(zero, templates.OutboundCopyResult{}) {
		t.Fatal("write/readback failure cause or zero result differs", err)
	}
	if rec := request("copy", "download", true); rec.Code != 500 {
		t.Fatal("readback failure HTTP differs")
	}
	after := bindingRequest[drafts.DraftView](t, router, "GET", "/api/v1/nodes/"+ids[1]+"/draft", "")
	if !reflect.DeepEqual(before, after.Draft) {
		t.Fatal("target write did not roll back")
	}
	if _, err := db.Exec(`DROP TRIGGER corrupt_copy_readback`); err != nil {
		t.Fatal(err)
	}
	if rec := request("copy", "download", true); rec.Code != 200 {
		t.Fatal(rec.Body.String())
	}
	after = bindingRequest[drafts.DraftView](t, router, "GET", "/api/v1/nodes/"+ids[1]+"/draft", "")
	want := original.Document.Outbounds[0]
	want.ID = "outbound-1"
	want.Tag = "copy"
	want.DependencyOutboundID = "dependency"
	want.Sockopt.DialerProxy = "common-tag"
	// Independent expected carrier uses the saved source, with only the explicit three references changed.
	d := *want.VLESS.DownloadSettings
	s := *d.Sockopt
	s.DialerProxy = "download-tag"
	d.Sockopt = &s
	want.VLESS.DownloadSettings = &d
	if after.Draft.Version != before.Version+1 || !reflect.DeepEqual(after.Draft.Document.Outbounds[3], want) || !reflect.DeepEqual(after.Draft.Document.Outbounds[:3], before.Document.Outbounds) {
		t.Fatal("complete carrier or independent mapping differs")
	}
	unchanged := bindingRequest[drafts.DraftView](t, router, "GET", "/api/v1/nodes/"+ids[0]+"/draft", "")
	if !reflect.DeepEqual(unchanged.Draft, original) {
		t.Fatal("source changed")
	}
	// Mapping must also apply to an inactive VLESS arm on an original six-class source.
	source.Outbounds[0].Protocol = ir.ProtocolFreedom
	patchDraftThroughRouter(t, router, ids[0], source)
	if request("inactive-copy", "", false).Code != 400 || request("inactive-copy", "download", true).Code != 200 {
		t.Fatal("inactive download mapping not enforced")
	}
}
