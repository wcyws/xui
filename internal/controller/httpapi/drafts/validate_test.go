package drafts_test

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

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	httpdrafts "github.com/wcyws/xui/internal/controller/httpapi/drafts"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
)

func TestHandleValidateDraftReturnsReportAndPassesExactCall(t *testing.T) {
	ctx := common.WithRequestID(context.Background(), "draft-validate-request")
	want := ir.ValidationReport{
		Valid: true,
		Findings: []ir.Validation{{
			Severity:   ir.SeverityWarning,
			Code:       "validation.unreachable_outbound",
			Message:    "outbound is not referenced by any inbound and is not an implicit default",
			ObjectID:   "out-1",
			ObjectType: "outbound",
			Path:       "outbounds[id=out-1]",
		}},
	}
	validator := &recordingDraftValidator{report: want}
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/nodes/path-node/draft/validate",
		strings.NewReader(`{}`),
	).WithContext(ctx)
	request.SetPathValue("id", "path-node")
	recorder := httptest.NewRecorder()

	if err := httpdrafts.NewValidateHandler(validator).HandleValidateDraft(recorder, request); err != nil {
		t.Fatalf("HandleValidateDraft() error = %v", err)
	}
	if validator.calls != 1 || validator.ctx != ctx || validator.nodeID != "path-node" {
		t.Fatalf("ValidateDraft call = %d/%p/%q, want one exact context and path ID", validator.calls, validator.ctx, validator.nodeID)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}

	var envelope struct {
		OK        bool                `json:"ok"`
		RequestID string              `json:"request_id"`
		Data      ir.ValidationReport `json:"data"`
		Error     *common.APIError    `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response envelope: %v; body=%s", err, recorder.Body.String())
	}
	if !envelope.OK || envelope.RequestID != "draft-validate-request" || envelope.Error != nil {
		t.Fatalf("response envelope = %#v, want successful validation response", envelope)
	}
	if !reflect.DeepEqual(envelope.Data, want) {
		t.Fatalf("response report = %#v, want %#v", envelope.Data, want)
	}
}

func TestHandleValidateDraftAcceptsNullAndUnknownBody(t *testing.T) {
	for _, body := range []string{
		"null",
		`{"future":{"provider":"opaque"}}`,
	} {
		t.Run(body, func(t *testing.T) {
			validator := &recordingDraftValidator{report: ir.ValidationReport{Valid: true, Findings: []ir.Validation{}}}
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/nodes/node-id/draft/validate",
				strings.NewReader(body),
			)
			request.SetPathValue("id", "node-id")

			if err := httpdrafts.NewValidateHandler(validator).HandleValidateDraft(recorder, request); err != nil {
				t.Fatalf("HandleValidateDraft() error = %v", err)
			}
			if validator.calls != 1 {
				t.Fatalf("ValidateDraft calls = %d, want 1", validator.calls)
			}
			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
			}
		})
	}
}

func TestHandleValidateDraftRejectsBadBodyWithoutValidating(t *testing.T) {
	for _, body := range []string{
		"",
		`1`,
		`{} {}`,
	} {
		t.Run(body, func(t *testing.T) {
			validator := &recordingDraftValidator{}
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/nodes/node-id/draft/validate",
				strings.NewReader(body),
			)
			request.SetPathValue("id", "node-id")

			if err := httpdrafts.NewValidateHandler(validator).HandleValidateDraft(recorder, request); err == nil {
				t.Fatal("HandleValidateDraft() error = nil, want API_BAD_JSON cause")
			}
			if validator.calls != 0 {
				t.Fatalf("ValidateDraft calls = %d, want 0 after decode failure", validator.calls)
			}
			assertErrorEnvelope(t, recorder, http.StatusBadRequest, "API_BAD_JSON")
		})
	}
}

func TestHandleValidateDraftReturnsConfigReportAndOriginalError(t *testing.T) {
	providerErr := errors.New("draft validation configuration failure")
	want := ir.ValidationReport{
		Valid: false,
		Findings: []ir.Validation{{
			Severity:   ir.SeverityError,
			Code:       "xray.ir.validation_ref_missing",
			Message:    "referenced profile is missing",
			ObjectID:   "in-1",
			ObjectType: "inbound",
			Path:       "inbounds[0].profile_refs[0].profile_id",
		}},
	}
	validator := &recordingDraftValidator{report: want, err: providerErr}
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/nodes/node-id/draft/validate",
		strings.NewReader(`{}`),
	)
	request.SetPathValue("id", "node-id")
	recorder := httptest.NewRecorder()

	err := httpdrafts.NewValidateHandler(validator).HandleValidateDraft(recorder, request)
	if !errors.Is(err, providerErr) {
		t.Fatalf("error = %v, want provider error %v", err, providerErr)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var envelope struct {
		OK    bool                `json:"ok"`
		Data  ir.ValidationReport `json:"data"`
		Error *common.APIError    `json:"error"`
	}
	if decodeErr := json.Unmarshal(recorder.Body.Bytes(), &envelope); decodeErr != nil {
		t.Fatalf("decode response envelope: %v", decodeErr)
	}
	if !envelope.OK || envelope.Error != nil || !reflect.DeepEqual(envelope.Data, want) {
		t.Fatalf("response envelope = %#v, want successful original report", envelope)
	}
}

func TestHandleValidateDraftMapsZeroReportFailure(t *testing.T) {
	providerErr := derrors.NotFound("draft was not found", "drafts.ValidationService.ValidateDraft")
	validator := &recordingDraftValidator{err: providerErr}
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/nodes/missing/draft/validate",
		strings.NewReader(`{}`),
	)
	request.SetPathValue("id", "missing")
	recorder := httptest.NewRecorder()

	err := httpdrafts.NewValidateHandler(validator).HandleValidateDraft(recorder, request)
	if !errors.Is(err, providerErr) {
		t.Fatalf("error = %v, want provider error %v", err, providerErr)
	}
	assertErrorEnvelope(t, recorder, http.StatusNotFound, "NOT_FOUND")
	var envelope struct {
		Data  json.RawMessage  `json:"data"`
		Error *common.APIError `json:"error"`
	}
	if decodeErr := json.Unmarshal(recorder.Body.Bytes(), &envelope); decodeErr != nil {
		t.Fatalf("decode error envelope: %v", decodeErr)
	}
	if len(envelope.Data) != 0 || envelope.Error == nil {
		t.Fatalf("failure envelope = %#v, want no report data and an error", envelope)
	}
}

func TestHandleValidateDraftPreservesProviderAndWriterCauses(t *testing.T) {
	tests := []struct {
		name   string
		report ir.ValidationReport
	}{
		{name: "zero report", report: ir.ValidationReport{}},
		{
			name: "configuration report",
			report: ir.ValidationReport{
				Valid: false,
				Findings: []ir.Validation{{
					Severity: ir.SeverityError,
					Code:     "validation.configuration",
				}},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			providerCause := errors.New("draft validation provider sentinel")
			validator := &recordingDraftValidator{report: test.report, err: providerCause}
			request := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/nodes/node-id/draft/validate",
				strings.NewReader(`{}`),
			)
			request.SetPathValue("id", "node-id")

			err := httpdrafts.NewValidateHandler(validator).HandleValidateDraft(brokenResponseWriter{}, request)
			if !errors.Is(err, providerCause) {
				t.Fatalf("error = %v, want provider cause %v", err, providerCause)
			}
			if !errors.Is(err, io.ErrClosedPipe) {
				t.Fatalf("error = %v, want writer cause", err)
			}
		})
	}
}

func TestHandleValidateDraftUsesRealValidationAndLeavesDraftAndIdentityUnchanged(t *testing.T) {
	const nodeID = "node-http-validate-warning"
	fixture := seedCompileFixture(t, nodeID)
	document := fixture.saved.Document
	document.Outbounds = append(document.Outbounds, controllerdrafts.OutboundConfig{
		OutboundConfig: ir.OutboundConfig{
			ID:       "unused-http",
			Tag:      "unused-http",
			Protocol: ir.ProtocolHTTP,
		},
		HTTP: outbound.HTTPConfig{Address: "unused.example", Port: 8080},
	})
	saved, err := fixture.drafts.Save(context.Background(), controllerdrafts.Draft{
		NodeID:   nodeID,
		Version:  fixture.saved.Version + 1,
		Document: document,
	})
	if err != nil {
		t.Fatalf("seed warning Draft: %v", err)
	}
	validator := validationServiceForCompileFixture(fixture)
	clientRepository := storeclients.NewRepository(fixture.db, storecore.NewTransactor(fixture.db))
	clientBefore, err := clientRepository.Get(context.Background(), "client-http")
	if err != nil {
		t.Fatalf("read client before validation: %v", err)
	}

	serverMux := http.NewServeMux()
	serverMux.Handle(
		"POST /api/v1/nodes/{id}/draft/validate",
		httpdrafts.NewValidateHandler(validator),
	)
	server := httptest.NewServer(serverMux)
	defer server.Close()
	response, err := server.Client().Post(
		server.URL+"/api/v1/nodes/"+nodeID+"/draft/validate",
		"application/json",
		strings.NewReader(`{}`),
	)
	if err != nil {
		t.Fatalf("validation HTTP request: %v", err)
	}
	var envelope struct {
		OK    bool                `json:"ok"`
		Data  ir.ValidationReport `json:"data"`
		Error *common.APIError    `json:"error"`
	}
	if decodeErr := json.NewDecoder(response.Body).Decode(&envelope); decodeErr != nil {
		_ = response.Body.Close()
		t.Fatalf("decode validation response: %v", decodeErr)
	}
	if closeErr := response.Body.Close(); closeErr != nil {
		t.Fatalf("close validation response: %v", closeErr)
	}
	if response.StatusCode != http.StatusOK || !envelope.OK || envelope.Error != nil {
		t.Fatalf("validation response status/envelope = %d/%#v, want successful response", response.StatusCode, envelope)
	}
	wantWarning := ir.Validation{
		Severity:   ir.SeverityWarning,
		Code:       "validation.unreachable_outbound",
		Message:    "outbound is not referenced by any inbound and is not an implicit default",
		ObjectID:   "unused-http",
		ObjectType: "outbound",
		Path:       "outbounds[id=unused-http]",
	}
	if !envelope.Data.Valid || !reflect.DeepEqual(envelope.Data.Findings, []ir.Validation{wantWarning}) {
		t.Fatalf("validation report = %#v, want valid warning report %#v", envelope.Data, wantWarning)
	}

	readBack, err := fixture.drafts.GetOrCreate(context.Background(), nodeID)
	if err != nil {
		t.Fatalf("Draft read after validation: %v", err)
	}
	assertCompileDraftUnchanged(t, readBack, saved)
	clientAfter, err := clientRepository.Get(context.Background(), "client-http")
	if err != nil {
		t.Fatalf("read client after validation: %v", err)
	}
	if !reflect.DeepEqual(clientAfter, clientBefore) {
		t.Fatalf("client identity after validation = %#v, want unchanged %#v", clientAfter, clientBefore)
	}

	if err := fixture.db.Close(); err != nil {
		t.Fatalf("close validation DB: %v", err)
	}
	reopened := openReopenedDraftHTTPDB(t, fixture.path)
	defer reopened.Close()
	reopenedDraft, err := storedrafts.NewRepository(reopened, storecore.NewTransactor(reopened)).GetOrCreate(context.Background(), nodeID)
	if err != nil {
		t.Fatalf("reopen Draft read after validation: %v", err)
	}
	assertCompileDraftUnchanged(t, reopenedDraft, saved)
	reopenedClient, err := storeclients.NewRepository(reopened, storecore.NewTransactor(reopened)).Get(context.Background(), "client-http")
	if err != nil {
		t.Fatalf("reopen client read after validation: %v", err)
	}
	if !reflect.DeepEqual(reopenedClient, clientBefore) {
		t.Fatalf("reopened client identity = %#v, want unchanged %#v", reopenedClient, clientBefore)
	}
}

func TestHandleValidateDraftRealConfigurationFailureReturnsReportAndDoesNotWrite(t *testing.T) {
	const nodeID = "node-http-validate-failure"
	fixture := seedCompileFixture(t, nodeID)
	document := fixture.saved.Document
	document.Inbounds[0].ProfileRefs = []ir.ProfileRef{{ProfileID: "missing-profile"}}
	saved, err := fixture.drafts.Save(context.Background(), controllerdrafts.Draft{
		NodeID:   nodeID,
		Version:  fixture.saved.Version + 1,
		Document: document,
	})
	if err != nil {
		t.Fatalf("seed failing Draft: %v", err)
	}
	validator := validationServiceForCompileFixture(fixture)
	serverMux := http.NewServeMux()
	serverMux.Handle(
		"POST /api/v1/nodes/{id}/draft/validate",
		httpdrafts.NewValidateHandler(validator),
	)
	server := httptest.NewServer(serverMux)
	defer server.Close()
	response, err := server.Client().Post(
		server.URL+"/api/v1/nodes/"+nodeID+"/draft/validate",
		"application/json",
		strings.NewReader(`{}`),
	)
	if err != nil {
		t.Fatalf("failed validation HTTP request: %v", err)
	}
	var envelope struct {
		OK    bool                `json:"ok"`
		Data  ir.ValidationReport `json:"data"`
		Error *common.APIError    `json:"error"`
	}
	if decodeErr := json.NewDecoder(response.Body).Decode(&envelope); decodeErr != nil {
		_ = response.Body.Close()
		t.Fatalf("decode failed validation response: %v", decodeErr)
	}
	if closeErr := response.Body.Close(); closeErr != nil {
		t.Fatalf("close failed validation response: %v", closeErr)
	}
	if response.StatusCode != http.StatusOK || !envelope.OK || envelope.Error != nil {
		t.Fatalf("failed validation status/envelope = %d/%#v, want report success", response.StatusCode, envelope)
	}
	if envelope.Data.Valid || len(envelope.Data.Findings) != 1 {
		t.Fatalf("failed validation report = %#v, want one invalid finding", envelope.Data)
	}
	finding := envelope.Data.Findings[0]
	if finding.Code != "xray.ir.validation_ref_missing" || finding.ObjectID != "in-http" || finding.ObjectType != "inbound" || finding.Path != "inbounds[0].profile_refs[0].profile_id" {
		t.Fatalf("failed validation finding = %#v, want missing-profile object/path", finding)
	}

	readBack, err := fixture.drafts.GetOrCreate(context.Background(), nodeID)
	if err != nil {
		t.Fatalf("Draft read after failed validation: %v", err)
	}
	assertCompileDraftUnchanged(t, readBack, saved)

	if err := fixture.db.Close(); err != nil {
		t.Fatalf("close failed validation DB: %v", err)
	}
	reopened := openReopenedDraftHTTPDB(t, fixture.path)
	defer reopened.Close()
	reopenedDraft, err := storedrafts.NewRepository(reopened, storecore.NewTransactor(reopened)).GetOrCreate(context.Background(), nodeID)
	if err != nil {
		t.Fatalf("reopen Draft read after failed validation: %v", err)
	}
	assertCompileDraftUnchanged(t, reopenedDraft, saved)
}

func TestHandleValidateDraftMissingDraftDoesNotCreate(t *testing.T) {
	const nodeID = "node-http-validate-missing"
	fixture := newCompileFixture(t, nodeID)
	defer fixture.db.Close()
	validator := validationServiceForCompileFixture(fixture)
	serverMux := http.NewServeMux()
	serverMux.Handle(
		"POST /api/v1/nodes/{id}/draft/validate",
		httpdrafts.NewValidateHandler(validator),
	)
	server := httptest.NewServer(serverMux)
	defer server.Close()
	response, err := server.Client().Post(
		server.URL+"/api/v1/nodes/"+nodeID+"/draft/validate",
		"application/json",
		strings.NewReader(`{}`),
	)
	if err != nil {
		t.Fatalf("missing Draft HTTP request: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("missing Draft status = %d, want %d", response.StatusCode, http.StatusNotFound)
	}
	assertErrorResponse(t, response, "NOT_FOUND")

	var count int
	if err := fixture.db.QueryRow(`SELECT COUNT(*) FROM node_drafts WHERE node_id = ?`, nodeID).Scan(&count); err != nil {
		t.Fatalf("missing Draft row count: %v", err)
	}
	if count != 0 {
		t.Fatalf("missing Draft row count = %d, want 0", count)
	}
}

func TestHandleValidateDraftRealRuntimeFailureReturnsErrorWithoutData(t *testing.T) {
	const nodeID = "node-http-validate-runtime-failure"
	fixture := seedCompileFixture(t, nodeID)
	validator := validationServiceForCompileFixture(fixture)
	if err := fixture.db.Close(); err != nil {
		t.Fatalf("close validation DB: %v", err)
	}
	_, closedDBCause := fixture.db.BeginTx(context.Background(), nil)
	if closedDBCause == nil {
		t.Fatal("closed DB BeginTx() error = nil, want the real database-closed cause")
	}

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/nodes/"+nodeID+"/draft/validate",
		strings.NewReader(`{}`),
	)
	request.SetPathValue("id", nodeID)
	recorder := httptest.NewRecorder()
	err := httpdrafts.NewValidateHandler(validator).HandleValidateDraft(recorder, request)
	if err == nil || !errors.Is(err, closedDBCause) {
		t.Fatalf("error = %v, want real closed DB cause %v", err, closedDBCause)
	}
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusInternalServerError, recorder.Body.String())
	}
	var envelope struct {
		OK    bool             `json:"ok"`
		Data  json.RawMessage  `json:"data"`
		Error *common.APIError `json:"error"`
	}
	if decodeErr := json.Unmarshal(recorder.Body.Bytes(), &envelope); decodeErr != nil {
		t.Fatalf("decode runtime failure envelope: %v", decodeErr)
	}
	if envelope.OK || len(envelope.Data) != 0 || envelope.Error == nil || envelope.Error.Code != common.APIInternalError {
		t.Fatalf("runtime failure envelope = %#v, want INTERNAL_ERROR without data", envelope)
	}
}

type recordingDraftValidator struct {
	ctx    context.Context
	nodeID string
	report ir.ValidationReport
	err    error
	calls  int
}

func (r *recordingDraftValidator) ValidateDraft(ctx context.Context, nodeID string) (ir.ValidationReport, error) {
	r.calls++
	r.ctx = ctx
	r.nodeID = nodeID
	return r.report, r.err
}

func validationServiceForCompileFixture(fixture compileFixture) *controllerdrafts.ValidationService {
	transactor := storecore.NewTransactor(fixture.db)
	return controllerdrafts.NewValidationService(
		transactor,
		fixture.drafts,
		storeclients.NewRepository(fixture.db, transactor),
	)
}
