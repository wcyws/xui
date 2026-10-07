package security

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

func TestRealityShortIDHandler(t *testing.T) {
	cause := errors.New("private cause must not be exposed")
	for _, test := range []struct {
		name     string
		generate RealityShortIDGenerator
		status   int
		body     string
	}{
		{"success", func() (string, error) {
			return "0123456789abcdef", nil
		}, 200, `"data":{"short_id":"0123456789abcdef"}`},
		{"unavailable", nil, 503, `"code":"UNAVAILABLE"`},
		{"failure", func() (string, error) {
			return "must not leak", cause
		}, 500, `"code":"INTERNAL_ERROR"`},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/?seed=ignored", strings.NewReader("invalid body ignored"))
			r = r.WithContext(common.WithRequestID(r.Context(), "short-id-request"))
			w := httptest.NewRecorder()
			err := NewRealityShortIDHandler(test.generate).HandleGenerateRealityShortID(w, r)
			if w.Code != test.status || w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Body.String(), test.body) || !strings.Contains(w.Body.String(), `"request_id":"short-id-request"`) {
				t.Fatal("response contract mismatch")
			}
			if test.status != http.StatusOK && strings.Contains(w.Body.String(), `"data"`) {
				t.Fatal("failed generation must have no data")
			}
			if test.name == "failure" && (!errors.Is(err, cause) || strings.Contains(w.Body.String(), "must not leak") || strings.Contains(w.Body.String(), cause.Error())) {
				t.Fatal("failure must preserve cause without exposing data or cause")
			}
		})
	}
}

func TestRealityShortIDWriterFailure(t *testing.T) {
	cause, writerCause := errors.New("random failed"), errors.New("write failed")
	h := NewRealityShortIDHandler(func() (string, error) { return "", cause })
	err := h.HandleGenerateRealityShortID(failedWriter{http.Header{}, writerCause}, httptest.NewRequest(http.MethodPost, "/", nil))
	if !errors.Is(err, cause) || !errors.Is(err, writerCause) {
		t.Fatal("both causes must remain observable")
	}
}
