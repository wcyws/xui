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
	err   error
	calls int
}

func (s *failingExporter) ExportStaticSubscription(context.Context, ex.ExportRequest) (ex.ExportResult, error) {
	s.calls++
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
	r = httptest.NewRequest("POST", "/api/v1/subscriptions/export", strings.NewReader(`{`))
	w = httptest.NewRecorder()
	if err = handler.HandleExportSubscription(w, r); err == nil || w.Code != 400 || provider.calls != 1 || !strings.Contains(w.Body.String(), "API_BAD_JSON") {
		t.Fatal(w.Code, w.Body.String(), err)
	}
}
