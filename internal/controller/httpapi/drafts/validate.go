package drafts

import (
	"context"
	"net/http"

	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

// DraftValidator is the narrow C10-F05 seam consumed by this adapter. The
// handler does not construct persistence, transactions, or validation services.
type DraftValidator interface {
	ValidateDraft(context.Context, string) (ir.ValidationReport, error)
}

// ValidateHandler serves the Draft validation endpoint. Its validator is
// caller-owned and no route is registered by this package.
type ValidateHandler struct {
	validator DraftValidator
}

// NewValidateHandler binds the existing C10-F05 validation service.
func NewValidateHandler(validator DraftValidator) *ValidateHandler {
	return &ValidateHandler{validator: validator}
}

// ServeHTTP makes ValidateHandler usable as a standard library http.Handler.
// Callers that need to observe validation or response-writer failures should
// invoke HandleValidateDraft directly; net/http has no error return.
func (h *ValidateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleValidateDraft(w, r)
}

// HandleValidateDraft implements POST /api/v1/nodes/{id}/draft/validate. The
// endpoint decodes an empty request DTO with no validation overrides, then
// passes the exact request context and path value to C10-F05 once. A report
// returned with a provider error is successful transport data only when it
// contains structured findings; a zero report remains a common error response.
func (h *ValidateHandler) HandleValidateDraft(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	nodeID := r.PathValue("id")

	var request struct{}
	if decodeErr := common.DecodeJSON(r, &request); decodeErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[ir.ValidationReport](decodeErr))
		return joinErrors(decodeErr, writeErr)
	}

	report, validateErr := h.validator.ValidateDraft(ctx, nodeID)
	if validateErr != nil {
		if len(report.Findings) > 0 {
			writeErr := common.WriteAPIResultContext(w, ctx, result.Ok(report))
			return joinErrors(validateErr, writeErr)
		}

		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[ir.ValidationReport](validateErr))
		return joinErrors(validateErr, writeErr)
	}

	return common.WriteAPIResultContext(w, ctx, result.Ok(report))
}
