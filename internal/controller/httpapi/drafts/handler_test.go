package drafts_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	domaindrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	httpdrafts "github.com/wcyws/xui/internal/controller/httpapi/drafts"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
)

func TestHandlePatchDraftTranslatesPresenceAwareRequestAndReturnsDraft(t *testing.T) {
	ctx := common.WithRequestID(context.Background(), "draft-patch-request")
	want := domaindrafts.Draft{
		NodeID:  "stored-node",
		Version: 7,
		Document: domaindrafts.Document{
			SchemaVersion: domaindrafts.DocumentSchemaVersion,
			RawPatch:      domaindrafts.RawPatch{Value: json.RawMessage("null")},
		},
		CreatedAt: time.Date(2026, time.September, 14, 1, 2, 3, 4, time.UTC),
		UpdatedAt: time.Date(2026, time.September, 14, 1, 3, 3, 4, time.UTC),
	}
	patcher := &recordingPatcher{result: want}
	handler := httpdrafts.NewPatchHandler(patcher)
	request := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/nodes/path-id/draft",
		strings.NewReader(`{"inbounds":[{"id":"in-1","tag":"in-tag","protocol":"vless","port":443}],"outbounds":[],"core":{},"raw_patch":{"present":true,"value":{"large":90071992547409931234567890}},"version":99,"schema_version":"ignored","traffic_policy":{"quota":1},"identity":{"uuid":"ignored"}}`),
	).WithContext(ctx)
	request.SetPathValue("id", " exact-node-id ")
	recorder := httptest.NewRecorder()

	if err := handler.HandlePatchDraft(recorder, request); err != nil {
		t.Fatalf("HandlePatchDraft() error = %v", err)
	}
	if patcher.calls != 1 {
		t.Fatalf("PatchDraft calls = %d, want 1", patcher.calls)
	}
	if patcher.ctx != ctx {
		t.Fatalf("PatchDraft context = %p, want exact context %p", patcher.ctx, ctx)
	}
	if patcher.nodeID != " exact-node-id " {
		t.Fatalf("PatchDraft node ID = %q, want exact path value", patcher.nodeID)
	}
	if patcher.patch.Inbounds == nil || len(*patcher.patch.Inbounds) != 1 || (*patcher.patch.Inbounds)[0].ID != "in-1" {
		t.Fatalf("PatchDraft inbounds = %#v, want one decoded inbound", patcher.patch.Inbounds)
	}
	if patcher.patch.Outbounds == nil || len(*patcher.patch.Outbounds) != 0 {
		t.Fatalf("PatchDraft outbounds = %#v, want explicit empty list", patcher.patch.Outbounds)
	}
	if patcher.patch.Core == nil || *patcher.patch.Core != (domaindrafts.CoreMetadata{}) {
		t.Fatalf("PatchDraft core = %#v, want explicit zero Core", patcher.patch.Core)
	}
	if patcher.patch.RawPatch == nil || !patcher.patch.RawPatch.Present || string(patcher.patch.RawPatch.Value) != `{"large":90071992547409931234567890}` {
		t.Fatalf("PatchDraft raw patch = %#v, want present large-number value", patcher.patch.RawPatch)
	}

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var envelope struct {
		OK        bool               `json:"ok"`
		RequestID string             `json:"request_id"`
		Data      domaindrafts.Draft `json:"data"`
		Error     *common.APIError   `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response: %v; body=%s", err, recorder.Body.String())
	}
	if !envelope.OK || envelope.RequestID != "draft-patch-request" || envelope.Error != nil {
		t.Fatalf("response envelope = %#v, want successful request", envelope)
	}
	if !reflect.DeepEqual(envelope.Data, want) {
		t.Fatalf("response Draft = %#v, want %#v", envelope.Data, want)
	}
}

func TestHandlePatchDraftRejectsNullGroupsAndTopLevelNull(t *testing.T) {
	for _, body := range []string{
		"null",
		`{"inbounds":null}`,
		`{"outbounds":null}`,
		`{"core":null}`,
		`{"raw_patch":null}`,
		`{"core":`,
	} {
		t.Run(body, func(t *testing.T) {
			patcher := &recordingPatcher{}
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPatch, "/api/v1/nodes/node-id/draft", strings.NewReader(body))

			if err := httpdrafts.NewPatchHandler(patcher).HandlePatchDraft(recorder, request); err == nil {
				t.Fatal("HandlePatchDraft() error = nil, want API_BAD_JSON cause")
			}
			if patcher.calls != 0 {
				t.Fatalf("PatchDraft calls = %d, want 0 after decode failure", patcher.calls)
			}
			assertErrorEnvelope(t, recorder, http.StatusBadRequest, "API_BAD_JSON")
		})
	}
}

func TestHandlePatchDraftIgnoresUnknownOnlyFieldsAsEmptyPatch(t *testing.T) {
	patcher := &recordingPatcher{result: domaindrafts.Draft{NodeID: "node-id", Version: 2}}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/nodes/node-id/draft",
		strings.NewReader(`{"version":99,"schema_version":"ignored","traffic_policy":{"quota":1},"identity":{"uuid":"ignored"}}`),
	)

	if err := httpdrafts.NewPatchHandler(patcher).HandlePatchDraft(recorder, request); err != nil {
		t.Fatalf("HandlePatchDraft() error = %v", err)
	}
	if patcher.calls != 1 || !reflect.DeepEqual(patcher.patch, domaindrafts.Patch{}) {
		t.Fatalf("PatchDraft calls/patch = %d/%#v, want one empty Patch", patcher.calls, patcher.patch)
	}
}

func TestHandlePatchDraftPreservesProviderAndWriterCauses(t *testing.T) {
	providerCause := errors.New("draft patch provider sentinel")
	patcher := &recordingPatcher{err: providerCause}
	request := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/nodes/node-id/draft",
		strings.NewReader(`{}`),
	)

	err := httpdrafts.NewPatchHandler(patcher).HandlePatchDraft(&brokenResponseWriter{}, request)
	if !errors.Is(err, providerCause) {
		t.Fatalf("error = %v, want provider cause %v", err, providerCause)
	}
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("error = %v, want writer cause %v", err, io.ErrClosedPipe)
	}
}

func TestHandlePatchDraftRealServeMuxPersistsSelectedGroups(t *testing.T) {
	db, path := openDraftHTTPDB(t)
	repository := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	service := domaindrafts.NewPatchService(repository)
	mux := http.NewServeMux()
	mux.Handle("PATCH /api/v1/nodes/{id}/draft", httpdrafts.NewPatchHandler(service))
	server := httptest.NewServer(mux)
	client := server.Client()
	nodeID := "node-http-patch"
	endpoint := server.URL + "/api/v1/nodes/" + nodeID + "/draft"

	first := doPatch(t, client, endpoint, `{"inbounds":[{"id":"in-1","tag":"in-tag","protocol":"vless","port":443}],"outbounds":[{"id":"out-1","tag":"out-tag","protocol":"freedom"}],"core":{"core_type":"xray","target_version":"26.7.28","api_address":"127.0.0.1:10085"},"raw_patch":{"present":true,"value":{"large":90071992547409931234567890}}}`)
	if first.Version != 2 || first.NodeID != nodeID || len(first.Document.Inbounds) != 1 || len(first.Document.Outbounds) != 1 {
		t.Fatalf("first persisted Draft = %#v, want version 2 with typed groups", first)
	}
	if first.Document.Core.CoreType != "xray" || string(first.Document.RawPatch.Value) != `{"large":90071992547409931234567890}` {
		t.Fatalf("first Core/RawPatch = %#v/%#v, want configured core and exact large number", first.Document.Core, first.Document.RawPatch)
	}

	cleared := doPatch(t, client, endpoint, `{"outbounds":[]}`)
	if cleared.Version != 3 || len(cleared.Document.Outbounds) != 0 || !reflect.DeepEqual(cleared.Document.Inbounds, first.Document.Inbounds) || cleared.Document.Core != first.Document.Core || string(cleared.Document.RawPatch.Value) != string(first.Document.RawPatch.Value) {
		t.Fatalf("selected outbound clear = %#v, want version 3, retained inbound/core/raw", cleared)
	}

	zeroCore := doPatch(t, client, endpoint, `{"core":{}}`)
	if zeroCore.Version != 4 || zeroCore.Document.Core != (domaindrafts.CoreMetadata{}) {
		t.Fatalf("zero Core patch = %#v, want version 4 and explicit unconfigured Core", zeroCore)
	}

	presentNull := doPatch(t, client, endpoint, `{"raw_patch":{"present":true,"value":null}}`)
	if presentNull.Version != 5 || !presentNull.Document.RawPatch.Present || string(presentNull.Document.RawPatch.Value) != "null" {
		t.Fatalf("present-null RawPatch = %#v, want present/null at version 5", presentNull.Document.RawPatch)
	}

	presentAbsent := doPatch(t, client, endpoint, `{"raw_patch":{"present":false}}`)
	if presentAbsent.Version != 6 || presentAbsent.Document.RawPatch.Present || string(presentAbsent.Document.RawPatch.Value) != "null" {
		t.Fatalf("absent RawPatch = %#v, want absent/null at version 6", presentAbsent.Document.RawPatch)
	}

	empty := doPatch(t, client, endpoint, `{}`)
	if empty.Version != 7 || !reflect.DeepEqual(empty.Document, presentAbsent.Document) {
		t.Fatalf("empty patch = %#v, want version 7 with unchanged Document", empty)
	}

	bad := doPatchResponse(t, client, endpoint, `{"core":null}`)
	if bad.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid patch status = %d, want %d", bad.StatusCode, http.StatusBadRequest)
	}
	assertErrorResponse(t, bad, "API_BAD_JSON")
	if err := bad.Body.Close(); err != nil {
		t.Fatalf("close invalid response: %v", err)
	}

	current, err := repository.GetOrCreate(context.Background(), nodeID)
	if err != nil {
		t.Fatalf("read after invalid patch: %v", err)
	}
	if current.Version != empty.Version || !reflect.DeepEqual(current.Document, empty.Document) {
		t.Fatalf("row after invalid patch = %#v, want unchanged version/document %#v", current, empty)
	}

	server.Close()
	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened := openReopenedDraftHTTPDB(t, path)
	defer reopened.Close()
	read, err := storedrafts.NewRepository(reopened, storecore.NewTransactor(reopened)).GetOrCreate(context.Background(), nodeID)
	if err != nil {
		t.Fatalf("reopen persisted Draft: %v", err)
	}
	if read.Version != empty.Version || !reflect.DeepEqual(read.Document, empty.Document) {
		t.Fatalf("reopened Draft = %#v, want final saved Draft %#v", read, empty)
	}
}

type recordingPatcher struct {
	ctx    context.Context
	nodeID string
	patch  domaindrafts.Patch
	result domaindrafts.Draft
	err    error
	calls  int
}

func (p *recordingPatcher) PatchDraft(ctx context.Context, nodeID string, patch domaindrafts.Patch) (domaindrafts.Draft, error) {
	p.calls++
	p.ctx = ctx
	p.nodeID = nodeID
	p.patch = patch
	return p.result, p.err
}

type brokenResponseWriter struct{}

func (brokenResponseWriter) Header() http.Header { return make(http.Header) }

func (brokenResponseWriter) WriteHeader(int) {}

func (brokenResponseWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func openDraftHTTPDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		_ = db.Close()
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	return db, path
}

func openReopenedDraftHTTPDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("reopen OpenControllerDB() error = %v", err)
	}
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		_ = db.Close()
		t.Fatalf("reopen RunControllerMigrations() error = %v", err)
	}
	return db
}

func doPatch(t *testing.T, client *http.Client, endpoint, body string) domaindrafts.Draft {
	t.Helper()
	response := doPatchResponse(t, client, endpoint, body)
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("PATCH status = %d, want %d", response.StatusCode, http.StatusOK)
	}
	var envelope struct {
		OK   bool            `json:"ok"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		t.Fatalf("decode PATCH response: %v", err)
	}
	if !envelope.OK || len(envelope.Data) == 0 {
		t.Fatalf("PATCH response envelope = %#v, want successful Draft data", envelope)
	}
	var draft domaindrafts.Draft
	if err := json.Unmarshal(envelope.Data, &draft); err != nil {
		t.Fatalf("decode Draft data: %v", err)
	}
	return draft
}

func doPatchResponse(t *testing.T, client *http.Client, endpoint, body string) *http.Response {
	t.Helper()
	request, err := http.NewRequest(http.MethodPatch, endpoint, strings.NewReader(body))
	if err != nil {
		t.Fatalf("new PATCH request: %v", err)
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("PATCH request: %v", err)
	}
	return response
}

func assertErrorEnvelope(t *testing.T, recorder *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()
	if recorder.Code != wantStatus {
		t.Fatalf("error status = %d, want %d; body=%s", recorder.Code, wantStatus, recorder.Body.String())
	}
	var envelope struct {
		OK    bool             `json:"ok"`
		Error *common.APIError `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode error envelope: %v; body=%s", err, recorder.Body.String())
	}
	if envelope.OK || envelope.Error == nil || string(envelope.Error.Code) != wantCode {
		t.Fatalf("error envelope = %#v, want code %q", envelope, wantCode)
	}
}

func assertErrorResponse(t *testing.T, response *http.Response, wantCode string) {
	t.Helper()
	var envelope struct {
		OK    bool             `json:"ok"`
		Error *common.APIError `json:"error"`
	}
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		t.Fatalf("decode HTTP error response: %v", err)
	}
	if envelope.OK || envelope.Error == nil || string(envelope.Error.Code) != wantCode {
		t.Fatalf("HTTP error envelope = %#v, want code %q", envelope, wantCode)
	}
}
