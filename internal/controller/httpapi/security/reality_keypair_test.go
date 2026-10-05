package security

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/controller/httpapi/common"
	modelsecurity "github.com/wcyws/xui/internal/xraymodel/security"
)

func TestRealityKeyPairHandler(t *testing.T) {
	cause := errors.New("private cause must not be exposed")
	for _, test := range []struct {
		name     string
		generate RealityKeyPairGenerator
		status   int
		body     string
	}{
		{"success", func() (modelsecurity.KeyPair, error) {
			return modelsecurity.KeyPair{PrivateKey: "private", PublicKey: "public"}, nil
		}, 200, `"data":{"private_key":"private","public_key":"public"}`},
		{"unavailable", nil, 503, `"code":"UNAVAILABLE"`},
		{"failure", func() (modelsecurity.KeyPair, error) {
			return modelsecurity.KeyPair{PrivateKey: "must not leak"}, cause
		}, 500, `"code":"INTERNAL_ERROR"`},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/?seed=ignored", strings.NewReader("invalid body ignored"))
			r = r.WithContext(common.WithRequestID(r.Context(), "pair-request"))
			w := httptest.NewRecorder()
			err := NewRealityKeyPairHandler(test.generate).HandleGenerateRealityKeyPair(w, r)
			if w.Code != test.status || w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Body.String(), test.body) || !strings.Contains(w.Body.String(), `"request_id":"pair-request"`) {
				t.Fatal("response contract mismatch")
			}
			if test.name == "failure" && (!errors.Is(err, cause) || strings.Contains(w.Body.String(), "private") || strings.Contains(w.Body.String(), `"data"`)) {
				t.Fatal("failure must preserve cause without exposing data or cause")
			}
		})
	}
}

type failedWriter struct {
	header http.Header
	cause  error
}

func (w failedWriter) Header() http.Header       { return w.header }
func (w failedWriter) WriteHeader(int)           {}
func (w failedWriter) Write([]byte) (int, error) { return 0, w.cause }

func TestRealityKeyPairWriterFailure(t *testing.T) {
	cause, writerCause := errors.New("random failed"), errors.New("write failed")
	h := NewRealityKeyPairHandler(func() (modelsecurity.KeyPair, error) { return modelsecurity.KeyPair{}, cause })
	err := h.HandleGenerateRealityKeyPair(failedWriter{http.Header{}, writerCause}, httptest.NewRequest(http.MethodPost, "/", nil))
	if !errors.Is(err, cause) || !errors.Is(err, writerCause) {
		t.Fatal("both causes must remain observable")
	}
}
