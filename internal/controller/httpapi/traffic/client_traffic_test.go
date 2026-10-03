package traffic

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/controller/httpapi/common"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	domain "github.com/wcyws/xui/internal/controller/traffic"
)

func TestClientTrafficHandlerProviderErrors(t *testing.T) {
	// Real unavailable repositories, not a successful substitute ledger.
	reader := domain.NewClientTrafficReader(storeclients.NewRepository(nil, nil), storetraffic.NewContributionRepository(nil))
	handler := NewClientTrafficHandler(reader)
	for _, tc := range []struct {
		id, code string
		status   int
	}{{"", "INVALID_ARGUMENT", 400}, {"client", "UNAVAILABLE", 503}} {
		t.Run(tc.code, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/ignored?client_id=other", strings.NewReader("not JSON"))
			req.SetPathValue("id", tc.id)
			req = req.WithContext(common.WithRequestID(req.Context(), "ledger-request"))
			rec := httptest.NewRecorder()
			if err := handler.HandleGetClientTraffic(rec, req); err == nil {
				t.Fatal("provider error lost")
			}
			var env struct {
				OK        bool   `json:"ok"`
				RequestID string `json:"request_id"`
				Error     struct {
					Code string `json:"code"`
				} `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
				t.Fatal(err)
			}
			if rec.Code != tc.status || env.OK || env.Error.Code != tc.code || env.RequestID != "ledger-request" || rec.Header().Get(common.RequestIDHeader) != "ledger-request" {
				t.Fatal("wrong error envelope")
			}
		})
	}
	req := httptest.NewRequest(http.MethodGet, "/ignored", nil)
	req.SetPathValue("id", "client")
	err := handler.HandleGetClientTraffic(trafficFailWriter{httptest.NewRecorder()}, req)
	if !errors.Is(err, errTrafficWrite) {
		t.Fatal("writer cause lost")
	}
}

var errTrafficWrite = errors.New("traffic writer failed")

type trafficFailWriter struct{ *httptest.ResponseRecorder }

func (trafficFailWriter) Write([]byte) (int, error) { return 0, errTrafficWrite }
