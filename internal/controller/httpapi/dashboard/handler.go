// Package dashboard contains the PM09 dashboard HTTP adapters.
package dashboard

import (
	"errors"
	"net/http"
	"reflect"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	controllerdashboard "github.com/wcyws/xui/internal/controller/dashboard"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

const (
	operationSummary = "httpapi.dashboard.HandleDashboardSummary"
	eventDashboard   = "API_DASHBOARD"
)

// SummaryHandler serves the dashboard summary contract. It only depends on
// the PM09 read-model seam and does not create a provider or register a route.
type SummaryHandler struct {
	reader controllerdashboard.SummaryReader
}

// NewSummaryHandler binds the caller-owned dashboard summary reader.
func NewSummaryHandler(reader controllerdashboard.SummaryReader) *SummaryHandler {
	return &SummaryHandler{reader: reader}
}

// ServeHTTP makes SummaryHandler usable as a standard library http.Handler.
// Callers that need the returned write error should invoke
// HandleDashboardSummary directly.
func (h *SummaryHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleDashboardSummary(w, r)
}

// HandleDashboardSummary implements GET /api/v1/dashboard/summary once a
// caller wires the handler into a router. The method passes the exact request
// context to the reader and writes both success and failure through the shared
// common API envelope.
func (h *SummaryHandler) HandleDashboardSummary(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if h == nil || isNilLike(h.reader) {
		dependencyErr := summaryUnavailableError("dashboard summary HTTP handler is unavailable", "dependencies")
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[controllerdashboard.Summary](dependencyErr))
		return joinErrors(dependencyErr, writeErr)
	}

	summary, readErr := h.reader.GetDashboardSummary(ctx)
	if readErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[controllerdashboard.Summary](readErr))
		return joinErrors(readErr, writeErr)
	}
	if !trustedSummary(summary) {
		provenanceErr := summaryUnavailableError("dashboard summary provenance is unavailable", "provenance")
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[controllerdashboard.Summary](provenanceErr))
		return joinErrors(provenanceErr, writeErr)
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(summary))
}

func summaryUnavailableError(message, phase string) error {
	return derrors.Unavailable(
		message,
		operationSummary,
		"event", eventDashboard,
		"phase", phase,
	)
}

func trustedSummary(summary controllerdashboard.Summary) bool {
	switch summary.State {
	case controllerdashboard.StateReady, controllerdashboard.StateNotReady:
	default:
		return false
	}
	return !summary.GeneratedAt.IsZero() &&
		summary.Source.Kind == controllerdashboard.SourceKindPersistedNodeSnapshots &&
		!summary.Source.ObservedAt.IsZero()
}

func joinErrors(primary, secondary error) error {
	switch {
	case primary == nil:
		return secondary
	case secondary == nil:
		return primary
	default:
		return errors.Join(primary, secondary)
	}
}

func isNilLike(value any) bool {
	if value == nil {
		return true
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return reflected.IsNil()
	default:
		return false
	}
}
