package drafts

import (
	"context"
	"net/http"

	"github.com/wcyws/xui/internal/contracts/result"
	domaindrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

// DraftReader is the narrow C10-F01 seam consumed by this adapter. The
// handler does not construct persistence, transactions, or draft services.
type DraftReader interface {
	GetOrCreateDraft(context.Context, string) (domaindrafts.DraftView, error)
}

// GetHandler serves the Draft read endpoint. Its reader is caller-owned and
// no route is registered by this package.
type GetHandler struct {
	reader DraftReader
}

// NewGetHandler binds the existing C10-F01 draft reader.
func NewGetHandler(reader DraftReader) *GetHandler {
	return &GetHandler{reader: reader}
}

// ServeHTTP makes GetHandler usable as a standard library http.Handler.
// Callers that need to observe reader or response-writer failures should
// invoke HandleGetDraft directly; net/http has no error return.
func (h *GetHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleGetDraft(w, r)
}

// HandleGetDraft implements GET /api/v1/nodes/{id}/draft. It passes the exact
// request context and path value to C10-F01 once, then writes its DraftView
// through the common response envelope. Provider and response-writer failures
// remain observable, including when both occur.
func (h *GetHandler) HandleGetDraft(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	view, readErr := h.reader.GetOrCreateDraft(ctx, r.PathValue("id"))
	if readErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domaindrafts.DraftView](readErr))
		return joinErrors(readErr, writeErr)
	}

	return common.WriteAPIResultContext(w, ctx, result.Ok(view))
}
