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
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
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
