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

type failingBatch struct {
	calls int
	err   error
}

func (s *failingBatch) ExportAllClients(context.Context, ex.ExportAllClientsRequest) (ex.ExportAllClientsResult, error) {
	s.calls++
	return ex.ExportAllClientsResult{}, s.err
}
func TestAllClientsHTTPWireAndCause(t *testing.T) {
	provider := &failingBatch{err: de.Unavailable("export unavailable", "proof").WithWrap(errors.New("private storage cause"))}
	h := httpx.NewAllClientsHandler(provider)
	for _, body := range []string{`{`, `{"clients":"wrong"}`, `{"clients":[{"local_socks_port":1.5}]}`, `{"clients":[{"local_socks_port":"1080"}]}`} {
		w := httptest.NewRecorder()
		err := h.HandleExportAllClients(w, httptest.NewRequest("POST", "/", strings.NewReader(body)))
		if err == nil || w.Code != 400 || provider.calls != 0 || !strings.Contains(w.Body.String(), "API_BAD_JSON") {
			t.Fatal(w.Code, w.Body.String(), err)
		}
	}
	w := httptest.NewRecorder()
	err := h.HandleExportAllClients(w, httptest.NewRequest("POST", "/", strings.NewReader(`{"clients":[]}`)))
	if !errors.Is(err, provider.err) || w.Code != 503 || provider.calls != 1 || strings.Contains(w.Body.String(), "private storage") || strings.Contains(w.Body.String(), "\"data\"") {
		t.Fatal(w.Code, w.Body.String(), err)
	}
	real := httpx.NewAllClientsHandler(ex.NewService(nil, nil, nil, nil, nil, nil, nil, nil))
	for _, body := range []string{`{}`, `null`, `{"clients":null}`, `{"clients":[]}`, `{"clients":[{"client_id":"a","format":"raw","selection":[]}]}`} {
		w := httptest.NewRecorder()
		e := real.HandleExportAllClients(w, httptest.NewRequest("POST", "/", strings.NewReader(body)))
		if !errors.Is(e, de.ErrInvalid) || w.Code != 400 {
			t.Fatal(w.Code, e)
		}
	}
}
