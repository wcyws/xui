package clients_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	httpclients "github.com/wcyws/xui/internal/controller/httpapi/clients"
)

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
