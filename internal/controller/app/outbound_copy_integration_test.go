package app

import (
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
