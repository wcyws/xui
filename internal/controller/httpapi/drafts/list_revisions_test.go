package drafts_test

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/controller/drafts"
	httpdrafts "github.com/wcyws/xui/internal/controller/httpapi/drafts"
)

type listAdapterSpy struct {
	calls int
	node  string
}

func (s *listAdapterSpy) ListRevisions(_ context.Context, node string) ([]drafts.NodeRevision, error) {
	s.calls++
	s.node = node
	return []drafts.NodeRevision{}, nil
}
func TestListAdapterBodylessEmptyAndUnavailable(t *testing.T) {
	spy := &listAdapterSpy{}
	r := httptest.NewRequest("GET", "/", strings.NewReader("ignored invalid JSON"))
	r.SetPathValue("id", "exact/node")
	w := httptest.NewRecorder()
	_ = httpdrafts.NewListRevisionsHandler(spy).HandleListRevisions(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"data":[]`) || spy.calls != 1 || spy.node != "exact/node" {
		t.Fatal("bodyless GET/empty []/exact ID lost")
	}
	w = httptest.NewRecorder()
	_ = httpdrafts.NewListRevisionsHandler(nil).HandleListRevisions(w, r)
	if w.Code != 503 {
		t.Fatal("nil list dependency must be unavailable")
	}
}
