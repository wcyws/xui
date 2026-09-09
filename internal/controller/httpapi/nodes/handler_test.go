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

func TestHandleUpdateNodeSuccessUsesExactPathContextPresencePatchAndNode(t *testing.T) {
	ctx := common.WithRequestID(context.WithValue(context.Background(), nodeContextKey{}, "caller"), "node-update-request")
	want := domainnodes.Node{
		ID:           "stored-node-id",
		Alias:        "stored-alias",
		Host:         "stored.example",
		SSHPort:      2222,
		CredentialID: "stored-credential-id",
		CreatedAt:    time.Date(2026, time.August, 13, 1, 2, 3, 4, time.UTC),
		UpdatedAt:    time.Date(2026, time.August, 13, 1, 3, 3, 4, time.UTC),
	}
	updater := &recordingNodeUpdater{updated: want}
	h := httpnodes.NewUpdateHandler(updater)
	req := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/nodes/path-id?alias=query-alias&host=query.example&ssh_port=1&credential_id=query-credential",
		strings.NewReader(`{"alias":"body-alias","host":"body.example","ssh_port":2222,"credential_id":"body-credential"}`),
	).WithContext(ctx)
	req.SetPathValue("id", " exact-node-id ")
	rec := httptest.NewRecorder()

	if err := h.HandleUpdateNode(rec, req); err != nil {
		t.Fatalf("HandleUpdateNode() error = %v", err)
	}
	if updater.calls != 1 {
		t.Fatalf("service calls = %d, want 1", updater.calls)
	}
	if updater.ctx != ctx {
		t.Fatalf("service context = %p, want exact context %p", updater.ctx, ctx)
	}
	if updater.nodeID != " exact-node-id " {
		t.Fatalf("service node ID = %q, want exact path value", updater.nodeID)
	}
	alias := "body-alias"
	host := "body.example"
	sshPort := 2222
	credentialID := "body-credential"
	wantPatch := domainnodes.UpdateNodePatch{
		Alias:        &alias,
		Host:         &host,
		SSHPort:      &sshPort,
		CredentialID: &credentialID,
	}
	if !reflect.DeepEqual(updater.patch, wantPatch) {
		t.Fatalf("service patch = %#v, want %#v", updater.patch, wantPatch)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if got := rec.Header().Get(common.RequestIDHeader); got != "node-update-request" {
		t.Fatalf("request ID header = %q, want node-update-request", got)
	}
	var envelope struct {
		OK        bool             `json:"ok"`
		RequestID string           `json:"request_id"`
		Data      domainnodes.Node `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode success envelope: %v; body=%s", err, rec.Body.String())
	}
	if !envelope.OK || envelope.RequestID != "node-update-request" || !reflect.DeepEqual(envelope.Data, want) {
		t.Fatalf("success envelope = %#v, want exact returned Node %#v", envelope, want)
	}
}

func TestHandleUpdateNodePreservesMissingFieldPresence(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want domainnodes.UpdateNodePatch
	}{
		{name: "alias", body: `{"alias":"alias-only"}`, want: domainnodes.UpdateNodePatch{Alias: stringPointer("alias-only")}},
		{name: "host", body: `{"host":"host-only.example"}`, want: domainnodes.UpdateNodePatch{Host: stringPointer("host-only.example")}},
		{name: "ssh_port", body: `{"ssh_port":2222}`, want: domainnodes.UpdateNodePatch{SSHPort: intPointer(2222)}},
		{name: "credential_id", body: `{"credential_id":"credential-only"}`, want: domainnodes.UpdateNodePatch{CredentialID: stringPointer("credential-only")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			updater := &recordingNodeUpdater{updated: domainnodes.Node{ID: "updated-node"}}
			h := httpnodes.NewUpdateHandler(updater)
			req := httptest.NewRequest(http.MethodPatch, "/api/v1/nodes/node-id", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()

			if err := h.HandleUpdateNode(rec, req); err != nil {
				t.Fatalf("HandleUpdateNode() error = %v", err)
			}
			if !reflect.DeepEqual(updater.patch, tc.want) {
				t.Fatalf("service patch = %#v, want %#v", updater.patch, tc.want)
			}
		})
	}
}

func TestHandleUpdateNodeRejectsExplicitNullForEveryField(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
	}{
		{name: "alias", body: `{"alias":null}`},
		{name: "host", body: `{"host":null}`},
		{name: "ssh_port", body: `{"ssh_port":null}`},
		{name: "credential_id", body: `{"credential_id":null}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			updater := &recordingNodeUpdater{}
			h := httpnodes.NewUpdateHandler(updater)
			req := httptest.NewRequest(http.MethodPatch, "/api/v1/nodes/node-id", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()

			if err := h.HandleUpdateNode(rec, req); err == nil {
				t.Fatal("HandleUpdateNode() error = nil, want explicit null decode error")
			}
			if updater.calls != 0 {
				t.Fatalf("service calls = %d, want 0 after explicit null", updater.calls)
			}
			assertNodeErrorEnvelope(t, rec, http.StatusBadRequest, "API_BAD_JSON")
		})
	}
}

func TestHandleUpdateNodeRejectsEmptyAndUnknownOnlyPatches(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
	}{
		{name: "empty object", body: `{}`},
		{name: "unknown aliases only", body: `{"name":"alias","address":"host","server_port":22,"apiToken":"credential"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.WithValue(context.Background(), nodeContextKey{}, tc.name)
			c03Error := derrors.Invalid("node update patch is empty", "nodes.NodeUpdater.UpdateNode")
			updater := &recordingNodeUpdater{err: c03Error}
			h := httpnodes.NewUpdateHandler(updater)
			req := httptest.NewRequest(http.MethodPatch, "/api/v1/nodes/node-id", strings.NewReader(tc.body)).WithContext(ctx)
			req.SetPathValue("id", " exact-empty-node-id ")
			rec := httptest.NewRecorder()

			if err := h.HandleUpdateNode(rec, req); err != c03Error {
				t.Fatalf("HandleUpdateNode() error = %p/%v, want exact C03 error %p/%v", err, err, c03Error, c03Error)
			}
			if updater.calls != 1 {
				t.Fatalf("service calls = %d, want 1 for empty patch", updater.calls)
			}
			if updater.ctx != ctx {
				t.Fatalf("service context = %p, want exact context %p", updater.ctx, ctx)
			}
			if updater.nodeID != " exact-empty-node-id " {
				t.Fatalf("service node ID = %q, want exact path value", updater.nodeID)
			}
			if !reflect.DeepEqual(updater.patch, domainnodes.UpdateNodePatch{}) {
				t.Fatalf("service patch = %#v, want empty patch", updater.patch)
			}
			assertNodeErrorEnvelope(t, rec, http.StatusBadRequest, "INVALID_ARGUMENT")
		})
	}
}

func TestHandleUpdateNodeIgnoresUnknownFieldsWhenValidFieldIsPresent(t *testing.T) {
	updater := &recordingNodeUpdater{updated: domainnodes.Node{ID: "updated-node"}}
	h := httpnodes.NewUpdateHandler(updater)
	req := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/nodes/node-id",
		strings.NewReader(`{"name":"forbidden-alias","alias":"valid-alias","server_port":2222}`),
	)
	rec := httptest.NewRecorder()

	if err := h.HandleUpdateNode(rec, req); err != nil {
		t.Fatalf("HandleUpdateNode() error = %v", err)
	}
	if updater.calls != 1 {
		t.Fatalf("service calls = %d, want 1", updater.calls)
	}
	alias := "valid-alias"
	wantPatch := domainnodes.UpdateNodePatch{Alias: &alias}
	if !reflect.DeepEqual(updater.patch, wantPatch) {
		t.Fatalf("service patch = %#v, want %#v", updater.patch, wantPatch)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
}

func TestHandleUpdateNodeMapsMalformedAndTypedJSONErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
	}{
		{name: "malformed", body: `{"alias":`},
		{name: "alias type", body: `{"alias":123}`},
		{name: "host type", body: `{"host":123}`},
		{name: "ssh_port type", body: `{"ssh_port":"22"}`},
		{name: "credential_id type", body: `{"credential_id":123}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			updater := &recordingNodeUpdater{}
			h := httpnodes.NewUpdateHandler(updater)
			req := httptest.NewRequest(http.MethodPatch, "/api/v1/nodes/node-id", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()

			if err := h.HandleUpdateNode(rec, req); err == nil {
				t.Fatal("HandleUpdateNode() error = nil, want JSON decode error")
			}
			if updater.calls != 0 {
				t.Fatalf("service calls = %d, want 0 after JSON decode error", updater.calls)
			}
			assertNodeErrorEnvelope(t, rec, http.StatusBadRequest, "API_BAD_JSON")
		})
	}
}

func TestHandleUpdateNodeDelegatesTypedValueValidationToService(t *testing.T) {
	validationErr := derrors.Invalid("node value is invalid", "nodes.NodeUpdater.UpdateNode")
	for _, tc := range []struct {
		name string
		body string
		want domainnodes.UpdateNodePatch
	}{
		{name: "empty alias", body: `{"alias":""}`, want: domainnodes.UpdateNodePatch{Alias: stringPointer("")}},
		{name: "empty host", body: `{"host":""}`, want: domainnodes.UpdateNodePatch{Host: stringPointer("")}},
		{name: "zero SSH port", body: `{"ssh_port":0}`, want: domainnodes.UpdateNodePatch{SSHPort: intPointer(0)}},
		{name: "empty credential", body: `{"credential_id":""}`, want: domainnodes.UpdateNodePatch{CredentialID: stringPointer("")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			updater := &recordingNodeUpdater{err: validationErr}
			h := httpnodes.NewUpdateHandler(updater)
			req := httptest.NewRequest(http.MethodPatch, "/api/v1/nodes/node-id", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()

			if err := h.HandleUpdateNode(rec, req); err != validationErr {
				t.Fatalf("HandleUpdateNode() error = %p/%v, want exact service error %p/%v", err, err, validationErr, validationErr)
			}
			if updater.calls != 1 {
				t.Fatalf("service calls = %d, want 1", updater.calls)
			}
			if !reflect.DeepEqual(updater.patch, tc.want) {
				t.Fatalf("service patch = %#v, want %#v", updater.patch, tc.want)
			}
			assertNodeErrorEnvelope(t, rec, http.StatusBadRequest, "INVALID_ARGUMENT")
		})
	}
}

func TestHandleUpdateNodeMapsServiceErrorsAndCallsOnce(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{
			name:       "validation",
			err:        derrors.Invalid("node update is invalid", "nodes.NodeUpdater.UpdateNode"),
			wantStatus: http.StatusBadRequest,
			wantCode:   "INVALID_ARGUMENT",
		},
		{
			name:       "service dependency",
			err:        derrors.Unavailable("node updater is unavailable", "nodes.NodeUpdater.UpdateNode"),
			wantStatus: http.StatusServiceUnavailable,
			wantCode:   "UNAVAILABLE",
		},
		{
			name:       "plain service failure",
			err:        errors.New("node update service sentinel"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   "INTERNAL_ERROR",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			updater := &recordingNodeUpdater{err: tc.err}
			h := httpnodes.NewUpdateHandler(updater)
			req := httptest.NewRequest(http.MethodPatch, "/api/v1/nodes/node-id", strings.NewReader(`{"alias":"alias"}`))
			rec := httptest.NewRecorder()

			if gotErr := h.HandleUpdateNode(rec, req); gotErr != tc.err {
				t.Fatalf("HandleUpdateNode() error = %p/%v, want exact service cause %p/%v", gotErr, gotErr, tc.err, tc.err)
			}
			if updater.calls != 1 {
				t.Fatalf("service calls = %d, want 1", updater.calls)
			}
			assertNodeErrorEnvelope(t, rec, tc.wantStatus, tc.wantCode)
		})
	}
}

func TestHandleUpdateNodeDependencyFailureUsesAPINodeUpdateContext(t *testing.T) {
	var typedNil *recordingNodeUpdater
	for _, tc := range []struct {
		name    string
		updater httpnodes.NodeUpdater
	}{
		{name: "nil dependency", updater: nil},
		{name: "typed nil dependency", updater: typedNil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := httpnodes.NewUpdateHandler(tc.updater)
			req := httptest.NewRequest(http.MethodPatch, "/api/v1/nodes/node-id", strings.NewReader(`{"alias":"alias"}`))
			rec := httptest.NewRecorder()

			err := h.HandleUpdateNode(rec, req)
			var domainErr *derrors.DomainError
			if !errors.As(err, &domainErr) {
				t.Fatalf("error = %v, want *DomainError", err)
			}
			if domainErr.Code != derrors.CodeUnavailable || domainErr.Op != "httpapi.nodes.HandleUpdateNode" {
				t.Fatalf("domain error = code %q/op %q, want unavailable/httpapi.nodes.HandleUpdateNode", domainErr.Code, domainErr.Op)
			}
			wantContext := []derrors.KeyValue{{Key: "event", Value: "API_NODE_UPDATE"}, {Key: "phase", Value: "dependencies"}}
			if !reflect.DeepEqual(domainErr.Context, wantContext) {
				t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
			}
			assertNodeErrorEnvelope(t, rec, http.StatusServiceUnavailable, "UNAVAILABLE")
		})
	}
}

func TestHandleUpdateNodePreservesServiceAndWriterCauses(t *testing.T) {
	serviceCause := errors.New("node update service sentinel")
	h := httpnodes.NewUpdateHandler(&recordingNodeUpdater{err: serviceCause})
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/nodes/node-id", strings.NewReader(`{"alias":"alias"}`))

	err := h.HandleUpdateNode(&brokenResponseWriter{}, req)
	if !errors.Is(err, serviceCause) {
		t.Fatalf("error = %v, want service cause %v", err, serviceCause)
	}
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("error = %v, want writer cause %v", err, io.ErrClosedPipe)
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

func TestHandleListNodesSuccessUsesExactContextEmptyFilterAndOrderedWire(t *testing.T) {
	ctx := common.WithRequestID(context.WithValue(context.Background(), nodeContextKey{}, "caller"), "node-list-request")
	wantSummaries := []domainnodes.NodeSummary{
		{
			ID:           "node-a",
			Alias:        "first",
			Host:         "first.example",
			SSHPort:      22,
			CredentialID: "credential-a",
			CreatedAt:    time.Date(2026, time.August, 13, 1, 2, 3, 4, time.UTC),
			UpdatedAt:    time.Date(2026, time.August, 13, 1, 3, 3, 4, time.UTC),
		},
		{
			ID:           "node-b",
			Alias:        "second",
			Host:         "second.example",
			SSHPort:      2222,
			CredentialID: "credential-b",
			CreatedAt:    time.Date(2026, time.August, 14, 2, 3, 4, 5, time.UTC),
			UpdatedAt:    time.Date(2026, time.August, 14, 2, 4, 4, 5, time.UTC),
		},
	}
	reader := &recordingNodeListReader{summaries: wantSummaries}
	h := httpnodes.NewListHandler(reader)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/nodes?alias=ignored", panicRequestBody{}).WithContext(ctx)
	rec := httptest.NewRecorder()

	if err := h.HandleListNodes(rec, req); err != nil {
		t.Fatalf("HandleListNodes() error = %v", err)
	}
	if reader.calls != 1 {
		t.Fatalf("reader calls = %d, want 1", reader.calls)
	}
	if reader.ctx != ctx {
		t.Fatalf("reader context = %p, want exact context %p", reader.ctx, ctx)
	}
	if !reflect.DeepEqual(reader.filter, domainnodes.NodeFilter{}) {
		t.Fatalf("reader filter = %#v, want empty NodeFilter", reader.filter)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if got := rec.Header().Get(common.RequestIDHeader); got != "node-list-request" {
		t.Fatalf("request ID header = %q, want node-list-request", got)
	}
	var envelope struct {
		OK        bool            `json:"ok"`
		RequestID string          `json:"request_id"`
		Data      json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode success envelope: %v; body=%s", err, rec.Body.String())
	}
	wantWire := make([]httpnodes.NodeSummaryResponse, len(wantSummaries))
	for index, summary := range wantSummaries {
		wantWire[index] = httpnodes.NodeSummaryResponse{
			ID:           summary.ID,
			Alias:        summary.Alias,
			Host:         summary.Host,
			SSHPort:      summary.SSHPort,
			CredentialID: summary.CredentialID,
			CreatedAt:    summary.CreatedAt,
			UpdatedAt:    summary.UpdatedAt,
		}
	}
	wantData, err := json.Marshal(wantWire)
	if err != nil {
		t.Fatalf("marshal expected wire data: %v", err)
	}
	if !envelope.OK || envelope.RequestID != "node-list-request" || string(envelope.Data) != string(wantData) {
		t.Fatalf("success envelope = %#v, want ordered seven-field data %s", envelope, wantData)
	}
}

func TestHandleListNodesSuccessEmitsNonNilEmptyData(t *testing.T) {
	reader := &recordingNodeListReader{}
	h := httpnodes.NewListHandler(reader)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/nodes", panicRequestBody{})
	rec := httptest.NewRecorder()

	if err := h.HandleListNodes(rec, req); err != nil {
		t.Fatalf("HandleListNodes() error = %v", err)
	}
	if reader.calls != 1 {
		t.Fatalf("reader calls = %d, want 1", reader.calls)
	}
	var envelope struct {
		OK   bool            `json:"ok"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode empty success envelope: %v; body=%s", err, rec.Body.String())
	}
	if !envelope.OK || string(envelope.Data) != "[]" {
		t.Fatalf("empty success envelope = %#v, want ok=true and non-nil [] data", envelope)
	}
}

func TestHandleListNodesDependencyFailureUsesAPINodeListContext(t *testing.T) {
	var typedNil *recordingNodeListReader
	for _, tc := range []struct {
		name   string
		reader httpnodes.NodeListReader
	}{
		{name: "nil dependency", reader: nil},
		{name: "typed nil dependency", reader: typedNil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := httpnodes.NewListHandler(tc.reader)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/nodes", panicRequestBody{})
			rec := httptest.NewRecorder()

			err := h.HandleListNodes(rec, req)
			var domainErr *derrors.DomainError
			if !errors.As(err, &domainErr) {
				t.Fatalf("error = %v, want *DomainError", err)
			}
			if domainErr.Code != derrors.CodeUnavailable || domainErr.Op != "httpapi.nodes.HandleListNodes" {
				t.Fatalf("domain error = code %q/op %q, want unavailable/httpapi.nodes.HandleListNodes", domainErr.Code, domainErr.Op)
			}
			wantContext := []derrors.KeyValue{{Key: "event", Value: "API_NODE_LIST"}, {Key: "phase", Value: "dependencies"}}
			if !reflect.DeepEqual(domainErr.Context, wantContext) {
				t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
			}
			assertNodeErrorEnvelope(t, rec, http.StatusServiceUnavailable, "UNAVAILABLE")
		})
	}
}

func TestHandleListNodesPreservesProviderErrorAndCancellation(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
	}{
		{name: "provider error", err: errors.New("node list provider sentinel")},
		{name: "cancellation", err: context.Canceled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reader := &recordingNodeListReader{err: tc.err}
			h := httpnodes.NewListHandler(reader)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/nodes", panicRequestBody{})
			rec := httptest.NewRecorder()

			gotErr := h.HandleListNodes(rec, req)
			if gotErr != tc.err {
				t.Fatalf("HandleListNodes() error = %p/%v, want exact provider cause %p/%v", gotErr, gotErr, tc.err, tc.err)
			}
			if reader.calls != 1 {
				t.Fatalf("reader calls = %d, want 1", reader.calls)
			}
			assertNodeErrorEnvelope(t, rec, http.StatusInternalServerError, "INTERNAL_ERROR")
		})
	}
}

func TestHandleListNodesPreservesProviderAndWriterCauses(t *testing.T) {
	providerCause := errors.New("node list provider sentinel")
	h := httpnodes.NewListHandler(&recordingNodeListReader{err: providerCause})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/nodes", panicRequestBody{})

	err := h.HandleListNodes(&brokenResponseWriter{}, req)
	if !errors.Is(err, providerCause) {
		t.Fatalf("error = %v, want provider cause %v", err, providerCause)
	}
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("error = %v, want writer cause %v", err, io.ErrClosedPipe)
	}
}

func TestHandleTestNodeSSHSuccessUsesExactPathContextAndStringOutputs(t *testing.T) {
	ctx := common.WithRequestID(context.WithValue(context.Background(), nodeContextKey{}, "caller"), "ssh-test-request")
	tester := &recordingNodeSSHTester{result: domainnodes.SSHTestResult{
		DNS:       true,
		Connect:   true,
		Auth:      true,
		Command:   true,
		Uname:     []byte("Linux xui-test\n"),
		OSRelease: []byte("ID=debian\nVERSION_ID=12\n"),
	}}
	h := httpnodes.NewTestSSHHandler(tester)
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/nodes/path-id/test-ssh?node_id=query-id",
		panicRequestBody{},
	).WithContext(ctx)
	req.SetPathValue("id", " exact-node-id ")
	rec := httptest.NewRecorder()

	if err := h.HandleTestNodeSSH(rec, req); err != nil {
		t.Fatalf("HandleTestNodeSSH() error = %v", err)
	}
	if tester.calls != 1 {
		t.Fatalf("tester calls = %d, want 1", tester.calls)
	}
	if tester.ctx != ctx {
		t.Fatalf("tester context = %p, want exact context %p", tester.ctx, ctx)
	}
	if tester.nodeID != " exact-node-id " {
		t.Fatalf("tester node ID = %q, want exact path value", tester.nodeID)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if got := rec.Header().Get(common.RequestIDHeader); got != "ssh-test-request" {
		t.Fatalf("request ID header = %q, want ssh-test-request", got)
	}
	var envelope struct {
		OK        bool                          `json:"ok"`
		RequestID string                        `json:"request_id"`
		Data      httpnodes.NodeSSHTestResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode success envelope: %v; body=%s", err, rec.Body.String())
	}
	want := httpnodes.NodeSSHTestResponse{
		DNS:       true,
		Connect:   true,
		Auth:      true,
		Command:   true,
		Uname:     "Linux xui-test\n",
		OSRelease: "ID=debian\nVERSION_ID=12\n",
	}
	if !envelope.OK || envelope.RequestID != "ssh-test-request" || !reflect.DeepEqual(envelope.Data, want) {
		t.Fatalf("success envelope = %#v, want ok/request ID/data %#v", envelope, want)
	}
	if strings.Contains(rec.Body.String(), "TGludXg") {
		t.Fatalf("success response encoded command output as base64: %s", rec.Body.String())
	}
}

func TestHandleTestNodeSSHMapsKnownStageErrorsToSafeWirePhase(t *testing.T) {
	for _, phase := range []string{"dns", "connect", "auth", "command"} {
		t.Run(phase, func(t *testing.T) {
			cause := errors.New("credential-secret command-secret stderr-secret")
			testerErr := derrors.New(domainnodes.CodeNodeSSHTestFailed, "provider secret detail").
				WithOp("nodes.NodeSSHTester.TestNodeSSH").
				WithContext(
					"event", domainnodes.EventNodeSSHTest,
					"phase", phase,
					"node_id", "safe-phase-node",
				).
				WithWrap(cause)
			h := httpnodes.NewTestSSHHandler(&recordingNodeSSHTester{err: testerErr})
			req := httptest.NewRequest(http.MethodPost, "/api/v1/nodes/safe-phase-node/test-ssh", nil)
			rec := httptest.NewRecorder()

			gotErr := h.HandleTestNodeSSH(rec, req)
			if gotErr != testerErr {
				t.Fatalf("HandleTestNodeSSH() error = %p/%v, want original tester error %p/%v", gotErr, gotErr, testerErr, testerErr)
			}
			if !errors.Is(gotErr, cause) {
				t.Fatalf("error = %v, want preserved cause %v", gotErr, cause)
			}
			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusServiceUnavailable, rec.Body.String())
			}
			var envelope struct {
				OK    bool `json:"ok"`
				Error struct {
					Code    string `json:"code"`
					Message string `json:"message"`
				} `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
				t.Fatalf("decode error envelope: %v", err)
			}
			if envelope.OK || envelope.Error.Code != "UNAVAILABLE" || envelope.Error.Message != "node SSH test failed at "+phase {
				t.Fatalf("error envelope = %#v, want safe %s phase", envelope, phase)
			}
			if strings.Contains(rec.Body.String(), "secret") {
				t.Fatalf("error response leaked provider material: %s", rec.Body.String())
			}
		})
	}
}

func TestHandleTestNodeSSHPreservesCancellationAndWriterFailure(t *testing.T) {
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	tester := &recordingNodeSSHTester{err: context.Canceled}
	h := httpnodes.NewTestSSHHandler(tester)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nodes/canceled/test-ssh", nil).WithContext(canceled)
	rec := httptest.NewRecorder()

	err := h.HandleTestNodeSSH(rec, req)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if tester.ctx != canceled {
		t.Fatalf("tester context = %p, want exact canceled context %p", tester.ctx, canceled)
	}
	assertNodeErrorEnvelope(t, rec, http.StatusInternalServerError, "INTERNAL_ERROR")

	serviceCause := errors.New("SSH tester sentinel")
	broken := httpnodes.NewTestSSHHandler(&recordingNodeSSHTester{err: serviceCause})
	err = broken.HandleTestNodeSSH(&brokenResponseWriter{}, httptest.NewRequest(http.MethodPost, "/api/v1/nodes/broken/test-ssh", nil))
	if !errors.Is(err, serviceCause) || !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("error = %v, want tester and writer causes", err)
	}
}

func validNodeBody() string {
	return `{"alias":"alias","host":"host.example","port":22,"credential":"credential"}`
}

func stringPointer(value string) *string { return &value }

func intPointer(value int) *int { return &value }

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

type recordingNodeListReader struct {
	summaries []domainnodes.NodeSummary
	err       error
	calls     int
	ctx       context.Context
	filter    domainnodes.NodeFilter
}

type recordingNodeUpdater struct {
	updated domainnodes.Node
	err     error
	calls   int
	ctx     context.Context
	nodeID  string
	patch   domainnodes.UpdateNodePatch
}

type recordingNodeSSHTester struct {
	result domainnodes.SSHTestResult
	err    error
	calls  int
	ctx    context.Context
	nodeID string
}

func (t *recordingNodeSSHTester) TestNodeSSH(ctx context.Context, nodeID string) (domainnodes.SSHTestResult, error) {
	t.calls++
	t.ctx = ctx
	t.nodeID = nodeID
	if t.err != nil {
		return domainnodes.SSHTestResult{}, t.err
	}
	return t.result, nil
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

func (r *recordingNodeListReader) ListNodes(ctx context.Context, filter domainnodes.NodeFilter) ([]domainnodes.NodeSummary, error) {
	r.calls++
	r.ctx = ctx
	r.filter = filter
	if r.err != nil {
		return nil, r.err
	}
	return r.summaries, nil
}

func (u *recordingNodeUpdater) UpdateNode(ctx context.Context, nodeID string, patch domainnodes.UpdateNodePatch) (domainnodes.Node, error) {
	u.calls++
	u.ctx = ctx
	u.nodeID = nodeID
	u.patch = patch
	if u.err != nil {
		return domainnodes.Node{}, u.err
	}
	return u.updated, nil
}

type brokenResponseWriter struct{}

func (*brokenResponseWriter) Header() http.Header { return make(http.Header) }
func (*brokenResponseWriter) WriteHeader(int)     {}
func (*brokenResponseWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

type nodeContextKey struct{}

type panicRequestBody struct{}

func (panicRequestBody) Read([]byte) (int, error) {
	panic("bodyless Node SSH test handler read the request body")
}
