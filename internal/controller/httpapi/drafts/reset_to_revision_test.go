package drafts_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/drafts"
	httpdrafts "github.com/wcyws/xui/internal/controller/httpapi/drafts"
)

type resetAdapterSpy struct {
	node, id string
	calls    int
	err      error
}

func (s *resetAdapterSpy) ResetDraftToRevision(_ context.Context, node, id string) (drafts.Draft, error) {
	s.node = node
	s.id = id
	s.calls++
	return drafts.Draft{}, s.err
}

func TestResetAdapterRequiredIDUnavailableAndObservableWriter(t *testing.T) {
	spy := &resetAdapterSpy{}
	handler := httpdrafts.NewResetHandler(spy)
	for _, body := range []string{`{}`, `{"revision_id":""}`, `{`} {
		w := httptest.NewRecorder()
		_ = handler.HandleResetDraftToRevision(w, httptest.NewRequest("POST", "/", strings.NewReader(body)))
		if w.Code != 400 || spy.calls != 0 {
			t.Fatal("invalid body must not call service")
		}
	}
	request := httptest.NewRequest("POST", "/", strings.NewReader(`{"revision_id":" opaque "}`))
	request.SetPathValue("id", "node/exact")
	cause := errors.New("original provider")
	spy.err = derrors.New(derrors.CodeNotFound, "safe missing").WithWrap(cause)
	writer := &diffBrokenWriter{header: http.Header{}, err: io.ErrClosedPipe}
	err := handler.HandleResetDraftToRevision(writer, request)
	if !errors.Is(err, cause) || !errors.Is(err, io.ErrClosedPipe) || spy.id != " opaque " || spy.node != "node/exact" || spy.calls != 1 {
		t.Fatal("exact IDs or writer/provider causes lost")
	}
	w := httptest.NewRecorder()
	_ = httpdrafts.NewResetHandler(nil).HandleResetDraftToRevision(w, httptest.NewRequest("POST", "/", strings.NewReader(`{"revision_id":"id"}`)))
	if w.Code != 503 {
		t.Fatal("nil dependency must be unavailable")
	}
}
