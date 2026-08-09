package credentials_test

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
	"sort"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	httpcredentials "github.com/wcyws/xui/internal/controller/httpapi/credentials"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
)

func TestHandleGetCredentialRealProviderAndCommonSerializer(t *testing.T) {
	ctx := context.Background()
	db, path := openHandlerDB(t, ctx)
	codec := requireHandlerCodec(t)
	encoded := codec.Encode([]byte("handler-secret-must-not-appear"))
	if encoded.IsErr() {
		t.Fatalf("SecretCodec.Encode() error = %v", encoded.Err())
	}
	input := domaincredentials.SSHCredential{
		ID:              "handler-real-credential",
		Name:            "handler display name",
		Kind:            domaincredentials.CredentialKindPrivateKey,
		Username:        "handler-user",
		EncryptedSecret: append([]byte(nil), encoded.Value()...),
		CreatedAt:       time.Date(2026, time.August, 9, 9, 10, 11, 0, time.UTC),
		UpdatedAt:       time.Date(2026, time.August, 9, 9, 10, 11, 0, time.UTC),
	}
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(ctx, input); err != nil {
		t.Fatalf("Repository.Create() error = %v", err)
	}
	before := readHandlerCredentialRow(t, db, input.ID)
	if err := db.Close(); err != nil {
		t.Fatalf("close initial database: %v", err)
	}
	reopened, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen database: %v", err)
	}
	defer reopened.Close()

	reader := domaincredentials.NewCredentialReader(storecredentials.NewRepository(reopened, nil))
	h := httpcredentials.NewHandler(reader)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/credentials/route-id?credential_id=query-id", &panicBody{})
	req = req.WithContext(common.WithRequestID(req.Context(), "request-real-1"))
	req.SetPathValue("id", input.ID)
	rec := httptest.NewRecorder()
	if err := h.HandleGetCredential(rec, req); err != nil {
		t.Fatalf("HandleGetCredential() error = %v", err)
	}

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if got := rec.Header().Get("X-Request-Id"); got != "request-real-1" {
		t.Fatalf("request id header = %q, want request-real-1", got)
	}
	assertHandlerSuccessEnvelope(t, rec, input)
	after := readHandlerCredentialRow(t, reopened, input.ID)
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("handler changed credential row: before=%#v after=%#v", before, after)
	}
}

func TestHandleGetCredentialUsesOnlyPathValueAndExactContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	service := &recordingCredentialReader{view: domaincredentials.CredentialView{
		Name:      "path-only",
		Type:      domaincredentials.CredentialKindPassword,
		UpdatedAt: time.Date(2026, time.August, 9, 10, 0, 0, 0, time.UTC),
	}}
	h := httpcredentials.NewHandler(service)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/credentials/path-id?credential_id=query-id", &panicBody{})
	req = req.WithContext(ctx)
	req.SetPathValue("id", "path-id")
	rec := httptest.NewRecorder()
	if err := h.HandleGetCredential(rec, req); err != nil {
		t.Fatalf("HandleGetCredential() error = %v", err)
	}
	if service.calls != 1 {
		t.Fatalf("service calls = %d, want 1", service.calls)
	}
	if service.id != "path-id" {
		t.Fatalf("service ID = %q, want path-id", service.id)
	}
	if service.ctx != ctx {
		t.Fatalf("service context = %p, want exact context %p", service.ctx, ctx)
	}
}

func TestHandleGetCredentialMapsErrorsAndPreservesReaderCause(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{name: "invalid", err: derrors.Invalid("credential ID is invalid", "credentials.CredentialReader.GetCredential"), wantStatus: http.StatusBadRequest, wantCode: "INVALID_ARGUMENT"},
		{name: "not found", err: derrors.NotFound("credential was not found", "credentials.CredentialReader.GetCredential"), wantStatus: http.StatusNotFound, wantCode: "NOT_FOUND"},
		{name: "unavailable", err: derrors.Unavailable("credential reader is unavailable", "credentials.CredentialReader.GetCredential"), wantStatus: http.StatusServiceUnavailable, wantCode: "UNAVAILABLE"},
		{name: "internal", err: derrors.New(derrors.CodeInternal, "internal secret details"), wantStatus: http.StatusInternalServerError, wantCode: "INTERNAL_ERROR"},
		{name: "plain error", err: errors.New("plain reader failure"), wantStatus: http.StatusInternalServerError, wantCode: "INTERNAL_ERROR"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service := &recordingCredentialReader{err: tc.err}
			h := httpcredentials.NewHandler(service)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/credentials/error-id", nil)
			req.SetPathValue("id", "error-id")
			rec := httptest.NewRecorder()
			gotErr := h.HandleGetCredential(rec, req)
			if gotErr != tc.err {
				t.Fatalf("HandleGetCredential() error = %p/%v, want exact reader cause %p/%v", gotErr, gotErr, tc.err, tc.err)
			}
			assertHandlerErrorEnvelope(t, rec, tc.wantStatus, tc.wantCode)
			if strings.Contains(rec.Body.String(), "internal secret details") || strings.Contains(rec.Body.String(), "plain reader failure") {
				t.Fatalf("error response leaked reader details: %s", rec.Body.String())
			}
		})
	}
}

func TestHandleGetCredentialNilAndTypedNilDependenciesAreSafe(t *testing.T) {
	var typedNil *recordingCredentialReader
	for _, tc := range []struct {
		name string
		h    *httpcredentials.Handler
	}{
		{name: "nil dependency", h: httpcredentials.NewHandler(nil)},
		{name: "typed nil dependency", h: httpcredentials.NewHandler(typedNil)},
		{name: "nil handler", h: nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/credentials/dependency-id", nil)
			req.SetPathValue("id", "dependency-id")
			rec := httptest.NewRecorder()
			err := tc.h.HandleGetCredential(rec, req)
			if tc.name == "nil handler" {
				if err == nil {
					t.Fatal("nil handler error = nil, want error")
				}
				return
			}
			if err == nil {
				t.Fatal("dependency error = nil, want unavailable error")
			}
			assertHandlerErrorEnvelope(t, rec, http.StatusServiceUnavailable, "UNAVAILABLE")
		})
	}
}

func TestHandleGetCredentialObservesBrokenWriterAndReaderCause(t *testing.T) {
	readerCause := errors.New("reader sentinel")
	h := httpcredentials.NewHandler(&recordingCredentialReader{err: readerCause})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/credentials/broken-id", nil)
	req.SetPathValue("id", "broken-id")
	err := h.HandleGetCredential(&brokenResponseWriter{}, req)
	if !errors.Is(err, readerCause) {
		t.Fatalf("error = %v, want reader cause %v", err, readerCause)
	}
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("error = %v, want writer cause %v", err, io.ErrClosedPipe)
	}
}

func TestHandleGetCredentialRepeatsReadOnly(t *testing.T) {
	service := &recordingCredentialReader{view: domaincredentials.CredentialView{
		Name: "replay", Type: domaincredentials.CredentialKindPrivateKey,
		UpdatedAt: time.Date(2026, time.August, 9, 11, 0, 0, 0, time.UTC),
	}}
	h := httpcredentials.NewHandler(service)
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/credentials/replay-id", nil)
		req.SetPathValue("id", "replay-id")
		rec := httptest.NewRecorder()
		if err := h.HandleGetCredential(rec, req); err != nil {
			t.Fatalf("replay %d error = %v", i, err)
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("replay %d status = %d, want 200", i, rec.Code)
		}
	}
	if service.calls != 2 {
		t.Fatalf("service calls = %d, want 2 read-only calls", service.calls)
	}
}

func TestHandleGetCredentialNilArgumentsDoNotPanic(t *testing.T) {
	h := httpcredentials.NewHandler(&recordingCredentialReader{view: domaincredentials.CredentialView{Name: "ok"}})
	if err := h.HandleGetCredential(nil, httptest.NewRequest(http.MethodGet, "/", nil)); err == nil {
		t.Fatal("nil writer error = nil, want error")
	}
	if err := h.HandleGetCredential(httptest.NewRecorder(), nil); err == nil {
		t.Fatal("nil request error = nil, want error")
	}
}

func TestHandleListCredentialsSuccessAndEmptyUsesArray(t *testing.T) {
	tests := []struct {
		name  string
		views []domaincredentials.CredentialView
	}{
		{
			name: "success",
			views: []domaincredentials.CredentialView{
				{
					Name:      "list display name",
					Type:      domaincredentials.CredentialKindPrivateKey,
					UpdatedAt: time.Date(2026, time.August, 9, 12, 0, 0, 0, time.UTC),
				},
				{
					Name:      "second display name",
					Type:      domaincredentials.CredentialKindPassword,
					UpdatedAt: time.Date(2026, time.August, 9, 12, 1, 0, 0, time.UTC),
				},
			},
		},
		{name: "empty", views: nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := common.WithRequestID(context.WithValue(context.Background(), listContextKey{}, "marker"), "list-request")
			service := &recordingCredentialListReader{views: tc.views}
			before := append([]domaincredentials.CredentialView(nil), service.views...)
			h := httpcredentials.NewListHandler(service)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/credentials?credential_id=query-credential-id", &panicBody{}).WithContext(ctx)
			rec := httptest.NewRecorder()

			if err := h.HandleListCredentials(rec, req); err != nil {
				t.Fatalf("HandleListCredentials() error = %v", err)
			}
			if service.calls != 1 {
				t.Fatalf("service calls = %d, want 1", service.calls)
			}
			if service.ctx != ctx {
				t.Fatalf("service context = %p, want exact context %p", service.ctx, ctx)
			}
			if !reflect.DeepEqual(service.views, before) {
				t.Fatalf("handler changed service views: before=%#v after=%#v", before, service.views)
			}
			assertHandlerListSuccessEnvelope(t, rec, tc.views)
			assertNoCredentialSecrets(t, rec.Body.String(), "query-credential-id", "query-username", "ciphertext-value")
		})
	}
}

func TestHandleListCredentialsMapsErrorsAndPreservesServiceCause(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{
			name:       "unavailable",
			err:        derrors.Unavailable("credential list is unavailable", "credentials.CredentialListReader.ListCredentials"),
			wantStatus: http.StatusServiceUnavailable,
			wantCode:   "UNAVAILABLE",
		},
		{
			name:       "internal secret details stay hidden",
			err:        derrors.New(derrors.CodeInternal, "secret-ciphertext-id-username-created_at"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   "INTERNAL_ERROR",
		},
		{
			name:       "plain error",
			err:        errors.New("plain credential list failure"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   "INTERNAL_ERROR",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service := &recordingCredentialListReader{err: tc.err}
			h := httpcredentials.NewListHandler(service)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/credentials", nil)
			rec := httptest.NewRecorder()

			gotErr := h.HandleListCredentials(rec, req)
			if gotErr != tc.err {
				t.Fatalf("HandleListCredentials() error = %p/%v, want exact service cause %p/%v", gotErr, gotErr, tc.err, tc.err)
			}
			assertHandlerErrorEnvelope(t, rec, tc.wantStatus, tc.wantCode)
			assertNoCredentialSecrets(t, rec.Body.String(), "secret-ciphertext-id-username-created_at")
		})
	}
}

func TestHandleListCredentialsObservesBrokenWriterAndServiceCause(t *testing.T) {
	serviceCause := errors.New("credential list service sentinel")
	h := httpcredentials.NewListHandler(&recordingCredentialListReader{err: serviceCause})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/credentials", nil)

	err := h.HandleListCredentials(&brokenResponseWriter{}, req)
	if !errors.Is(err, serviceCause) {
		t.Fatalf("error = %v, want service cause %v", err, serviceCause)
	}
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("error = %v, want writer cause %v", err, io.ErrClosedPipe)
	}
}

func TestHandleListCredentialsNilAndTypedNilDependenciesAreSafe(t *testing.T) {
	var typedNil *recordingCredentialListReader
	for _, tc := range []struct {
		name string
		h    *httpcredentials.Handler
	}{
		{name: "nil dependency", h: httpcredentials.NewListHandler(nil)},
		{name: "typed nil dependency", h: httpcredentials.NewListHandler(typedNil)},
		{name: "nil handler", h: nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/credentials", nil)
			rec := httptest.NewRecorder()
			err := tc.h.HandleListCredentials(rec, req)
			if tc.name == "nil handler" {
				if err == nil {
					t.Fatal("nil handler error = nil, want error")
				}
				return
			}
			if err == nil {
				t.Fatal("dependency error = nil, want unavailable error")
			}
			assertHandlerErrorEnvelope(t, rec, http.StatusServiceUnavailable, "UNAVAILABLE")
		})
	}
}

func TestHandleListCredentialsRepeatsReadOnly(t *testing.T) {
	views := []domaincredentials.CredentialView{{
		Name:      "replay display name",
		Type:      domaincredentials.CredentialKindPrivateKey,
		UpdatedAt: time.Date(2026, time.August, 9, 13, 0, 0, 0, time.UTC),
	}}
	service := &recordingCredentialListReader{views: views}
	h := httpcredentials.NewListHandler(service)
	ctx := common.WithRequestID(context.Background(), "replay-request")
	var bodies []string
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/credentials", nil).WithContext(ctx)
		rec := httptest.NewRecorder()
		if err := h.HandleListCredentials(rec, req); err != nil {
			t.Fatalf("replay %d error = %v", i, err)
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("replay %d status = %d, want 200", i, rec.Code)
		}
		bodies = append(bodies, rec.Body.String())
	}
	if service.calls != 2 {
		t.Fatalf("service calls = %d, want 2 read-only calls", service.calls)
	}
	if bodies[0] != bodies[1] {
		t.Fatalf("replay bodies differ: first=%s second=%s", bodies[0], bodies[1])
	}
	if !reflect.DeepEqual(service.views, views) {
		t.Fatalf("replay changed service views: got=%#v want=%#v", service.views, views)
	}
}

type recordingCredentialReader struct {
	view  domaincredentials.CredentialView
	err   error
	calls int
	ctx   context.Context
	id    string
}

func (r *recordingCredentialReader) GetCredential(ctx context.Context, id string) (domaincredentials.CredentialView, error) {
	r.calls++
	r.ctx = ctx
	r.id = id
	if r.err != nil {
		return domaincredentials.CredentialView{}, r.err
	}
	return r.view, nil
}

type recordingCredentialListReader struct {
	views []domaincredentials.CredentialView
	err   error
	calls int
	ctx   context.Context
}

func (r *recordingCredentialListReader) ListCredentials(ctx context.Context) ([]domaincredentials.CredentialView, error) {
	r.calls++
	r.ctx = ctx
	if r.err != nil {
		return nil, r.err
	}
	return r.views, nil
}

type panicBody struct{}

func (*panicBody) Read([]byte) (int, error) { panic("GET handler must not read request body") }
func (*panicBody) Close() error             { return nil }

type brokenResponseWriter struct{}

func (*brokenResponseWriter) Header() http.Header { return make(http.Header) }
func (*brokenResponseWriter) WriteHeader(int)     {}
func (*brokenResponseWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

type handlerCredentialRow struct {
	Name, Kind, Username, Secret, UpdatedAt string
}

func openHandlerDB(t *testing.T, ctx context.Context) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		_ = db.Close()
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, path
}

func requireHandlerCodec(t *testing.T) domaincredentials.SecretCodec {
	t.Helper()
	codec := domaincredentials.NewSecretCodec([]byte("0123456789abcdef0123456789abcdef"))
	if codec.IsErr() {
		t.Fatalf("NewSecretCodec() error = %v", codec.Err())
	}
	return codec.Value()
}

func readHandlerCredentialRow(t *testing.T, db *sql.DB, id string) handlerCredentialRow {
	t.Helper()
	var row handlerCredentialRow
	var secret []byte
	if err := db.QueryRow(`SELECT name, kind, username, encrypted_secret, updated_at FROM ssh_credentials WHERE id = ?`, id).
		Scan(&row.Name, &row.Kind, &row.Username, &secret, &row.UpdatedAt); err != nil {
		t.Fatalf("credential snapshot: %v", err)
	}
	row.Secret = string(secret)
	return row
}

func assertHandlerSuccessEnvelope(t *testing.T, rec *httptest.ResponseRecorder, input domaincredentials.SSHCredential) {
	t.Helper()
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode success envelope: %v; body=%s", err, rec.Body.String())
	}
	if got := sortedHandlerKeys(envelope); !reflect.DeepEqual(got, []string{"data", "ok", "request_id"}) {
		t.Fatalf("envelope keys = %v, want [data ok request_id]", got)
	}
	var ok bool
	if err := json.Unmarshal(envelope["ok"], &ok); err != nil || !ok {
		t.Fatalf("envelope ok = %v, decode error = %v", ok, err)
	}
	var data map[string]json.RawMessage
	if err := json.Unmarshal(envelope["data"], &data); err != nil {
		t.Fatalf("decode credential data: %v", err)
	}
	if got := sortedHandlerKeys(data); !reflect.DeepEqual(got, []string{"name", "type", "updated_at"}) {
		t.Fatalf("credential data keys = %v, want [name type updated_at]", got)
	}
	var name, kind, updatedAt string
	if err := json.Unmarshal(data["name"], &name); err != nil {
		t.Fatalf("decode name: %v", err)
	}
	if err := json.Unmarshal(data["type"], &kind); err != nil {
		t.Fatalf("decode type: %v", err)
	}
	if err := json.Unmarshal(data["updated_at"], &updatedAt); err != nil {
		t.Fatalf("decode updated_at: %v", err)
	}
	if name != input.Name || kind != string(input.Kind) {
		t.Fatalf("view data = %q/%q, want %q/%q", name, kind, input.Name, input.Kind)
	}
	if updatedAt == "" {
		t.Fatal("updated_at empty")
	}
	body := rec.Body.String()
	for _, forbidden := range []string{`"id"`, `"username"`, `"encrypted_secret"`, `"secret"`, `"created_at"`, input.ID, input.Username, string(input.EncryptedSecret), "query-id"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("success response contains forbidden field/value %q: %s", forbidden, body)
		}
	}
}

func assertHandlerErrorEnvelope(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, wantStatus, rec.Body.String())
	}
	var envelope struct {
		OK        bool   `json:"ok"`
		RequestID string `json:"request_id"`
		Error     *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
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

func assertHandlerListSuccessEnvelope(t *testing.T, rec *httptest.ResponseRecorder, want []domaincredentials.CredentialView) {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var envelope struct {
		OK        bool                               `json:"ok"`
		RequestID string                             `json:"request_id"`
		Data      []domaincredentials.CredentialView `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode list success envelope: %v; body=%s", err, rec.Body.String())
	}
	if !envelope.OK || envelope.RequestID == "" || envelope.Data == nil {
		t.Fatalf("list success envelope = %#v, want ok/non-nil data/request ID", envelope)
	}
	wantData := want
	if wantData == nil {
		wantData = make([]domaincredentials.CredentialView, 0)
	}
	if !reflect.DeepEqual(envelope.Data, wantData) {
		t.Fatalf("list data = %#v, want %#v", envelope.Data, wantData)
	}
	if wantData != nil && len(wantData) == 0 {
		var raw struct {
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
			t.Fatalf("decode raw list data: %v", err)
		}
		if string(raw.Data) != "[]" {
			t.Fatalf("empty list data = %s, want []", raw.Data)
		}
	}
}

func assertNoCredentialSecrets(t *testing.T, body string, forbidden ...string) {
	t.Helper()
	for _, value := range append([]string{`"id"`, `"username"`, `"encrypted_secret"`, `"secret"`, `"created_at"`}, forbidden...) {
		if strings.Contains(body, value) {
			t.Fatalf("response contains forbidden credential field/value %q: %s", value, body)
		}
	}
}

func sortedHandlerKeys(values map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

var _ http.Handler = (*httpcredentials.Handler)(nil)

type listContextKey struct{}
