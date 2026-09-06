package systemops_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	httpops "github.com/wcyws/xui/internal/controller/httpapi/systemops"
	domainsystemops "github.com/wcyws/xui/internal/controller/systemops"
)

func TestHandleKernelListSuccessUsesExactPathContextAndProviderOrder(t *testing.T) {
	ctx := common.WithRequestID(context.WithValue(context.Background(), kernelContextKey{}, "caller"), "kernel-list-request")
	packages := []domainsystemops.KernelPackage{
		{Name: "linux-image-6.1.0-31-amd64", Version: "6.1.0-31", Architecture: "amd64"},
		{Name: "linux-image-6.1.0-30-arm64", Version: "6.1.0-30", Architecture: "arm64"},
	}
	reader := &recordingKernelListReader{packages: packages}
	handler := httpops.NewHandler(reader)
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/nodes/path-id/system/kernels?node_id=query-id",
		nil,
	).WithContext(ctx)
	request.SetPathValue("id", " exact-node-id ")
	recorder := httptest.NewRecorder()

	if err := handler.HandleKernelList(recorder, request); err != nil {
		t.Fatalf("HandleKernelList() error = %v", err)
	}
	if reader.calls != 1 {
		t.Fatalf("reader calls = %d, want 1", reader.calls)
	}
	if reader.ctx != ctx {
		t.Fatalf("reader context = %p, want exact context %p", reader.ctx, ctx)
	}
	if reader.nodeID != " exact-node-id " {
		t.Fatalf("reader node ID = %q, want exact path value", reader.nodeID)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if got := recorder.Header().Get(common.RequestIDHeader); got != "kernel-list-request" {
		t.Fatalf("request ID header = %q, want kernel-list-request", got)
	}

	var envelope struct {
		OK        bool            `json:"ok"`
		RequestID string          `json:"request_id"`
		Data      json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode success envelope: %v; body=%s", err, recorder.Body.String())
	}
	wantData, err := json.Marshal([]httpops.KernelResponse{
		{Name: packages[0].Name, Version: packages[0].Version, Architecture: packages[0].Architecture},
		{Name: packages[1].Name, Version: packages[1].Version, Architecture: packages[1].Architecture},
	})
	if err != nil {
		t.Fatalf("marshal expected kernel data: %v", err)
	}
	if !envelope.OK || envelope.RequestID != "kernel-list-request" || string(envelope.Data) != string(wantData) {
		t.Fatalf("success envelope = %#v, want ordered three-field data %s", envelope, wantData)
	}

	var fields []map[string]json.RawMessage
	if err := json.Unmarshal(envelope.Data, &fields); err != nil {
		t.Fatalf("decode kernel data: %v", err)
	}
	if len(fields) != 2 {
		t.Fatalf("kernel data length = %d, want 2", len(fields))
	}
	if got := sortedJSONKeys(fields[0]); !reflect.DeepEqual(got, []string{"architecture", "name", "version"}) {
		t.Fatalf("kernel DTO fields = %v, want exactly name/version/architecture", got)
	}
}

func TestHandleKernelListSuccessEmitsNonNilEmptyData(t *testing.T) {
	handler := httpops.NewHandler(&recordingKernelListReader{})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/nodes/empty/system/kernels", nil)
	request.SetPathValue("id", "empty")
	recorder := httptest.NewRecorder()

	if err := handler.HandleKernelList(recorder, request); err != nil {
		t.Fatalf("HandleKernelList() error = %v", err)
	}
	var envelope struct {
		OK   bool            `json:"ok"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode empty success envelope: %v; body=%s", err, recorder.Body.String())
	}
	if !envelope.OK || string(envelope.Data) != "[]" {
		t.Fatalf("empty success envelope = %#v, want ok=true and non-nil [] data", envelope)
	}
}

func TestHandleKernelListNilAndTypedNilReaderReturnUnavailable(t *testing.T) {
	var typedNil *recordingKernelListReader
	for _, tc := range []struct {
		name   string
		reader httpops.KernelListReader
	}{
		{name: "nil reader", reader: nil},
		{name: "typed nil reader", reader: typedNil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := httpops.NewHandler(tc.reader)
			request := httptest.NewRequest(http.MethodGet, "/api/v1/nodes/unavailable/system/kernels", nil)
			request.SetPathValue("id", "unavailable")
			recorder := httptest.NewRecorder()

			gotErr := handler.HandleKernelList(recorder, request)
			var domainErr *derrors.DomainError
			if !errors.As(gotErr, &domainErr) {
				t.Fatalf("error = %v, want *DomainError", gotErr)
			}
			if domainErr.Code != derrors.CodeUnavailable || domainErr.Op != "httpapi.systemops.HandleKernelList" {
				t.Fatalf("domain error = code %q/op %q, want unavailable/httpapi.systemops.HandleKernelList", domainErr.Code, domainErr.Op)
			}
			wantContext := []derrors.KeyValue{
				{Key: "event", Value: "API_KERNEL_LIST"},
				{Key: "phase", Value: "dependencies"},
				{Key: "node_id", Value: "unavailable"},
			}
			if !reflect.DeepEqual(domainErr.Context, wantContext) {
				t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
			}
			assertKernelErrorEnvelope(t, recorder, http.StatusServiceUnavailable, "UNAVAILABLE")
		})
	}
}

func TestHandleKernelListPreservesProviderErrorsAndCancellation(t *testing.T) {
	for _, tc := range []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{name: "provider error", err: errors.New("kernel provider sentinel"), wantStatus: http.StatusInternalServerError, wantCode: "INTERNAL_ERROR"},
		{name: "cancellation", err: context.Canceled, wantStatus: http.StatusInternalServerError, wantCode: "INTERNAL_ERROR"},
		{name: "unavailable provider", err: derrors.Unavailable("kernel provider unavailable", "systemops.KernelListReader.ListAvailableKernels"), wantStatus: http.StatusServiceUnavailable, wantCode: "UNAVAILABLE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reader := &recordingKernelListReader{err: tc.err}
			handler := httpops.NewHandler(reader)
			request := httptest.NewRequest(http.MethodGet, "/api/v1/nodes/provider/system/kernels", nil)
			request.SetPathValue("id", "provider")
			recorder := httptest.NewRecorder()

			gotErr := handler.HandleKernelList(recorder, request)
			if gotErr != tc.err {
				t.Fatalf("HandleKernelList() error = %p/%v, want exact provider error %p/%v", gotErr, gotErr, tc.err, tc.err)
			}
			if reader.calls != 1 {
				t.Fatalf("reader calls = %d, want 1", reader.calls)
			}
			assertKernelErrorEnvelope(t, recorder, tc.wantStatus, tc.wantCode)
		})
	}
}

func TestHandleKernelListPreservesProviderAndWriterCauses(t *testing.T) {
	providerCause := errors.New("kernel provider sentinel")
	handler := httpops.NewHandler(&recordingKernelListReader{err: providerCause})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/nodes/error/system/kernels", nil)
	request.SetPathValue("id", "error")

	err := handler.HandleKernelList(&brokenResponseWriter{}, request)
	if !errors.Is(err, providerCause) {
		t.Fatalf("error = %v, want provider cause %v", err, providerCause)
	}
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("error = %v, want writer cause %v", err, io.ErrClosedPipe)
	}
}

func TestHandleKernelListReturnsWriterFailureOnSuccess(t *testing.T) {
	handler := httpops.NewHandler(&recordingKernelListReader{
		packages: []domainsystemops.KernelPackage{{Name: "linux-image-test", Version: "1", Architecture: "amd64"}},
	})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/nodes/writer/system/kernels", nil)
	request.SetPathValue("id", "writer")

	err := handler.HandleKernelList(&brokenResponseWriter{}, request)
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("HandleKernelList() error = %v, want writer error %v", err, io.ErrClosedPipe)
	}
}

type recordingKernelListReader struct {
	packages []domainsystemops.KernelPackage
	err      error
	calls    int
	ctx      context.Context
	nodeID   string
}

func (r *recordingKernelListReader) ListAvailableKernels(ctx context.Context, nodeID string) ([]domainsystemops.KernelPackage, error) {
	r.calls++
	r.ctx = ctx
	r.nodeID = nodeID
	if r.err != nil {
		return nil, r.err
	}
	return r.packages, nil
}

type kernelContextKey struct{}

type brokenResponseWriter struct {
	header http.Header
}

func (w *brokenResponseWriter) Header() http.Header {
	if w.header == nil {
		w.header = make(http.Header)
	}
	return w.header
}

func (w *brokenResponseWriter) WriteHeader(int) {}

func (w *brokenResponseWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func assertKernelErrorEnvelope(t *testing.T, recorder *httptest.ResponseRecorder, wantStatus int, wantCode string) {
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
	if envelope.OK || envelope.RequestID == "" || envelope.Error == nil || envelope.Error.Code != wantCode {
		t.Fatalf("error envelope = %#v, want failure with request ID and code %q", envelope, wantCode)
	}
}

func sortedJSONKeys(fields map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
