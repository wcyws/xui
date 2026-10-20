package warp_test

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/controller/httpapi"
	domainwarp "github.com/wcyws/xui/internal/controller/warp"
)

func TestWARPPublicHTTPInputContract(t *testing.T) {
	router := httpapi.BuildRouter(httpapi.Services{WARP: domainwarp.NewService(), SPA: http.NotFoundHandler()})
	for _, tc := range []struct{ action, body, code string }{
		{"generate", "null", "INVALID_ARGUMENT"}, {"generate", "", "API_BAD_JSON"}, {"generate", "[]", "API_BAD_JSON"}, {"generate", "{} {}", "API_BAD_JSON"},
		{"import", "null", "INVALID_ARGUMENT"}, {"import", "{}", "INVALID_ARGUMENT"}, {"import", `{"device_id":null}`, "INVALID_ARGUMENT"},
		{"import", `{"device_id":4}`, "API_BAD_JSON"}, {"import", `{"device_id":"x","access_token":"x","private_key":" "}`, "INVALID_ARGUMENT"},
		{"import", `{"device_id":"x","access_token":"x","private_key":null,"unknown":1}`, "INVALID_ARGUMENT"},
	} {
		t.Run(tc.action+tc.body, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/api/v1/warp/"+tc.action, strings.NewReader(tc.body))
			w := httptest.NewRecorder()
			router.ServeHTTP(w, r)
			var env struct {
				OK        bool   `json:"ok"`
				RequestID string `json:"request_id"`
				Error     struct {
					Code string `json:"code"`
				} `json:"error"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
				t.Fatal(err)
			}
			if w.Code != 400 || env.OK || env.Error.Code != tc.code || env.RequestID == "" || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("HTTP input contract: %d %s", w.Code, w.Body.String())
			}
		})
	}
	for _, action := range []string{"generate", "import"} {
		w := httptest.NewRecorder()
		httpapi.BuildRouter(httpapi.Services{SPA: http.NotFoundHandler()}).ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/warp/"+action, strings.NewReader("{}")))
		if w.Code != 503 || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("missing provider must be unavailable")
		}
	}
}

func TestWARPPublicHTTPUnknownFieldsAndSafeUpstreamFailure(t *testing.T) {
	requests := 0
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method == http.MethodPost {
			if r.URL.Path != "/v0a4005/reg" {
				t.Error("registration target differs")
			}
			_, _ = w.Write([]byte(`{"id":"device","token":"account-token","account":{"license":""},"config":{"client_id":"BAUG","interface":{"addresses":{"v4":"172.16.0.9"}},"peers":[{"public_key":"peer","endpoint":{"host":"actual.example:2408"}}]}}`))
			return
		}
		if r.Method != http.MethodGet || r.URL.EscapedPath() != "/v0a4005/reg/exact%2Fdevice" || r.Header.Get("Authorization") != "Bearer explicit-token" {
			t.Error("explicit account target differs")
		}
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"upstream-secret-body"}`))
	}))
	defer upstream.Close()
	// Exercise the actual router/service through a loopback TLS upstream. The
	// production constructor still clones its ordinary transport; no product
	// test endpoint or alternate account provider is introduced.
	original := http.DefaultTransport
	transport := upstream.Client().Transport.(*http.Transport).Clone()
	transport.TLSClientConfig.ServerName = upstream.Certificate().DNSNames[0]
	transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, upstream.Listener.Addr().String())
	}
	http.DefaultTransport = transport
	t.Cleanup(func() { http.DefaultTransport = original; transport.CloseIdleConnections() })
	router := httpapi.BuildRouter(httpapi.Services{WARP: domainwarp.NewService(), SPA: http.NotFoundHandler()})
	for _, tc := range []struct {
		action, body string
		status       int
	}{
		{"generate", `{"ignored":{"anything":null}}`, http.StatusOK},
		{"import", `{"device_id":"exact/device","access_token":"explicit-token","private_key":" original-private ","ignored":true}`, http.StatusServiceUnavailable},
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/warp/"+tc.action, strings.NewReader(tc.body)))
		var envelope struct {
			OK        bool                           `json:"ok"`
			RequestID string                         `json:"request_id"`
			Data      domainwarp.WARPParameters      `json:"data"`
			Error     struct{ Code, Message string } `json:"error"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil {
			t.Fatal(err)
		}
		if w.Code != tc.status || envelope.RequestID == "" || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("public envelope, status or cache contract differs")
		}
		if tc.status == http.StatusOK {
			if !envelope.OK || envelope.Data.Account.DeviceID != "device" || envelope.Data.Account.AccessToken != "account-token" || envelope.Data.Account.PrivateKey != envelope.Data.WireGuard.PrivateKey || !envelope.Data.WireGuard.NoKernelTun || envelope.Data.WireGuard.DomainStrategy != "ForceIPv4v6" {
				t.Fatal("success lost same-response parameters")
			}
		} else if envelope.OK || envelope.Error.Code != "UNAVAILABLE" || !strings.Contains(envelope.Error.Message, "HTTP 401") || strings.Contains(w.Body.String(), "upstream-secret") || strings.Contains(w.Body.String(), "explicit-token") || strings.Contains(w.Body.String(), "exact/device") || strings.Contains(w.Body.String(), "original-private") {
			t.Fatal("upstream failure changed category or exposed private input/body")
		}
	}
	if requests != 2 {
		t.Fatal("unexpected extra upstream action")
	}
}
