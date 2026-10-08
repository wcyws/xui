package templates_test

import (
	"encoding/json"
	templatehttp "github.com/wcyws/xui/internal/controller/httpapi/templates"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCopyInboundStrictRequestIsLocalToNewEndpoint(t *testing.T) {
	good := `{"target_node_id":"target","tag":"copy","port":443,"default_outbound_id":"","binding_defaults":{}}`
	cases := []struct {
		body, code string
		status     int
	}{
		{good, "UNAVAILABLE", 503},
		{`{}`, "INVALID_ARGUMENT", 400},
		{`null`, "INVALID_ARGUMENT", 400},
		{strings.Replace(good, `"port":443`, `"port":"443"`, 1), "API_BAD_JSON", 400},
		{strings.Replace(good, `"port":443`, `"port":null`, 1), "INVALID_ARGUMENT", 400},
		{strings.Replace(good, `"binding_defaults":{}`, `"binding_defaults":{"client":null}`, 1), "INVALID_ARGUMENT", 400},
		{strings.Replace(good, `"binding_defaults":{}`, `"binding_defaults":{"client":1}`, 1), "API_BAD_JSON", 400},
		{strings.TrimSuffix(good, "}") + `,"client_id":null}`, "INVALID_ARGUMENT", 400},
	}
	for _, test := range cases {
		t.Run(test.code+test.body, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest("POST", "/api/v1/nodes/source/inbounds/inbound/copy", strings.NewReader(test.body))
			request.SetPathValue("id", "source")
			request.SetPathValue("inbound_id", "inbound")
			templatehttp.NewCopyHandler(nil).ServeHTTP(recorder, request)
			var reply struct {
				OK        bool   `json:"ok"`
				RequestID string `json:"request_id"`
				Error     struct {
					Code string `json:"code"`
				} `json:"error"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &reply); err != nil {
				t.Fatal(err)
			}
			if recorder.Code != test.status || reply.OK || reply.Error.Code != test.code || reply.RequestID == "" {
				t.Fatalf("unexpected result: %d %s", recorder.Code, recorder.Body.String())
			}
		})
	}
}
