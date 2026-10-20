package warp_test

import (
	"encoding/json"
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
