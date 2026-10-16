package dashboard_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"

	domain "github.com/wcyws/xui/internal/controller/dashboard"
	api "github.com/wcyws/xui/internal/controller/httpapi/dashboard"
)

type clientHistoryFailure struct{ cause error }

func (f *clientHistoryFailure) GetClientTrafficHistory(_ context.Context, q domain.ClientTrafficHistoryQuery) (domain.ClientTrafficHistory, error) {
	if q.Limit != 200 {
		panic("default history limit changed")
	}
	return domain.ClientTrafficHistory{}, f.cause
}
func TestClientHistoryHandlerRetainsCauseAndUsesExistingParser(t *testing.T) {
	q := "?from=2026-10-16T00:00:00Z&to=2026-10-17T00:00:00Z"
	cause := errors.New("private database error")
	h := api.NewClientTrafficHistoryHandler(&clientHistoryFailure{cause})
	w := httptest.NewRecorder()
	e := h.HandleGetClientTrafficHistory(w, httptest.NewRequest("GET", "/"+q, nil))
	if !errors.Is(e, cause) || w.Code != 500 {
		t.Fatal(w.Code, e)
	}
	for _, suffix := range []string{"&limit=0", "&limit=501", "&from=2026-10-16T00:00:00Z", "&cursor=", "&limit=-1"} {
		w = httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/"+q+suffix, nil))
		if w.Code != 400 || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	var nilReader *clientHistoryFailure
	w = httptest.NewRecorder()
	api.NewClientTrafficHistoryHandler(nilReader).ServeHTTP(w, httptest.NewRequest("GET", "/"+q, nil))
	if w.Code != 503 {
		t.Fatal(w.Code, w.Body.String())
	}
}
