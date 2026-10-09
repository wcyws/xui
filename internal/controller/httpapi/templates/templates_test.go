package templates

import (
	"context"
	"errors"
	domain "github.com/wcyws/xui/internal/controller/templates"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type stub struct {
	calls   int
	failure error
}

func (s *stub) CreateTemplate(context.Context, domain.TemplateInput) (domain.TemplateView, error) {
	s.calls++
	return domain.TemplateView{ID: "actual"}, s.failure
}
func (s *stub) UpdateTemplate(context.Context, string, domain.TemplateInput) (domain.TemplateView, error) {
	s.calls++
	return domain.TemplateView{}, s.failure
}
func (s *stub) DeleteTemplate(context.Context, string) (domain.DeleteReport, error) {
	s.calls++
	return domain.DeleteReport{TemplateID: "actual"}, s.failure
}
func (s *stub) ListTemplates(context.Context) ([]domain.TemplateView, error) {
	s.calls++
	return []domain.TemplateView{}, s.failure
}
func (s *stub) GetTemplate(context.Context, string) (domain.TemplateView, error) {
	s.calls++
	return domain.TemplateView{ID: "actual"}, s.failure
}
func (s *stub) InstantiateTemplate(context.Context, string, domain.InstantiateInput) (domain.InstantiateResult, error) {
	s.calls++
	return domain.InstantiateResult{}, s.failure
}
func TestBodyfulSchemaAndBodylessDoNotRead(t *testing.T) {
	s := &stub{}
	h := NewHandler(s)
	for _, tc := range []struct{ body, code string }{
		{`{}`, "INVALID_ARGUMENT"}, {`null`, "INVALID_ARGUMENT"}, {`{"type":"outbound","name":null,"source_node_id":"n","source_outbound_id":"o"}`, "INVALID_ARGUMENT"},
		{`{"type":"outbound","name":"n","source_node_id":"n","source_outbound_id":"o","payload":"secret"}`, "INVALID_ARGUMENT"},
		{`[]`, "API_BAD_JSON"}, {`1`, "API_BAD_JSON"}, {`{"type":3}`, "API_BAD_JSON"}, {`{`, "API_BAD_JSON"}, {`{} {}`, "API_BAD_JSON"},
	} {
		r := httptest.NewRequest("POST", "/", strings.NewReader(tc.body))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 400 || !strings.Contains(w.Body.String(), tc.code) {
			t.Fatalf("schema response %d %s", w.Code, w.Body)
		}
		if s.calls != 0 {
			t.Fatal("bad request reached service")
		}
	}
	for _, method := range []string{"GET", "DELETE"} {
		r := httptest.NewRequest(method, "/", nil)
		r.SetPathValue("id", "actual")
		r.Body = neverRead{}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.Body = neverRead{}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"data":[]`) {
		t.Fatal("bodyless empty list differs")
	}
}

type neverRead struct{}

func (neverRead) Read([]byte) (int, error) { panic("bodyless read") }
func (neverRead) Close() error             { return nil }

type brokenWriter struct{ cause error }

func (w brokenWriter) Header() http.Header       { return make(http.Header) }
func (w brokenWriter) WriteHeader(int)           {}
func (w brokenWriter) Write([]byte) (int, error) { return 0, w.cause }
func TestHandlerRetainsDomainAndWriterCauses(t *testing.T) {
	cause := errors.New("private SQL cause")
	writer := errors.New("writer cause")
	s := &stub{failure: cause}
	r := httptest.NewRequest("GET", "/", nil)
	err := NewHandler(s).Handle(brokenWriter{writer}, r)
	if !errors.Is(err, cause) || !errors.Is(err, writer) {
		t.Fatal("cause lost")
	}
}
