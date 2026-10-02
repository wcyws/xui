package clients_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	clienthttp "github.com/wcyws/xui/internal/controller/httpapi/clients"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
)

func TestAssignRequiresExactCompleteBindingBody(t *testing.T) {
	// A real unavailable repository distinguishes rejected input from input
	// that reaches persistence. Persistent success is proved through app/router.
	handler := clienthttp.NewAssignHandler(domainclients.NewClientAssigner((*storeclients.Repository)(nil)))
	for _, tc := range []struct {
		body string
		code common.APICode
	}{
		{`{"inbound_ids":[],"enabled":false}`, common.APIInvalidArgument},
		{`{"node_id":"node","enabled":false}`, common.APIInvalidArgument},
		{`{"node_id":"node","inbound_ids":[]}`, common.APIInvalidArgument},
		{`{"node_id":null,"inbound_ids":[],"enabled":false}`, common.APIInvalidArgument},
		{`{"node_id":"node","inbound_ids":null,"enabled":false}`, common.APIInvalidArgument},
		{`{"node_id":"node","inbound_ids":[],"enabled":null}`, common.APIInvalidArgument},
		{`{"node_id":"node","inbound_ids":[],"enabled":false,"quota_bytes":null}`, common.APIInvalidArgument},
		{`{"node_id":"node","inbound_ids":[],"enabled":false,"client_id":"other"}`, common.APIInvalidArgument},
		{`null`, common.APIInvalidArgument},
		{`{"node_id":"node","inbound_ids":[],"enabled":"false"}`, common.APIBadJSON},
		{`{"node_id":"node","inbound_ids":[],"enabled":false} {}`, common.APIBadJSON},
		{`[]`, common.APIBadJSON},
		{`{"node_id":"node","inbound_ids":[],"enabled":false}`, common.APIUnavailable},
	} {
		t.Run(tc.body, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/api/v1/clients/exact-id/assign", strings.NewReader(tc.body))
			r.SetPathValue("id", "exact-id")
			r = r.WithContext(common.WithRequestID(context.Background(), "req-binding"))
			w := httptest.NewRecorder()
			err := handler.HandleAssignClient(w, r)
			var envelope struct {
				OK        bool            `json:"ok"`
				RequestID string          `json:"request_id"`
				Error     common.APIError `json:"error"`
			}
			if decodeErr := json.Unmarshal(w.Body.Bytes(), &envelope); decodeErr != nil {
				t.Fatal(decodeErr)
			}
			if err == nil || envelope.OK || envelope.Error.Code != tc.code || envelope.RequestID != "req-binding" {
				t.Fatalf("response = %s; error=%v", w.Body, err)
			}
			if tc.code == common.APIUnavailable && !errors.Is(err, derrors.ErrUnavailable) {
				t.Fatalf("provider cause lost: %v", err)
			}
		})
	}
}

func TestAssignPreservesProviderAndResponseWriterErrors(t *testing.T) {
	h := clienthttp.NewAssignHandler(domainclients.NewClientAssigner((*storeclients.Repository)(nil)))
	r := httptest.NewRequest(http.MethodPost, "/api/v1/clients/id/assign", strings.NewReader(`{"node_id":"node","inbound_ids":[],"enabled":false}`))
	r.SetPathValue("id", "id")
	cause := errors.New("response write failed")
	err := h.HandleAssignClient(bindingFailedWriter{cause: cause}, r)
	if !errors.Is(err, cause) || !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("joined errors = %v", err)
	}
}

type bindingFailedWriter struct{ cause error }

func (bindingFailedWriter) Header() http.Header         { return make(http.Header) }
func (bindingFailedWriter) WriteHeader(int)             {}
func (w bindingFailedWriter) Write([]byte) (int, error) { return 0, w.cause }
