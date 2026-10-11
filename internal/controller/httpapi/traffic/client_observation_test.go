package traffic

import (
	"context"
	"errors"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	domain "github.com/wcyws/xui/internal/controller/traffic"
	"net/http/httptest"
	"strings"
	"testing"
)

type observationHTTPReader struct {
	calls int
	err   error
}

func (r *observationHTTPReader) GetClientObservation(context.Context, string) (domain.ClientObservation, error) {
	r.calls++
	return domain.ClientObservation{ClientID: "exact", Nodes: []domain.ClientNodeObservation{}}, r.err
}
func TestClientObservationHTTPEnvelopeAndCause(t *testing.T) {
	for _, x := range []struct {
		id      string
		failure error
		status  int
		absent  bool
	}{{"exact", nil, 200, false}, {"", nil, 400, false}, {"exact", nil, 503, true}, {"exact", derrors.ErrNotFound, 404, false}, {"exact", errors.New("SQL read failure"), 500, false}} {
		r := &observationHTTPReader{err: x.failure}
		var dep ClientObservationReader = r
		if x.absent {
			dep = nil
		}
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/", nil)
		req.SetPathValue("id", x.id)
		err := NewClientObservationHandler(dep).HandleGetClientObservation(w, req)
		if w.Code != x.status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(w.Code, w.Body.String())
		}
		if x.failure != nil && !errors.Is(err, x.failure) {
			t.Fatal(err)
		}
		if x.status != 200 && strings.Contains(w.Body.String(), `"data"`) {
			t.Fatal("failure has data")
		}
		if x.absent || x.id == "" {
			if r.calls != 0 {
				t.Fatal("invalid request called provider")
			}
		} else if r.calls != 1 {
			t.Fatal(r.calls)
		}
	}
}
