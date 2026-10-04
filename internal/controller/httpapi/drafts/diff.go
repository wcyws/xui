package drafts

import (
	"context"
	"net/http"

	"github.com/wcyws/xui/internal/contracts/result"
	domaindrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type DraftDiffer interface {
	DiffAgainstApplied(context.Context, string) (domaindrafts.DraftDiff, error)
}

type DiffHandler struct{ differ DraftDiffer }

func NewDiffHandler(differ DraftDiffer) *DiffHandler { return &DiffHandler{differ: differ} }

func (h *DiffHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) { _ = h.HandleDiffDraft(w, r) }

// HandleDiffDraft is a bodyless GET adapter. It accepts no browser overrides.
func (h *DiffHandler) HandleDiffDraft(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	diff, err := h.differ.DiffAgainstApplied(ctx, r.PathValue("id"))
	if err != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domaindrafts.DraftDiff](err))
		return joinErrors(err, writeErr)
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(diff))
}
