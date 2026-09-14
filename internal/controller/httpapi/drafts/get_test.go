package drafts_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	httpdrafts "github.com/wcyws/xui/internal/controller/httpapi/drafts"
)

func TestHandleGetDraftReturnsProviderView(t *testing.T) {
	ctx := common.WithRequestID(context.Background(), "draft-get-request")
	want := controllerdrafts.DraftView{
		Draft: controllerdrafts.Draft{
			NodeID:   "persisted-node",
			Version:  7,
			Document: controllerdrafts.EmptyDocument(),
		},
		NodeClients: []controllerclients.NodeClientView{{
			ClientID: "client-1",
			Binding: controllerclients.NodeClientBinding{
				NodeID:     "persisted-node",
				ClientID:   "client-1",
				InboundIDs: []string{"inbound-1"},
				Enabled:    true,
			},
			XrayUserStatIdentity: "client-1-stat",
		}},
	}
	reader := &recordingDraftReader{view: want}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/nodes/path-node/draft", nil).WithContext(ctx)
	request.SetPathValue("id", "path-node")
	recorder := httptest.NewRecorder()

	if err := httpdrafts.NewGetHandler(reader).HandleGetDraft(recorder, request); err != nil {
		t.Fatalf("HandleGetDraft() error = %v", err)
	}
	if reader.calls != 1 || reader.ctx != ctx || reader.nodeID != "path-node" {
		t.Fatalf("GetOrCreateDraft call = %d/%p/%q, want one exact context and path ID", reader.calls, reader.ctx, reader.nodeID)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}

	var envelope struct {
		OK        bool             `json:"ok"`
		RequestID string           `json:"request_id"`
		Data      json.RawMessage  `json:"data"`
		Error     *common.APIError `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response envelope: %v; body=%s", err, recorder.Body.String())
	}
	if !envelope.OK || envelope.RequestID != "draft-get-request" || envelope.Error != nil {
		t.Fatalf("response envelope = %#v, want successful draft response", envelope)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(envelope.Data, &fields); err != nil {
		t.Fatalf("decode response data object: %v", err)
	}
	if len(fields) != 2 || fields["draft"] == nil || fields["node_clients"] == nil {
		t.Fatalf("response data fields = %#v, want exactly draft and node_clients", fields)
	}

	var got controllerdrafts.DraftView
	if err := json.Unmarshal(envelope.Data, &got); err != nil {
		t.Fatalf("decode DraftView: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("response DraftView = %#v, want %#v", got, want)
	}
}

func TestGetHandlerServesGETRouteThroughGetService(t *testing.T) {
	nodeID := "route-node"
	draftGetter := &recordingF01DraftGetter{draft: controllerdrafts.Draft{
		NodeID:   nodeID,
		Document: controllerdrafts.EmptyDocument(),
	}}
	clientLister := &recordingF01NodeClientLister{views: []controllerclients.NodeClientView{}}
	mux := http.NewServeMux()
	mux.Handle(
		"GET /api/v1/nodes/{id}/draft",
		httpdrafts.NewGetHandler(controllerdrafts.NewGetService(draftGetter, clientLister)),
	)
	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/nodes/"+nodeID+"/draft", nil))

	if draftGetter.calls != 1 || draftGetter.nodeID != nodeID || clientLister.calls != 1 || clientLister.nodeID != nodeID {
		t.Fatalf(
			"GetService calls = draft:%d/%q clients:%d/%q, want one route path ID each",
			draftGetter.calls,
			draftGetter.nodeID,
			clientLister.calls,
			clientLister.nodeID,
		)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
}

func TestHandleGetDraftMapsProviderError(t *testing.T) {
	cause := errors.New("draft reader cause")
	providerErr := derrors.NotFound("draft is unavailable", "drafts.GetOrCreateDraft").WithWrap(cause)
	reader := &recordingDraftReader{err: providerErr}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/nodes/missing/draft", nil)
	request.SetPathValue("id", "missing")

	err := httpdrafts.NewGetHandler(reader).HandleGetDraft(recorder, request)
	if !errors.Is(err, providerErr) || !errors.Is(err, cause) {
		t.Fatalf("error = %v, want preserved provider and cause", err)
	}
	if reader.calls != 1 || reader.nodeID != "missing" {
		t.Fatalf("GetOrCreateDraft call = %d/%q, want one missing-node call", reader.calls, reader.nodeID)
	}
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusNotFound, recorder.Body.String())
	}

	var envelope struct {
		OK    bool             `json:"ok"`
		Error *common.APIError `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode error envelope: %v", err)
	}
	if envelope.OK || envelope.Error == nil || envelope.Error.Code != common.APINotFound {
		t.Fatalf("error envelope = %#v, want NOT_FOUND", envelope)
	}
}

func TestHandleGetDraftPreservesProviderAndWriterCauses(t *testing.T) {
	providerCause := errors.New("draft reader sentinel")
	reader := &recordingDraftReader{err: providerCause}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/nodes/node-id/draft", nil)
	request.SetPathValue("id", "node-id")

	err := httpdrafts.NewGetHandler(reader).HandleGetDraft(brokenGetResponseWriter{}, request)
	if !errors.Is(err, providerCause) {
		t.Fatalf("error = %v, want provider cause %v", err, providerCause)
	}
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("error = %v, want writer cause %v", err, io.ErrClosedPipe)
	}
}

type recordingDraftReader struct {
	view   controllerdrafts.DraftView
	err    error
	ctx    context.Context
	nodeID string
	calls  int
}

func (r *recordingDraftReader) GetOrCreateDraft(ctx context.Context, nodeID string) (controllerdrafts.DraftView, error) {
	r.calls++
	r.ctx = ctx
	r.nodeID = nodeID
	return r.view, r.err
}

type recordingF01DraftGetter struct {
	draft  controllerdrafts.Draft
	err    error
	nodeID string
	calls  int
}

func (g *recordingF01DraftGetter) GetOrCreate(ctx context.Context, nodeID string) (controllerdrafts.Draft, error) {
	g.calls++
	g.nodeID = nodeID
	return g.draft, g.err
}

type recordingF01NodeClientLister struct {
	views  []controllerclients.NodeClientView
	err    error
	nodeID string
	calls  int
}

func (l *recordingF01NodeClientLister) ListNodeClients(ctx context.Context, nodeID string) ([]controllerclients.NodeClientView, error) {
	l.calls++
	l.nodeID = nodeID
	return l.views, l.err
}

type brokenGetResponseWriter struct{}

func (brokenGetResponseWriter) Header() http.Header { return make(http.Header) }

func (brokenGetResponseWriter) WriteHeader(int) {}

func (brokenGetResponseWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
