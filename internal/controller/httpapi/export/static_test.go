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
