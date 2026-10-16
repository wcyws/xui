package dashboard_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	domain "github.com/wcyws/xui/internal/controller/dashboard"
	dashboardhttp "github.com/wcyws/xui/internal/controller/httpapi/dashboard"
)

type scopeReader struct {
	id      string
	query   domain.NodeScopeHistoryQuery
	failure error
}

func (s *scopeReader) GetNodeScopeHistory(_ context.Context, id string, q domain.NodeScopeHistoryQuery) (domain.NodeScopeHistory, error) {
	s.id = id
	s.query = q
	return domain.NodeScopeHistory{NodeID: id, Scope: q.Scope, From: q.From, To: q.To}, s.failure
}
func TestScopeHistoryHTTPQueryAndCause(t *testing.T) {
	s := &scopeReader{}
	h := dashboardhttp.NewNodeScopeHistoryHandler(s)
	base := "/api/v1/nodes/path-only/scope-history?scope=client&from=2026-10-16T08:00:00%2B08:00&to=2026-10-17T00:00:00Z"
	r := httptest.NewRequest("GET", base, nil)
	r.SetPathValue("id", "exact/Node ?")
	w := httptest.NewRecorder()
	if err := h.HandleGetNodeScopeHistory(w, r); err != nil || w.Code != 200 || s.id != "exact/Node ?" || s.query.Limit != 200 || s.query.From.Location() != time.UTC {
		t.Fatal(w.Code, s, err)
	}
	for _, suffix := range []string{"&scope=inbound", "&limit=0", "&limit=501", "&limit=+1", "&limit=1.0", "&limit=", "&cursor=", "&from=", "&to=bad"} {
		w = httptest.NewRecorder()
		r = httptest.NewRequest("GET", base+suffix, nil)
		h.ServeHTTP(w, r)
		if w.Code != 400 || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(suffix, w.Code, w.Body.String())
		}
	}
	s.failure = errors.New("private DB cause")
	w = httptest.NewRecorder()
	r = httptest.NewRequest("GET", base, nil)
	r.SetPathValue("id", "target")
	err := h.HandleGetNodeScopeHistory(w, r)
	if !errors.Is(err, s.failure) || w.Code != 500 || strings.Contains(w.Body.String(), "private") || !strings.Contains(w.Body.String(), "INTERNAL_ERROR") {
		t.Fatal(w.Code, w.Body.String(), err)
	}
}
