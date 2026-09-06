package clients_test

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
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	httpclients "github.com/wcyws/xui/internal/controller/httpapi/clients"
)

func TestHandleCreateClientUsesExactContextAndInputOnceAndReturnsCompleteClient(t *testing.T) {
	ctx := context.WithValue(context.Background(), clientContextKey("caller"), "value")
	input := domainclients.GlobalClient{
		ID:                   "client-create-id",
		Name:                 "display name",
		Email:                "client@example.com",
		VLESSUUID:            "vless-uuid",
		HY2Auth:              "hy2-auth",
		XrayUserStatIdentity: "xray-stat-identity",
	}
	persisted := input
	persisted.CreatedAt = time.Date(2026, time.September, 6, 1, 2, 3, 4, time.UTC)
	persisted.UpdatedAt = time.Date(2026, time.September, 6, 2, 3, 4, 5, time.UTC)
	creator := &recordingClientCreator{value: persisted}
	handler := httpclients.NewCreateHandler(creator)
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/clients",
		strings.NewReader(`{"id":"client-create-id","name":"display name","email":"client@example.com","vless_uuid":"vless-uuid","hy2_auth":"hy2-auth","xray_user_stat_identity":"xray-stat-identity","created_at":"2020-01-01T00:00:00Z","updated_at":"2020-01-02T00:00:00Z"}`),
	).WithContext(ctx)
	recorder := httptest.NewRecorder()

	if err := handler.HandleCreateClient(recorder, req); err != nil {
		t.Fatalf("HandleCreateClient() error = %v", err)
	}
	if creator.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", creator.calls)
	}
	if creator.ctx != ctx {
		t.Fatalf("provider context = %p, want exact request context %p", creator.ctx, ctx)
	}
	if !reflect.DeepEqual(creator.input, input) {
		t.Fatalf("provider input = %#v, want exact input %#v", creator.input, input)
	}

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var envelope struct {
		OK        bool                       `json:"ok"`
		RequestID string                     `json:"request_id"`
		Data      map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode success envelope: %v; body=%s", err, recorder.Body.String())
	}
	if !envelope.OK || envelope.RequestID == "" {
		t.Fatalf("success envelope = %#v, want ok and request ID", envelope)
	}
	if got, wantKeys := sortedJSONKeys(envelope.Data), []string{
		"created_at",
		"email",
		"hy2_auth",
		"id",
		"name",
		"updated_at",
		"vless_uuid",
		"xray_user_stat_identity",
	}; !reflect.DeepEqual(got, wantKeys) {
		t.Fatalf("client data keys = %v, want %v", got, wantKeys)
	}
	var got clientJSON
	if err := json.Unmarshal(recorder.Body.Bytes(), &struct {
		Data *clientJSON `json:"data"`
	}{Data: &got}); err != nil {
		t.Fatalf("decode client data: %v", err)
	}
	if !reflect.DeepEqual(got, clientJSONFromDomain(persisted)) {
		t.Fatalf("client data = %#v, want %#v", got, clientJSONFromDomain(persisted))
	}
}

func TestHandleCreateClientReturnsBadJSONWithoutCallingProvider(t *testing.T) {
	creator := &recordingClientCreator{}
	handler := httpclients.NewCreateHandler(creator)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/clients", strings.NewReader("{"))
	recorder := httptest.NewRecorder()

	if err := handler.HandleCreateClient(recorder, req); err == nil {
		t.Fatal("HandleCreateClient() error = nil, want bad JSON error")
	}
	if creator.calls != 0 {
		t.Fatalf("provider calls = %d, want 0", creator.calls)
	}
	assertErrorEnvelope(t, recorder, http.StatusBadRequest, "API_BAD_JSON")
}

func TestHandleCreateClientPreservesProviderAndWriterErrors(t *testing.T) {
	conflict := derrors.New(derrors.CodeConflict, "client already exists")
	for _, tc := range []struct {
		name       string
		err        error
		writer     http.ResponseWriter
		wantStatus int
	}{
		{name: "conflict", err: conflict, writer: httptest.NewRecorder(), wantStatus: http.StatusConflict},
		{name: "provider and writer", err: errors.New("client provider sentinel"), writer: &brokenResponseWriter{}, wantStatus: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			creator := &recordingClientCreator{err: tc.err}
			handler := httpclients.NewCreateHandler(creator)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/clients", strings.NewReader(`{"id":"client-error"}`))

			gotErr := handler.HandleCreateClient(tc.writer, req)
			if !errors.Is(gotErr, tc.err) {
				t.Fatalf("HandleCreateClient() error = %v, want provider error %v", gotErr, tc.err)
			}
			if creator.calls != 1 {
				t.Fatalf("provider calls = %d, want 1", creator.calls)
			}
			if tc.name == "conflict" {
				assertErrorEnvelope(t, tc.writer.(*httptest.ResponseRecorder), tc.wantStatus, "CONFLICT")
				return
			}
			if !errors.Is(gotErr, io.ErrClosedPipe) {
				t.Fatalf("HandleCreateClient() error = %v, want writer error %v", gotErr, io.ErrClosedPipe)
			}
		})
	}
}

func TestHandleGetClientUsesOnlyPathValueAndReturnsCompleteClient(t *testing.T) {
	ctx := context.WithValue(context.Background(), clientContextKey("caller"), "value")
	want := domainclients.GlobalClient{
		ID:                   "client-path-id",
		Name:                 "display name",
		Email:                "client@example.com",
		VLESSUUID:            "vless-uuid",
		HY2Auth:              "hy2-auth",
		XrayUserStatIdentity: "xray-stat-identity",
		CreatedAt:            time.Date(2026, time.September, 5, 1, 2, 3, 4, time.UTC),
		UpdatedAt:            time.Date(2026, time.September, 5, 2, 3, 4, 5, time.UTC),
	}
	reader := &recordingClientReader{value: want}
	handler := httpclients.NewHandler(reader)
	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/clients/path-id?client_id=query-id",
		&panicBody{},
	).WithContext(ctx)
	req.SetPathValue("id", want.ID)
	recorder := httptest.NewRecorder()

	if err := handler.HandleGetClient(recorder, req); err != nil {
		t.Fatalf("HandleGetClient() error = %v", err)
	}
	if reader.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", reader.calls)
	}
	if reader.ctx != ctx {
		t.Fatalf("provider context = %p, want exact request context %p", reader.ctx, ctx)
	}
	if reader.id != want.ID {
		t.Fatalf("provider ID = %q, want exact path ID %q", reader.id, want.ID)
	}

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var envelope struct {
		OK        bool                       `json:"ok"`
		RequestID string                     `json:"request_id"`
		Data      map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode success envelope: %v; body=%s", err, recorder.Body.String())
	}
	if !envelope.OK || envelope.RequestID == "" {
		t.Fatalf("success envelope = %#v, want ok and request ID", envelope)
	}
	if got, wantKeys := sortedJSONKeys(envelope.Data), []string{
		"created_at",
		"email",
		"hy2_auth",
		"id",
		"name",
		"updated_at",
		"vless_uuid",
		"xray_user_stat_identity",
	}; !reflect.DeepEqual(got, wantKeys) {
		t.Fatalf("client data keys = %v, want %v", got, wantKeys)
	}
	var got clientJSON
	if err := json.Unmarshal(recorder.Body.Bytes(), &struct {
		Data *clientJSON `json:"data"`
	}{Data: &got}); err != nil {
		t.Fatalf("decode client data: %v", err)
	}
	if !reflect.DeepEqual(got, clientJSONFromDomain(want)) {
		t.Fatalf("client data = %#v, want %#v", got, clientJSONFromDomain(want))
	}
}

func TestHandleGetClientPreservesProviderErrors(t *testing.T) {
	notFound := derrors.New(derrors.CodeNotFound, "client was not found")
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{name: "not found", err: notFound, wantStatus: http.StatusNotFound, wantCode: "NOT_FOUND"},
		{name: "cancellation", err: context.Canceled, wantStatus: http.StatusInternalServerError, wantCode: "INTERNAL_ERROR"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reader := &recordingClientReader{err: tc.err}
			handler := httpclients.NewHandler(reader)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/clients/provider-id", nil)
			req.SetPathValue("id", "provider-id")
			recorder := httptest.NewRecorder()

			gotErr := handler.HandleGetClient(recorder, req)
			if gotErr != tc.err {
				t.Fatalf("HandleGetClient() error = %p/%v, want exact provider error %p/%v", gotErr, gotErr, tc.err, tc.err)
			}
			if reader.calls != 1 {
				t.Fatalf("provider calls = %d, want 1", reader.calls)
			}
			assertErrorEnvelope(t, recorder, tc.wantStatus, tc.wantCode)
		})
	}
}

func TestHandleGetClientReturnsWriterFailureOnSuccess(t *testing.T) {
	handler := httpclients.NewHandler(&recordingClientReader{value: domainclients.GlobalClient{ID: "writer-id"}})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/clients/writer-id", nil)
	req.SetPathValue("id", "writer-id")

	err := handler.HandleGetClient(&brokenResponseWriter{}, req)
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("HandleGetClient() error = %v, want writer error %v", err, io.ErrClosedPipe)
	}
}

func TestHandleGetClientPreservesProviderAndWriterCauses(t *testing.T) {
	providerErr := errors.New("client provider sentinel")
	handler := httpclients.NewHandler(&recordingClientReader{err: providerErr})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/clients/error-id", nil)
	req.SetPathValue("id", "error-id")

	err := handler.HandleGetClient(&brokenResponseWriter{}, req)
	if !errors.Is(err, providerErr) {
		t.Fatalf("HandleGetClient() error = %v, want provider error %v", err, providerErr)
	}
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("HandleGetClient() error = %v, want writer error %v", err, io.ErrClosedPipe)
	}
}

type recordingClientReader struct {
	value domainclients.GlobalClient
	err   error
	calls int
	ctx   context.Context
	id    string
}

type recordingClientCreator struct {
	value domainclients.GlobalClient
	err   error
	calls int
	ctx   context.Context
	input domainclients.GlobalClient
}

func (r *recordingClientCreator) CreateClient(ctx context.Context, input domainclients.GlobalClient) (domainclients.GlobalClient, error) {
	r.calls++
	r.ctx = ctx
	r.input = input
	if r.err != nil {
		return domainclients.GlobalClient{}, r.err
	}
	return r.value, nil
}

func (r *recordingClientReader) GetClient(ctx context.Context, clientID string) (domainclients.GlobalClient, error) {
	r.calls++
	r.ctx = ctx
	r.id = clientID
	if r.err != nil {
		return domainclients.GlobalClient{}, r.err
	}
	return r.value, nil
}

type clientJSON struct {
	ID                   string    `json:"id"`
	Name                 string    `json:"name"`
	Email                string    `json:"email"`
	VLESSUUID            string    `json:"vless_uuid"`
	HY2Auth              string    `json:"hy2_auth"`
	XrayUserStatIdentity string    `json:"xray_user_stat_identity"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

func clientJSONFromDomain(input domainclients.GlobalClient) clientJSON {
	return clientJSON{
		ID:                   input.ID,
		Name:                 input.Name,
		Email:                input.Email,
		VLESSUUID:            input.VLESSUUID,
		HY2Auth:              input.HY2Auth,
		XrayUserStatIdentity: input.XrayUserStatIdentity,
		CreatedAt:            input.CreatedAt,
		UpdatedAt:            input.UpdatedAt,
	}
}

func assertErrorEnvelope(t *testing.T, recorder *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()
	if recorder.Code != wantStatus {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, wantStatus, recorder.Body.String())
	}
	var envelope struct {
		OK        bool   `json:"ok"`
		RequestID string `json:"request_id"`
		Error     *struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode error envelope: %v; body=%s", err, recorder.Body.String())
	}
	if envelope.OK || envelope.RequestID == "" || envelope.Error == nil {
		t.Fatalf("error envelope = %#v, want failure with request ID", envelope)
	}
	if envelope.Error.Code != wantCode {
		t.Fatalf("error code = %q, want %q", envelope.Error.Code, wantCode)
	}
}

func sortedJSONKeys(values map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	for index := 1; index < len(keys); index++ {
		for position := index; position > 0 && keys[position] < keys[position-1]; position-- {
			keys[position], keys[position-1] = keys[position-1], keys[position]
		}
	}
	return keys
}

type panicBody struct{}

func (*panicBody) Read([]byte) (int, error) { panic("bodyless GET handler must not read request body") }
func (*panicBody) Close() error             { return nil }

type brokenResponseWriter struct{}

func (*brokenResponseWriter) Header() http.Header { return make(http.Header) }
func (*brokenResponseWriter) WriteHeader(int)     {}
func (*brokenResponseWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

type clientContextKey string
