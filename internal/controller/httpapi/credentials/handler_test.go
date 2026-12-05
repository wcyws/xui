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

func TestHandleCreateCredentialSuccessForPasswordAndPrivateKey(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		input     domaincredentials.CreateCredentialInput
		view      domaincredentials.CredentialView
		requestID string
	}{
		{
			name: "password",
			body: `{"name":"password display","type":"password","username":"root","secret":"password-material"}`,
			input: domaincredentials.CreateCredentialInput{
				Name: "password display", Type: domaincredentials.CredentialKindPassword,
				Username: "root", Secret: []byte("password-material"),
			},
			view: domaincredentials.CredentialView{
				Name: "password display", Type: domaincredentials.CredentialKindPassword,
				UpdatedAt: time.Date(2026, time.August, 9, 14, 0, 0, 0, time.UTC),
			},
			requestID: "create-password-request",
		},
		{
			name: "private key",
			body: `{"name":"private key display","type":"private_key","username":"deployer","secret":"-----BEGIN PRIVATE KEY-----\nkey-material\n-----END PRIVATE KEY-----"}`,
			input: domaincredentials.CreateCredentialInput{
				Name: "private key display", Type: domaincredentials.CredentialKindPrivateKey,
				Username: "deployer", Secret: []byte("-----BEGIN PRIVATE KEY-----\nkey-material\n-----END PRIVATE KEY-----"),
			},
			view: domaincredentials.CredentialView{
				Name: "private key display", Type: domaincredentials.CredentialKindPrivateKey,
				UpdatedAt: time.Date(2026, time.August, 9, 14, 1, 0, 0, time.UTC),
			},
			requestID: "create-private-key-request",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := common.WithRequestID(context.WithValue(context.Background(), createContextKey{}, tc.name), tc.requestID)
			creator := &recordingCredentialCreator{view: tc.view}
			h := httpcredentials.NewCreateHandler(creator)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/credentials", strings.NewReader(tc.body)).WithContext(ctx)
			rec := httptest.NewRecorder()

			if err := h.HandleCreateCredential(rec, req); err != nil {
				t.Fatalf("HandleCreateCredential() error = %v", err)
			}
			if creator.calls != 1 {
				t.Fatalf("service calls = %d, want 1", creator.calls)
			}
			if creator.ctx != ctx {
				t.Fatalf("service context = %p, want exact context %p", creator.ctx, ctx)
			}
			if !reflect.DeepEqual(creator.input, tc.input) {
				t.Fatalf("service input = %#v, want %#v", creator.input, tc.input)
			}
			assertCreateSuccessEnvelope(t, rec, tc.view, tc.input.Username, string(tc.input.Secret))
		})
	}
}

func TestHandleCreateCredentialBadJSONDoesNotCallService(t *testing.T) {
	creator := &recordingCredentialCreator{}
	h := httpcredentials.NewCreateHandler(creator)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/credentials", strings.NewReader(`{"name":`))
	rec := httptest.NewRecorder()

	err := h.HandleCreateCredential(rec, req)
	if err == nil {
		t.Fatal("HandleCreateCredential() error = nil, want bad JSON error")
	}
	if creator.calls != 0 {
		t.Fatalf("service calls = %d, want 0 after decode failure", creator.calls)
	}
	assertHandlerErrorEnvelope(t, rec, http.StatusBadRequest, "API_BAD_JSON")
	assertNoCredentialSecrets(t, rec.Body.String(), "password-material", "private-key-material")
}

func TestHandleCreateCredentialMapsServiceErrorsAndCallsOnce(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{
			name:       "validation",
			err:        derrors.Invalid("credential input is invalid", "credentials.CredentialCreator.CreateCredential"),
			wantStatus: http.StatusBadRequest,
			wantCode:   "INVALID_ARGUMENT",
		},
		{
			name:       "service failure",
			err:        errors.New("credential create service sentinel"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   "INTERNAL_ERROR",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			creator := &recordingCredentialCreator{err: tc.err}
			h := httpcredentials.NewCreateHandler(creator)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/credentials", strings.NewReader(`{"name":"create","type":"password","username":"root","secret":"secret-value"}`))
			rec := httptest.NewRecorder()

			gotErr := h.HandleCreateCredential(rec, req)
			if gotErr != tc.err {
				t.Fatalf("HandleCreateCredential() error = %p/%v, want exact service cause %p/%v", gotErr, gotErr, tc.err, tc.err)
			}
			if creator.calls != 1 {
				t.Fatalf("service calls = %d, want 1", creator.calls)
			}
			assertHandlerErrorEnvelope(t, rec, tc.wantStatus, tc.wantCode)
			assertNoCredentialSecrets(t, rec.Body.String(), "secret-value", "root")
		})
	}
}

func TestHandleCreateCredentialPreservesServiceAndWriterCauses(t *testing.T) {
	serviceCause := errors.New("credential create service sentinel")
	h := httpcredentials.NewCreateHandler(&recordingCredentialCreator{err: serviceCause})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/credentials", strings.NewReader(`{"name":"create","type":"password","username":"root","secret":"secret-value"}`))

	err := h.HandleCreateCredential(&brokenResponseWriter{}, req)
	if !errors.Is(err, serviceCause) {
		t.Fatalf("error = %v, want service cause %v", err, serviceCause)
	}
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("error = %v, want writer cause %v", err, io.ErrClosedPipe)
	}
}

func TestHandleUpdateCredentialTranslatesPatchAndUsesCommonSerializer(t *testing.T) {
	ctx := common.WithRequestID(context.WithValue(context.Background(), updateContextKey{}, "caller"), "update-request")
	wantView := domaincredentials.CredentialView{
		Name:      "updated display",
		Type:      domaincredentials.CredentialKindPrivateKey,
		UpdatedAt: time.Date(2026, time.August, 9, 14, 2, 0, 0, time.UTC),
	}
	updater := &recordingCredentialUpdater{view: wantView}
	h := httpcredentials.NewUpdateHandler(updater)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/credentials/path-id?credential_id=query-id", strings.NewReader(`{"name":"updated display","type":"private_key","username":"deployer","secret":"fresh-secret","unknown":"accepted"}`)).WithContext(ctx)
	req.SetPathValue("id", "path-id")
	rec := httptest.NewRecorder()

	if err := h.HandleUpdateCredential(rec, req); err != nil {
		t.Fatalf("HandleUpdateCredential() error = %v", err)
	}
	if updater.calls != 1 {
		t.Fatalf("service calls = %d, want 1", updater.calls)
	}
	if updater.ctx != ctx {
		t.Fatalf("service context = %p, want exact context %p", updater.ctx, ctx)
	}
	if updater.id != "path-id" {
		t.Fatalf("service ID = %q, want path-id", updater.id)
	}
	if updater.patch.Name == nil || *updater.patch.Name != "updated display" {
		t.Fatalf("patch name = %#v, want updated display", updater.patch.Name)
	}
	if updater.patch.Type == nil || *updater.patch.Type != domaincredentials.CredentialKindPrivateKey {
		t.Fatalf("patch type = %#v, want private_key", updater.patch.Type)
	}
	if updater.patch.Username == nil || *updater.patch.Username != "deployer" {
		t.Fatalf("patch username = %#v, want deployer", updater.patch.Username)
	}
	if updater.patch.Secret == nil || string(*updater.patch.Secret) != "fresh-secret" {
		t.Fatalf("patch secret = %#v, want fresh-secret", updater.patch.Secret)
	}
	assertCreateSuccessEnvelope(t, rec, wantView, "fresh-secret", "deployer", "path-id", "query-id")
}

func TestHandleUpdateCredentialOmittedAndNullSecretRemainNil(t *testing.T) {
	for _, body := range []string{
		`{"name":"updated"}`,
		`{"name":"updated","secret":null,"unknown":true}`,
	} {
		t.Run(body, func(t *testing.T) {
			updater := &recordingCredentialUpdater{}
			h := httpcredentials.NewUpdateHandler(updater)
			req := httptest.NewRequest(http.MethodPatch, "/api/v1/credentials/path-id", strings.NewReader(body))
			req.SetPathValue("id", "path-id")
			rec := httptest.NewRecorder()

			if err := h.HandleUpdateCredential(rec, req); err != nil {
				t.Fatalf("HandleUpdateCredential() error = %v", err)
			}
			if updater.calls != 1 {
				t.Fatalf("service calls = %d, want 1", updater.calls)
			}
			if updater.patch.Secret != nil {
				t.Fatalf("patch secret = %#v, want nil for omitted/null secret", updater.patch.Secret)
			}
		})
	}
}

func TestHandleUpdateCredentialBadJSONDoesNotCallService(t *testing.T) {
	updater := &recordingCredentialUpdater{}
	h := httpcredentials.NewUpdateHandler(updater)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/credentials/path-id", strings.NewReader(`{"name":`))
	req.SetPathValue("id", "path-id")
	rec := httptest.NewRecorder()

	err := h.HandleUpdateCredential(rec, req)
	if err == nil {
		t.Fatal("HandleUpdateCredential() error = nil, want bad JSON error")
	}
	if updater.calls != 0 {
		t.Fatalf("service calls = %d, want 0 after decode failure", updater.calls)
	}
	assertHandlerErrorEnvelope(t, rec, http.StatusBadRequest, "API_BAD_JSON")
}

func TestHandleUpdateCredentialMapsServiceErrorAndPreservesWriterCause(t *testing.T) {
	serviceCause := errors.New("credential update service sentinel")
	h := httpcredentials.NewUpdateHandler(&recordingCredentialUpdater{err: serviceCause})
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/credentials/path-id", strings.NewReader(`{"name":"updated","type":"password","username":"root","secret":"secret-value"}`))
	req.SetPathValue("id", "path-id")
	rec := httptest.NewRecorder()

	err := h.HandleUpdateCredential(rec, req)
	if err != serviceCause {
		t.Fatalf("HandleUpdateCredential() error = %p/%v, want exact service cause %p/%v", err, err, serviceCause, serviceCause)
	}
	assertHandlerErrorEnvelope(t, rec, http.StatusInternalServerError, "INTERNAL_ERROR")
	assertNoCredentialSecrets(t, rec.Body.String(), "secret-value", "root")

	h = httpcredentials.NewUpdateHandler(&recordingCredentialUpdater{err: serviceCause})
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/credentials/path-id", strings.NewReader(`{"name":"updated","type":"password","username":"root","secret":"secret-value"}`))
	req.SetPathValue("id", "path-id")
	err = h.HandleUpdateCredential(&brokenResponseWriter{}, req)
	if !errors.Is(err, serviceCause) {
		t.Fatalf("error = %v, want service cause %v", err, serviceCause)
	}
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("error = %v, want writer cause %v", err, io.ErrClosedPipe)
	}
}

func TestHandleUpdateCredentialDependencyErrorIsTypedAndContextual(t *testing.T) {
	var typedNil *recordingCredentialUpdater
	for _, updater := range []httpcredentials.CredentialUpdater{nil, typedNil} {
		h := httpcredentials.NewUpdateHandler(updater)
		req := httptest.NewRequest(http.MethodPatch, "/api/v1/credentials/path-id", strings.NewReader(`{"secret":"secret-value"}`))
		req.SetPathValue("id", "path-id")
		rec := httptest.NewRecorder()

		err := h.HandleUpdateCredential(rec, req)
		if err == nil {
			t.Fatal("HandleUpdateCredential() error = nil, want dependency error")
		}
		var domainErr *derrors.DomainError
		if !errors.As(err, &domainErr) {
			t.Fatalf("error = %T, want *DomainError", err)
		}
		if domainErr.Op != "httpapi.credentials.HandleUpdateCredential" {
			t.Fatalf("error op = %q, want handler operation", domainErr.Op)
		}
		wantContext := []derrors.KeyValue{
			{Key: "event", Value: "API_CREDENTIAL_UPDATE"},
			{Key: "phase", Value: "dependencies"},
		}
		if !reflect.DeepEqual(domainErr.Context, wantContext) {
			t.Fatalf("error context = %#v, want %#v", domainErr.Context, wantContext)
		}
		assertHandlerErrorEnvelope(t, rec, http.StatusServiceUnavailable, "UNAVAILABLE")
		assertNoCredentialSecrets(t, rec.Body.String(), "secret-value")
	}
}

func TestHandleDeleteCredentialUsesOnlyPathValueAndExactContext(t *testing.T) {
	ctx := common.WithRequestID(context.WithValue(context.Background(), struct{}{}, "caller"), "delete-request")
	wantReport := domaincredentials.DeleteReport{ID: "path-id"}
	deleter := &recordingCredentialDeleter{report: wantReport}
	h := httpcredentials.NewDeleteHandler(deleter)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/credentials/route-id?credential_id=query-id", &panicBody{}).WithContext(ctx)
	req.SetPathValue("id", "path-id")
	rec := httptest.NewRecorder()

	if err := h.HandleDeleteCredential(rec, req); err != nil {
		t.Fatalf("HandleDeleteCredential() error = %v", err)
	}
	if deleter.calls != 1 {
		t.Fatalf("service calls = %d, want 1", deleter.calls)
	}
	if deleter.ctx != ctx {
		t.Fatalf("service context = %p, want exact context %p", deleter.ctx, ctx)
	}
	if deleter.id != "path-id" {
		t.Fatalf("service ID = %q, want path-id", deleter.id)
	}
	if got := rec.Header().Get(common.RequestIDHeader); got != "delete-request" {
		t.Fatalf("request ID header = %q, want delete-request", got)
	}
	assertDeleteSuccessEnvelope(t, rec, wantReport)
}

func TestHandleDeleteCredentialNilAndTypedNilDependenciesAreContextual(t *testing.T) {
	var typedNil *recordingCredentialDeleter
	for _, tc := range []struct {
		name    string
		deleter httpcredentials.CredentialDeleter
	}{
		{name: "nil dependency", deleter: nil},
		{name: "typed nil dependency", deleter: typedNil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const credentialID = "safe-credential-id"
			h := httpcredentials.NewDeleteHandler(tc.deleter)
			req := httptest.NewRequest(http.MethodDelete, "/api/v1/credentials/route-id", nil)
			req.SetPathValue("id", credentialID)
			rec := httptest.NewRecorder()

			err := h.HandleDeleteCredential(rec, req)
			if err == nil {
				t.Fatal("HandleDeleteCredential() error = nil, want dependency error")
			}
			var domainErr *derrors.DomainError
			if !errors.As(err, &domainErr) {
				t.Fatalf("error = %T, want *DomainError", err)
			}
			if domainErr.Code != derrors.CodeUnavailable {
				t.Fatalf("error code = %q, want %q", domainErr.Code, derrors.CodeUnavailable)
			}
			if domainErr.Op != "httpapi.credentials.HandleDeleteCredential" {
				t.Fatalf("error op = %q, want handler operation", domainErr.Op)
			}
			wantContext := []derrors.KeyValue{
				{Key: "event", Value: "API_CREDENTIAL_DELETE"},
				{Key: "phase", Value: "dependencies"},
				{Key: "credential_id", Value: credentialID},
			}
			if !reflect.DeepEqual(domainErr.Context, wantContext) {
				t.Fatalf("error context = %#v, want %#v", domainErr.Context, wantContext)
			}
			assertHandlerErrorEnvelope(t, rec, http.StatusServiceUnavailable, "UNAVAILABLE")
		})
	}
}

func TestHandleDeleteCredentialPassesServiceErrorUnchanged(t *testing.T) {
	serviceCause := errors.New("credential repository conflict cause")
	references := &domaincredentials.DeleteReferencesError{
		Nodes: []domaincredentials.CredentialReference{
			{NodeID: "node-active", Alias: "active", Host: "active.example", SSHPort: 22},
			{NodeID: "node-removed", Alias: "retained", Host: "retained.example", SSHPort: 2222, Removed: true},
		},
		Cause: serviceCause,
	}
	serviceErr := derrors.New(domaincredentials.CodeCredentialInUse, "credential is in use").WithWrap(references)
	h := httpcredentials.NewDeleteHandler(&recordingCredentialDeleter{err: serviceErr})
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/credentials/error-id", nil)
	req.SetPathValue("id", "error-id")
	rec := httptest.NewRecorder()

	gotErr := h.HandleDeleteCredential(rec, req)
	if gotErr != serviceErr {
		t.Fatalf("HandleDeleteCredential() error = %p/%v, want exact service cause %p/%v", gotErr, gotErr, serviceErr, serviceErr)
	}
	if !errors.Is(gotErr, serviceCause) {
		t.Fatalf("error = %v, want service cause %v", gotErr, serviceCause)
	}
	var domainErr *derrors.DomainError
	if !errors.As(gotErr, &domainErr) || domainErr.Code != domaincredentials.CodeCredentialInUse {
		t.Fatalf("error = %#v, want CREDENTIAL_IN_USE domain error", gotErr)
	}
	assertHandlerErrorEnvelope(t, rec, http.StatusConflict, "CONFLICT")
	var body struct {
		Error struct {
			Details struct {
				Reason string                       `json:"reason"`
				Nodes  []map[string]json.RawMessage `json:"nodes"`
			} `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	details := body.Error.Details
	want := []string{
		`{"alias":"active","host":"active.example","node_id":"node-active","removed":false,"ssh_port":22}`,
		`{"alias":"retained","host":"retained.example","node_id":"node-removed","removed":true,"ssh_port":2222}`,
	}
	if details.Reason != "credential_in_use" || len(details.Nodes) != len(want) {
		t.Fatalf("conflict details = %+v", details)
	}
	for i, node := range details.Nodes {
		encoded, err := json.Marshal(node)
		if err != nil || string(encoded) != want[i] {
			t.Fatalf("reference %d = %s, err = %v, want %s", i, encoded, err, want[i])
		}
	}
}

func TestHandleDeleteCredentialPreservesServiceAndWriterCauses(t *testing.T) {
	serviceCause := errors.New("credential delete service sentinel")
	h := httpcredentials.NewDeleteHandler(&recordingCredentialDeleter{err: serviceCause})
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/credentials/broken-id", nil)
	req.SetPathValue("id", "broken-id")

	err := h.HandleDeleteCredential(&brokenResponseWriter{}, req)
	if !errors.Is(err, serviceCause) {
		t.Fatalf("error = %v, want service cause %v", err, serviceCause)
	}
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("error = %v, want writer cause %v", err, io.ErrClosedPipe)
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

type recordingCredentialCreator struct {
	view  domaincredentials.CredentialView
	err   error
	calls int
	ctx   context.Context
	input domaincredentials.CreateCredentialInput
}

func (c *recordingCredentialCreator) CreateCredential(ctx context.Context, input domaincredentials.CreateCredentialInput) (domaincredentials.CredentialView, error) {
	c.calls++
	c.ctx = ctx
	c.input = input
	if c.err != nil {
		return domaincredentials.CredentialView{}, c.err
	}
	return c.view, nil
}

type recordingCredentialUpdater struct {
	view  domaincredentials.CredentialView
	err   error
	calls int
	ctx   context.Context
	id    string
	patch domaincredentials.CredentialUpdatePatch
}

func (u *recordingCredentialUpdater) UpdateCredential(ctx context.Context, id string, patch domaincredentials.CredentialUpdatePatch) (domaincredentials.CredentialView, error) {
	u.calls++
	u.ctx = ctx
	u.id = id
	u.patch = patch
	if u.err != nil {
		return domaincredentials.CredentialView{}, u.err
	}
	return u.view, nil
}

type recordingCredentialDeleter struct {
	report domaincredentials.DeleteReport
	err    error
	calls  int
	ctx    context.Context
	id     string
}

func (d *recordingCredentialDeleter) DeleteCredential(ctx context.Context, id string) (domaincredentials.DeleteReport, error) {
	if d == nil {
		panic("typed-nil deleter must not be called")
	}
	d.calls++
	d.ctx = ctx
	d.id = id
	if d.err != nil {
		return domaincredentials.DeleteReport{}, d.err
	}
	return d.report, nil
}

type panicBody struct{}

func (*panicBody) Read([]byte) (int, error) { panic("bodyless handler must not read request body") }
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
	if got := sortedHandlerKeys(data); !reflect.DeepEqual(got, []string{"id", "name", "type", "updated_at"}) {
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
	for _, forbidden := range []string{`"username"`, `"encrypted_secret"`, `"secret"`, `"created_at"`, input.Username, string(input.EncryptedSecret), "query-id"} {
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

func assertDeleteSuccessEnvelope(t *testing.T, rec *httptest.ResponseRecorder, want domaincredentials.DeleteReport) {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var envelope struct {
		OK        bool                           `json:"ok"`
		RequestID string                         `json:"request_id"`
		Data      domaincredentials.DeleteReport `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode delete success envelope: %v; body=%s", err, rec.Body.String())
	}
	if !envelope.OK || envelope.RequestID == "" {
		t.Fatalf("delete success envelope = %#v, want ok and request ID", envelope)
	}
	if !reflect.DeepEqual(envelope.Data, want) {
		t.Fatalf("delete data = %#v, want %#v", envelope.Data, want)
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

func assertCreateSuccessEnvelope(t *testing.T, rec *httptest.ResponseRecorder, want domaincredentials.CredentialView, forbidden ...string) {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode create success envelope: %v; body=%s", err, rec.Body.String())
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
		t.Fatalf("decode create data: %v", err)
	}
	if got := sortedHandlerKeys(data); !reflect.DeepEqual(got, []string{"id", "name", "type", "updated_at"}) {
		t.Fatalf("create data keys = %v, want [name type updated_at]", got)
	}
	var got domaincredentials.CredentialView
	if err := json.Unmarshal(envelope["data"], &got); err != nil {
		t.Fatalf("decode create view: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("create data = %#v, want %#v", got, want)
	}
	if requestID := string(envelope["request_id"]); requestID == `""` || requestID == "null" {
		t.Fatalf("request_id = %s, want non-empty", requestID)
	}
	assertNoCredentialSecrets(t, rec.Body.String(), append([]string{`"username"`, `"secret"`, `"ciphertext"`, `"encrypted_secret"`, `"created_at"`}, forbidden...)...)
}

func assertNoCredentialSecrets(t *testing.T, body string, forbidden ...string) {
	t.Helper()
	for _, value := range append([]string{`"username"`, `"encrypted_secret"`, `"secret"`, `"created_at"`}, forbidden...) {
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
type createContextKey struct{}
type updateContextKey struct{}
