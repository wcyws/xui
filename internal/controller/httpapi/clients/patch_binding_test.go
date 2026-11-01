package clients_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	domainclients "github.com/wcyws/xui/internal/controller/clients"
	clienthttp "github.com/wcyws/xui/internal/controller/httpapi/clients"
)

func TestPatchBindingStrictPresenceCarrier(t *testing.T) {
	h := clienthttp.NewPatchBindingHandler(domainclients.NewNodeClientBindingUpdater(nil, nil))
	for _, tc := range []struct {
		body   string
		status int
	}{
		{`{"enabled":false}`, 503}, {`{"inbound_ids":[]}`, 503},
		{`{}`, 400}, {`null`, 400}, {`[]`, 400}, {`{"enabled":null}`, 400},
		{`{"inbound_ids":null}`, 400}, {`{"enabled":"false"}`, 400},
		{`{"inbound_ids":[1]}`, 400}, {`{"quota_bytes":1,"enabled":true}`, 400},
		{`{"node_id":"other","enabled":true}`, 400}, {`{"enabled":true}{}`, 400},
	} {
		t.Run(tc.body, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPatch, "/", strings.NewReader(tc.body))
			r.SetPathValue("node", "node")
			r.SetPathValue("client", "client")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
			}
			var body map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if _, ok := body["data"]; ok {
				t.Fatalf("failure has data: %s", w.Body.String())
			}
		})
	}
}
