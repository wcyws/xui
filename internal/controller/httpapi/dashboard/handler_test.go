package dashboard_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	controllerdashboard "github.com/wcyws/xui/internal/controller/dashboard"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	httpdashboard "github.com/wcyws/xui/internal/controller/httpapi/dashboard"
)

func TestHandleDashboardSummarySuccessUsesCommonEnvelopeAndContext(t *testing.T) {
	for _, tc := range []struct {
		name  string
		state controllerdashboard.State
	}{
		{name: "ready", state: controllerdashboard.StateReady},
		{name: "not_ready", state: controllerdashboard.StateNotReady},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := common.WithRequestID(context.WithValue(context.Background(), summaryContextKey{}, "marker"), "dashboard-request")
			summary := controllerdashboard.Summary{
				State:       tc.state,
				GeneratedAt: time.Date(2026, time.August, 20, 10, 11, 12, 123456789, time.UTC),
				Source: controllerdashboard.Source{
					Kind:       controllerdashboard.SourceKindPersistedNodeSnapshots,
					ObservedAt: time.Date(2026, time.August, 20, 10, 0, 0, 0, time.UTC),
				},
			}
			reader := &recordingSummaryReader{summary: summary}
			handler := httpdashboard.NewSummaryHandler(reader)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/summary", nil).WithContext(ctx)
			rec := httptest.NewRecorder()

			if err := handler.HandleDashboardSummary(rec, req); err != nil {
				t.Fatalf("HandleDashboardSummary() error = %v", err)
			}
			if reader.calls != 1 {
				t.Fatalf("reader calls = %d, want 1", reader.calls)
			}
			if reader.ctx != ctx {
				t.Fatalf("reader context = %p, want exact context %p", reader.ctx, ctx)
			}
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
			}
			if got := rec.Header().Get(common.RequestIDHeader); got != "dashboard-request" {
				t.Fatalf("request ID header = %q, want dashboard-request", got)
			}
			want := `{"ok":true,"request_id":"dashboard-request","data":{"state":"` + string(tc.state) + `","generated_at":"2026-08-20T10:11:12.123456789Z","source":{"kind":"persisted_node_snapshots","observed_at":"2026-08-20T10:00:00Z"}}}`
			if rec.Body.String() != want {
				t.Fatalf("body = %s, want %s", rec.Body.String(), want)
			}
		})
	}
}

func TestHandleDashboardSummaryNilAndTypedNilReaderReturnUnavailable(t *testing.T) {
	var typedNil *recordingSummaryReader
	for _, tc := range []struct {
		name   string
		reader controllerdashboard.SummaryReader
	}{
		{name: "nil reader", reader: nil},
		{name: "typed nil reader", reader: typedNil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := httpdashboard.NewSummaryHandler(tc.reader)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/summary", nil)
			rec := httptest.NewRecorder()

			err := handler.HandleDashboardSummary(rec, req)
			assertUnavailable(t, err, rec)
			var domainErr *derrors.DomainError
			if !errors.As(err, &domainErr) {
				t.Fatalf("error = %T, want *DomainError", err)
			}
			wantContext := []derrors.KeyValue{
				{Key: "event", Value: "API_DASHBOARD"},
				{Key: "phase", Value: "dependencies"},
			}
			if !reflect.DeepEqual(domainErr.Context, wantContext) {
				t.Fatalf("error context = %#v, want %#v", domainErr.Context, wantContext)
			}
		})
	}
}

func TestHandleDashboardSummaryRejectsUntrustedSummary(t *testing.T) {
	valid := controllerdashboard.Summary{
		State:       controllerdashboard.StateReady,
		GeneratedAt: time.Date(2026, time.August, 20, 10, 11, 12, 0, time.UTC),
		Source: controllerdashboard.Source{
			Kind:       controllerdashboard.SourceKindPersistedNodeSnapshots,
			ObservedAt: time.Date(2026, time.August, 20, 10, 0, 0, 0, time.UTC),
		},
	}
	for _, tc := range []struct {
		name    string
		summary controllerdashboard.Summary
	}{
		{name: "invalid state", summary: func() controllerdashboard.Summary { s := valid; s.State = "unknown"; return s }()},
		{name: "missing generated at", summary: func() controllerdashboard.Summary { s := valid; s.GeneratedAt = time.Time{}; return s }()},
		{name: "untrusted source kind", summary: func() controllerdashboard.Summary { s := valid; s.Source.Kind = "fixture"; return s }()},
		{name: "missing observed at", summary: func() controllerdashboard.Summary { s := valid; s.Source.ObservedAt = time.Time{}; return s }()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := httpdashboard.NewSummaryHandler(&recordingSummaryReader{summary: tc.summary})
			req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/summary", nil)
			rec := httptest.NewRecorder()

			err := handler.HandleDashboardSummary(rec, req)
			assertUnavailable(t, err, rec)
		})
	}
}

func TestHandleDashboardSummaryPreservesUnavailableReaderCause(t *testing.T) {
	readerCause := derrors.Unavailable("persisted dashboard read model is unavailable", "dashboard.SummaryReader.GetDashboardSummary")
	handler := httpdashboard.NewSummaryHandler(&recordingSummaryReader{err: readerCause})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/summary", nil)
	rec := httptest.NewRecorder()

	gotErr := handler.HandleDashboardSummary(rec, req)
	if gotErr != readerCause {
		t.Fatalf("HandleDashboardSummary() error = %p/%v, want exact reader cause %p/%v", gotErr, gotErr, readerCause, readerCause)
	}
	if !errors.Is(gotErr, derrors.ErrUnavailable) {
		t.Fatalf("error = %v, want unavailable domain error", gotErr)
	}
	assertUnavailable(t, gotErr, rec)
}

type recordingSummaryReader struct {
	summary controllerdashboard.Summary
	err     error
	calls   int
	ctx     context.Context
}

func (r *recordingSummaryReader) GetDashboardSummary(ctx context.Context) (controllerdashboard.Summary, error) {
	if r == nil {
		panic("typed-nil summary reader must not be called")
	}
	r.calls++
	r.ctx = ctx
	if r.err != nil {
		return controllerdashboard.Summary{}, r.err
	}
	return r.summary, nil
}

type summaryContextKey struct{}

func assertUnavailable(t *testing.T, err error, rec *httptest.ResponseRecorder) {
	t.Helper()
	if err == nil {
		t.Fatal("error = nil, want unavailable error")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %T, want *DomainError", err)
	}
	if domainErr.Code != derrors.CodeUnavailable {
		t.Fatalf("error code = %q, want %q", domainErr.Code, derrors.CodeUnavailable)
	}
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusServiceUnavailable, rec.Body.String())
	}
	var envelope struct {
		OK    bool `json:"ok"`
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode error envelope: %v", err)
	}
	if envelope.OK {
		t.Fatal("error envelope ok = true, want false")
	}
	if envelope.Error.Code != "UNAVAILABLE" {
		t.Fatalf("wire error code = %q, want UNAVAILABLE", envelope.Error.Code)
	}
}
