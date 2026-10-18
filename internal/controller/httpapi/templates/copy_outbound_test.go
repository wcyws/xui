package templates_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	httpcopy "github.com/wcyws/xui/internal/controller/httpapi/templates"
	"github.com/wcyws/xui/internal/controller/templates"
)

type outboundCopyBoundary func(context.Context, string, string, string, templates.OutboundCopyInput) (templates.OutboundCopyResult, error)

func (f outboundCopyBoundary) CopyOutbound(ctx context.Context, s, o, t string, i templates.OutboundCopyInput) (templates.OutboundCopyResult, error) {
	return f(ctx, s, o, t, i)
}
func TestOutboundCopyHTTPStrictFourStrings(t *testing.T) {
	for _, tc := range []struct {
		body, code string
		status     int
	}{
		{`{}`, "INVALID_ARGUMENT", 400},
		{`null`, "INVALID_ARGUMENT", 400},
		{`{"target_node_id":"target","tag":"copy","dependency_outbound_id":""}`, "INVALID_ARGUMENT", 400},
		{`{"target_node_id":null,"tag":"copy","dependency_outbound_id":"","dialer_proxy_outbound_id":""}`, "INVALID_ARGUMENT", 400},
		{`{"target_node_id":"target","tag":"copy","dependency_outbound_id":"","dialer_proxy_outbound_id":"","extra":true}`, "INVALID_ARGUMENT", 400},
		{`{"target_node_id":"target","tag":"copy","dependency_outbound_id":2,"dialer_proxy_outbound_id":""}`, "API_BAD_JSON", 400},
		{`{"target_node_id":"target","tag":"copy","dependency_outbound_id":"","dialer_proxy_outbound_id":"","download_dialer_proxy_outbound_id":null}`, "INVALID_ARGUMENT", 400},
		{`{"target_node_id":"target","tag":"copy","dependency_outbound_id":"","dialer_proxy_outbound_id":"","download_dialer_proxy_outbound_id":3}`, "API_BAD_JSON", 400},
		{`[]`, "API_BAD_JSON", 400},
		{`{`, "API_BAD_JSON", 400},
		{`{"target_node_id":"target","tag":"copy","dependency_outbound_id":"","dialer_proxy_outbound_id":""} {}`, "API_BAD_JSON", 400},
	} {
		t.Run(tc.body, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h := httpcopy.NewOutboundCopyHandler(nil)
			h.ServeHTTP(rec, httptest.NewRequest("POST", "/", strings.NewReader(tc.body)))
			var response struct {
				Error struct {
					Code string `json:"code"`
				} `json:"error"`
			}
			_ = json.Unmarshal(rec.Body.Bytes(), &response)
			if rec.Code != tc.status || response.Error.Code != tc.code {
				t.Fatalf("status=%d code=%s", rec.Code, response.Error.Code)
			}
		})
	}
}
func TestOutboundCopyHTTPPreservesProviderCauseAndRequestID(t *testing.T) {
	cause := errors.New("public fixture storage failure")
	provider := derrors.New("drafts.repo_save_failed", "draft save failed").WithWrap(cause)
	h := httpcopy.NewOutboundCopyHandler(outboundCopyBoundary(func(_ context.Context, source, id, target string, input templates.OutboundCopyInput) (templates.OutboundCopyResult, error) {
		if source != "source" || id != "saved" || target != " target " || input.Tag != " copied " || input.DependencyOutboundID != "dep" || input.DialerProxyOutboundID != "dial" {
			t.Fatal("wire strings changed")
		}
		return templates.OutboundCopyResult{}, provider
	}))
	rec := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/", strings.NewReader(`{"target_node_id":" target ","tag":" copied ","dependency_outbound_id":"dep","dialer_proxy_outbound_id":"dial"}`))
	r.SetPathValue("id", "source")
	r.SetPathValue("outbound_id", "saved")
	r = r.WithContext(common.WithRequestID(r.Context(), "outbound-request"))
	err := h.HandleCopyOutbound(rec, r)
	if !errors.Is(err, cause) || rec.Code != 500 || !strings.Contains(rec.Body.String(), "outbound-request") || strings.Contains(rec.Body.String(), cause.Error()) {
		t.Fatal("provider error mapping/cause/request_id differs")
	}
}
