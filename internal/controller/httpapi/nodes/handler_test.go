package nodes_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	httpnodes "github.com/wcyws/xui/internal/controller/httpapi/nodes"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
)

func TestHandleCreateNodeSuccessTranslatesRequestAndReturnsExactNode(t *testing.T) {
	ctx := common.WithRequestID(context.WithValue(context.Background(), nodeContextKey{}, "caller"), "node-request")
	want := domainnodes.Node{
		ID:           "stored-node-id",
		Alias:        "stored-alias",
		Host:         "stored.example",
		SSHPort:      2222,
		CredentialID: "stored-credential-id",
		CreatedAt:    time.Date(2026, time.August, 13, 1, 2, 3, 4, time.UTC),
		UpdatedAt:    time.Date(2026, time.August, 13, 1, 3, 3, 4, time.UTC),
	}
	creator := &recordingNodeCreator{created: want}
	h := httpnodes.NewCreateHandler(creator)
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/nodes/path-id?alias=query-alias&host=query.example&port=1&credential=query-credential",
		strings.NewReader(`{"alias":"body-alias","host":"body.example","port":2222,"credential":"body-credential"}`),
	).WithContext(ctx)
	rec := httptest.NewRecorder()

	if err := h.HandleCreateNode(rec, req); err != nil {
		t.Fatalf("HandleCreateNode() error = %v", err)
	}
	if creator.calls != 1 {
		t.Fatalf("service calls = %d, want 1", creator.calls)
	}
	if creator.ctx != ctx {
		t.Fatalf("service context = %p, want exact context %p", creator.ctx, ctx)
	}
	wantInput := domainnodes.CreateNodeInput{
		Alias: "body-alias", Host: "body.example", Port: 2222, Credential: "body-credential",
	}
	if !reflect.DeepEqual(creator.input, wantInput) {
		t.Fatalf("service input = %#v, want %#v", creator.input, wantInput)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if got := rec.Header().Get(common.RequestIDHeader); got != "node-request" {
		t.Fatalf("request ID header = %q, want %q", got, "node-request")
	}
	var envelope struct {
		OK        bool             `json:"ok"`
		RequestID string           `json:"request_id"`
		Data      domainnodes.Node `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode success envelope: %v; body=%s", err, rec.Body.String())
	}
	if !envelope.OK || envelope.RequestID != "node-request" {
		t.Fatalf("success envelope = %#v, want ok and exact request ID", envelope)
	}
	if !reflect.DeepEqual(envelope.Data, want) {
		t.Fatalf("response Node = %#v, want exact returned Node %#v", envelope.Data, want)
	}
}

func TestHandleCreateNodeBadJSONDoesNotCallService(t *testing.T) {
	creator := &recordingNodeCreator{}
	h := httpnodes.NewCreateHandler(creator)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nodes", strings.NewReader(`{"alias":`))
	rec := httptest.NewRecorder()

	err := h.HandleCreateNode(rec, req)
	if err == nil {
		t.Fatal("HandleCreateNode() error = nil, want bad JSON error")
	}
	if creator.calls != 0 {
		t.Fatalf("service calls = %d, want 0 after decode failure", creator.calls)
	}
	assertNodeErrorEnvelope(t, rec, http.StatusBadRequest, "API_BAD_JSON")
}

func TestHandleCreateNodeMapsServiceErrorsAndCallsOnce(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{
			name:       "validation",
			err:        derrors.Invalid("node input is invalid", "nodes.NodeCreator.CreateNode"),
			wantStatus: http.StatusBadRequest,
			wantCode:   "INVALID_ARGUMENT",
		},
		{
			name:       "service dependency",
			err:        derrors.Unavailable("node creator is unavailable", "nodes.NodeCreator.CreateNode"),
			wantStatus: http.StatusServiceUnavailable,
			wantCode:   "UNAVAILABLE",
		},
		{
			name:       "plain service failure",
			err:        errors.New("node create service sentinel"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   "INTERNAL_ERROR",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			creator := &recordingNodeCreator{err: tc.err}
			h := httpnodes.NewCreateHandler(creator)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/nodes", strings.NewReader(validNodeBody()))
			rec := httptest.NewRecorder()

			gotErr := h.HandleCreateNode(rec, req)
			if gotErr != tc.err {
				t.Fatalf("HandleCreateNode() error = %p/%v, want exact service cause %p/%v", gotErr, gotErr, tc.err, tc.err)
			}
			if creator.calls != 1 {
				t.Fatalf("service calls = %d, want 1", creator.calls)
			}
			assertNodeErrorEnvelope(t, rec, tc.wantStatus, tc.wantCode)
		})
	}
}

func TestHandleCreateNodeDependencyFailureUsesAPINodeCreateContext(t *testing.T) {
	var typedNil *recordingNodeCreator
	tests := []struct {
		name    string
		creator httpnodes.NodeCreator
	}{
		{name: "nil dependency", creator: nil},
		{name: "typed nil dependency", creator: typedNil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := httpnodes.NewCreateHandler(tc.creator)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/nodes", strings.NewReader(validNodeBody()))
			rec := httptest.NewRecorder()

			err := h.HandleCreateNode(rec, req)
			var domainErr *derrors.DomainError
			if !errors.As(err, &domainErr) {
				t.Fatalf("error = %v, want *DomainError", err)
			}
			if domainErr.Code != derrors.CodeUnavailable || domainErr.Op != "httpapi.nodes.HandleCreateNode" {
				t.Fatalf("domain error = code %q/op %q, want unavailable/httpapi.nodes.HandleCreateNode", domainErr.Code, domainErr.Op)
			}
			wantContext := []derrors.KeyValue{{Key: "event", Value: "API_NODE_CREATE"}, {Key: "phase", Value: "dependencies"}}
			if !reflect.DeepEqual(domainErr.Context, wantContext) {
				t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
			}
			assertNodeErrorEnvelope(t, rec, http.StatusServiceUnavailable, "UNAVAILABLE")
		})
	}
}

func TestHandleCreateNodePreservesServiceAndWriterCauses(t *testing.T) {
	serviceCause := errors.New("node create service sentinel")
	h := httpnodes.NewCreateHandler(&recordingNodeCreator{err: serviceCause})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nodes", strings.NewReader(validNodeBody()))

	err := h.HandleCreateNode(&brokenResponseWriter{}, req)
	if !errors.Is(err, serviceCause) {
		t.Fatalf("error = %v, want service cause %v", err, serviceCause)
	}
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("error = %v, want writer cause %v", err, io.ErrClosedPipe)
	}
}

func validNodeBody() string {
	return `{"alias":"alias","host":"host.example","port":22,"credential":"credential"}`
}

func assertNodeErrorEnvelope(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, wantStatus, rec.Body.String())
	}
	var envelope struct {
		OK        bool   `json:"ok"`
		RequestID string `json:"request_id"`
		Error     *struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode error envelope: %v; body=%s", err, rec.Body.String())
	}
	if envelope.OK || envelope.RequestID == "" || envelope.Error == nil {
		t.Fatalf("error envelope = %#v, want failure with request ID", envelope)
	}
	if envelope.Error.Code != wantCode {
		t.Fatalf("error code = %q, want %q", envelope.Error.Code, wantCode)
	}
}

type recordingNodeCreator struct {
	created domainnodes.Node
	err     error
	calls   int
	ctx     context.Context
	input   domainnodes.CreateNodeInput
}

func (c *recordingNodeCreator) CreateNode(ctx context.Context, input domainnodes.CreateNodeInput) (domainnodes.Node, error) {
	c.calls++
	c.ctx = ctx
	c.input = input
	if c.err != nil {
		return domainnodes.Node{}, c.err
	}
	return c.created, nil
}

type brokenResponseWriter struct{}

func (*brokenResponseWriter) Header() http.Header { return make(http.Header) }
func (*brokenResponseWriter) WriteHeader(int)     {}
func (*brokenResponseWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

type nodeContextKey struct{}
