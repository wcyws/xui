package export_test

import (
	"context"
	"errors"
	de "github.com/wcyws/xui/internal/contracts/errors"
	ex "github.com/wcyws/xui/internal/controller/export"
	httpx "github.com/wcyws/xui/internal/controller/httpapi/export"
	"net/http/httptest"
	"strings"
	"testing"
)

type failingExporter struct {
	err     error
	calls   int
	request ex.ExportRequest
}

func (s *failingExporter) ExportStaticSubscription(_ context.Context, request ex.ExportRequest) (ex.ExportResult, error) {
	s.calls++
	s.request = request
	return ex.ExportResult{}, s.err
}
func TestStaticHandlerKeepsMandatoryCauseAndUsesSharedMapper(t *testing.T) {
	cause := errors.New("private SQL failure")
	provider := &failingExporter{err: de.Unavailable("export storage unavailable", "proof").WithWrap(cause)}
	handler := httpx.NewHandler(provider)
	r := httptest.NewRequest("POST", "/api/v1/subscriptions/export", strings.NewReader(`{"client_id":"client","format":"raw","selection":[]}`))
	w := httptest.NewRecorder()
	err := handler.HandleExportSubscription(w, r)
	if !errors.Is(err, cause) || w.Code != 503 || provider.calls != 1 || strings.Contains(w.Body.String(), cause.Error()) {
		t.Fatal(w.Code, w.Body.String(), err)
	}
	r = httptest.NewRequest("POST", "/api/v1/subscriptions/export", strings.NewReader(`{"client_id":"client","format":"base64","selection":[]}`))
	w = httptest.NewRecorder()
	err = handler.HandleExportSubscription(w, r)
	if !errors.Is(err, cause) || w.Code != 503 || provider.calls != 2 || provider.request.Format != "base64" || strings.Contains(w.Body.String(), "xui-subscription-base64.txt") {
		t.Fatal(w.Code, w.Body.String(), err)
	}

	r = httptest.NewRequest("POST", "/api/v1/subscriptions/export", strings.NewReader(`{`))
	w = httptest.NewRecorder()
	if err = handler.HandleExportSubscription(w, r); err == nil || w.Code != 400 || provider.calls != 2 || !strings.Contains(w.Body.String(), "API_BAD_JSON") {
		t.Fatal(w.Code, w.Body.String(), err)
	}
}

func TestNativeWireTypedDecode(t *testing.T) {
	provider := &failingExporter{}
	for _, port := range []string{"23484", "null", "1.5", "\"23484\""} {
		before := provider.calls
		r := httptest.NewRequest("POST", "/api/v1/subscriptions/export", strings.NewReader(`{"client_id":"client","format":"xray_json","local_socks_port":`+port+`,"selection":[]}`))
		w := httptest.NewRecorder()
		err := httpx.NewHandler(provider).HandleExportSubscription(w, r)
		if port == "1.5" || port == `"23484"` {
			if err == nil || w.Code != 400 || provider.calls != before || !strings.Contains(w.Body.String(), "API_BAD_JSON") {
				t.Fatal(w.Code, w.Body.String(), err)
			}
		} else if err != nil || w.Code != 200 || provider.calls != before+1 || provider.request.Format != "xray_json" || port == "23484" && (provider.request.LocalSOCKSPort == nil || *provider.request.LocalSOCKSPort != 23484) || port == "null" && provider.request.LocalSOCKSPort != nil {
			t.Fatal(w.Code, w.Body.String(), err)
		}
	}
}

func TestNativeHTTPValidationBeforeProviders(t *testing.T) {
	selection := `[{"node_id":"node","inbound_id":"vless","advertised":{"host":"public.test","port":443}}]`
	for _, port := range []string{"", `,"local_socks_port":null`, `,"local_socks_port":0`, `,"local_socks_port":-1`, `,"local_socks_port":65536`} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/api/v1/subscriptions/export", strings.NewReader(`{"client_id":"client","format":"xray_json"`+port+`,"selection":`+selection+`}`))
		// Nil dependencies make any premature source/provider read fail the test.
		err := httpx.NewHandler(ex.NewService(nil, nil, nil, nil, nil, nil, nil, nil)).HandleExportSubscription(w, r)
		if !errors.Is(err, de.ErrInvalid) || w.Code != 400 || !strings.Contains(w.Body.String(), "INVALID_ARGUMENT") {
			t.Fatal(w.Code, w.Body.String(), err)
		}
	}
	cause := errors.New("native mandatory SQL failure")
	provider := &failingExporter{err: de.Unavailable("export storage unavailable", "native").WithWrap(cause)}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/api/v1/subscriptions/export", strings.NewReader(`{"client_id":"client","format":"xray_json","local_socks_port":23484,"selection":`+selection+`}`))
	err := httpx.NewHandler(provider).HandleExportSubscription(w, r)
	if !errors.Is(err, cause) || w.Code != 503 || provider.calls != 1 || strings.Contains(w.Body.String(), cause.Error()) || strings.Contains(w.Body.String(), "xui-xray-client.json") {
		t.Fatal(w.Code, w.Body.String(), err)
	}
}
