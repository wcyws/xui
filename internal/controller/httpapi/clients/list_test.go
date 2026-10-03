package clients_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	httpclients "github.com/wcyws/xui/internal/controller/httpapi/clients"
)

type httpListProvider struct{ err error }

func (p *httpListProvider) ListClients(context.Context, domainclients.ClientFilter) ([]domainclients.GlobalClient, error) {
	return nil, p.err
}
func TestListHandlerCommonFailuresAndWriterCause(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{derrors.ErrUnavailable, http.StatusServiceUnavailable, "UNAVAILABLE"},
		{errors.New("persistent failure"), http.StatusInternalServerError, "INTERNAL_ERROR"},
	} {
		handler := httpclients.NewListHandler(&httpListProvider{err: tc.err})
		req := httptest.NewRequest(http.MethodGet, "/api/v1/clients", nil)
		req.Body = &panicBody{}
		recorder := httptest.NewRecorder()
		if err := handler.HandleListClients(recorder, req); !errors.Is(err, tc.err) {
			t.Fatalf("cause lost: %v", err)
		}
		assertErrorEnvelope(t, recorder, tc.status, tc.code)
		err := handler.HandleListClients(&brokenResponseWriter{}, req)
		if !errors.Is(err, tc.err) || !errors.Is(err, io.ErrClosedPipe) {
			t.Fatalf("joined causes lost: %v", err)
		}
	}
}
