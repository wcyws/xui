package clients_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	httpclients "github.com/wcyws/xui/internal/controller/httpapi/clients"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type unassignService struct {
	err              error
	calls            int
	ctx              context.Context
	nodeID, clientID string
}

func (s *unassignService) UnassignClientFromNode(ctx context.Context, nodeID, clientID string) (domainclients.DeleteReport, error) {
	s.calls++
	s.ctx, s.nodeID, s.clientID = ctx, nodeID, clientID
	if s.err != nil {
		return domainclients.DeleteReport{}, s.err
	}
	return domainclients.DeleteReport{ClientID: clientID, AffectedNodeIDs: []string{nodeID}}, nil
}

type unreadUnassignBody struct{}

func (unreadUnassignBody) Read([]byte) (int, error) { panic("unassign must not read a body") }
func (unreadUnassignBody) Close() error             { return nil }

var _ io.ReadCloser = unreadUnassignBody{}

func TestUnassignHTTPExactReportErrorsAndWriter(t *testing.T) {
	ctx := common.WithRequestID(context.Background(), "unassign-request")
	req := httptest.NewRequest(http.MethodDelete, "/ignored?node_id=wrong&client_id=wrong", nil).WithContext(ctx)
	req.Body = unreadUnassignBody{}
	req.SetPathValue("id", "client /?")
	req.SetPathValue("node_id", "node /?")
	s := &unassignService{}
	h := httpclients.NewUnassignHandler(s)
	w := httptest.NewRecorder()
	if err := h.HandleUnassignClient(w, req); err != nil {
		t.Fatal(err)
	}
	var body struct {
		OK        bool                       `json:"ok"`
		RequestID string                     `json:"request_id"`
		Data      map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if w.Code != 200 || !body.OK || body.RequestID != "unassign-request" || len(body.Data) != 2 || string(body.Data["client_id"]) != `"client /?"` || string(body.Data["affected_node_ids"]) != `["node /?"]` || s.calls != 1 || s.ctx != ctx || s.nodeID != "node /?" || s.clientID != "client /?" {
		t.Fatal("exact path/context/report changed")
	}
	for _, c := range []struct {
		err    error
		status int
	}{
		{derrors.Wrap(sql.ErrNoRows, derrors.CodeNotFound, "missing"), 404},
		{derrors.New(derrors.CodeInvalid, "invalid"), 400},
		{derrors.New(derrors.CodeUnavailable, "unavailable"), 503},
		{derrors.Wrap(errors.New("SQL cause"), derrors.CodeInternal, "failure"), 500},
	} {
		s.err = c.err
		w = httptest.NewRecorder()
		err := h.HandleUnassignClient(w, req)
		if w.Code != c.status || !errors.Is(err, c.err) {
			t.Fatal("HTTP mapping/cause lost")
		}
	}
	s.err = nil
	writerCause := errors.New("write failed")
	if err := h.HandleUnassignClient(updateFailWriter{writerCause}, req); !errors.Is(err, writerCause) {
		t.Fatal("writer cause lost")
	}
	w = httptest.NewRecorder()
	if err := httpclients.NewUnassignHandler(nil).HandleUnassignClient(w, req); w.Code != 503 || !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatal("missing provider not unavailable")
	}
}
