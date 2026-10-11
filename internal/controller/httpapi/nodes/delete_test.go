package nodes_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	httpnodes "github.com/wcyws/xui/internal/controller/httpapi/nodes"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
)

type recordingNodeDeleter struct {
	calls int
	ctx   context.Context
	id    string
	err   error
}

func (d *recordingNodeDeleter) DeleteNode(ctx context.Context, id string) (domainnodes.DeleteReport, error) {
	d.calls++
	d.ctx = ctx
	d.id = id
	if d.err != nil {
		return domainnodes.DeleteReport{}, d.err
	}
	return domainnodes.DeleteReport{ID: id}, nil
}

func TestHandleDeleteNodeNativeIDNoBodyQueryAndCommonErrors(t *testing.T) {
	ctx := common.WithRequestID(context.Background(), "original-request")
	request := httptest.NewRequest("DELETE", "/api/v1/nodes/ignored?id=other", &panicRequestBody{}).WithContext(ctx)
	request.SetPathValue("id", "exact/Node %2F")
	d := &recordingNodeDeleter{}
	h := httpnodes.NewDeleteHandler(d)
	r := httptest.NewRecorder()
	if err := h.HandleDeleteNode(r, request); err != nil {
		t.Fatal(err)
	}
	var envelope struct {
		OK   bool              `json:"ok"`
		Data map[string]string `json:"data"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if r.Code != 200 || !envelope.OK || len(envelope.Data) != 1 || envelope.Data["id"] != "exact/Node %2F" || d.calls != 1 || d.ctx != ctx || d.id != "exact/Node %2F" {
		t.Fatal(r.Body.String())
	}
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{derrors.Conflict("node is in use", "guard"), 409, "CONFLICT"},
		{derrors.NotFound("node was not found", "exists"), 404, "NOT_FOUND"},
		{derrors.New("nodes.repo_delete_failed", "sensitive SQL").WithWrap(errors.New("real cause")), 500, "INTERNAL_ERROR"},
	} {
		d.err = tc.err
		r = httptest.NewRecorder()
		if err := h.HandleDeleteNode(r, request); !errors.Is(err, tc.err) {
			t.Fatalf("lost service cause %v", err)
		}
		if r.Code != tc.status || !strings.Contains(r.Body.String(), tc.code) || !strings.Contains(r.Body.String(), "original-request") || strings.Contains(r.Body.String(), "\"data\"") || strings.Contains(r.Body.String(), "sensitive") {
			t.Fatal(r.Code, r.Body.String())
		}
	}
	if err := h.HandleDeleteNode(&brokenResponseWriter{}, request); !errors.Is(err, d.err) || !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("lost writer/service cause", err)
	}
	var nilDeleter *recordingNodeDeleter
	r = httptest.NewRecorder()
	if err := httpnodes.NewDeleteHandler(nilDeleter).HandleDeleteNode(r, request); !errors.Is(err, derrors.ErrUnavailable) || r.Code != 503 {
		t.Fatal(err)
	}
}
