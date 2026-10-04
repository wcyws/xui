package drafts

import (
	"context"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	domaindrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type DraftResetter interface {
	ResetDraftToRevision(context.Context, string, string) (domaindrafts.Draft, error)
}

type ResetDraftRequest struct {
	RevisionID string `json:"revision_id"`
}
type ResetHandler struct{ resetter DraftResetter }

func NewResetHandler(resetter DraftResetter) *ResetHandler { return &ResetHandler{resetter: resetter} }
func (h *ResetHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleResetDraftToRevision(w, r)
}

// HandleResetDraftToRevision decodes the explicit history ID and returns the
// actual saved Draft. It performs no compilation or deployment work.
func (h *ResetHandler) HandleResetDraftToRevision(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var request ResetDraftRequest
	err := common.DecodeJSON(r, &request)
	if err == nil && request.RevisionID == "" {
		err = derrors.New(derrors.CodeInvalid, "revision_id is required")
	}
	var saved domaindrafts.Draft
	if err == nil {
		if h == nil || h.resetter == nil {
			err = derrors.New(derrors.CodeUnavailable, "revision restore is unavailable")
		} else {
			saved, err = h.resetter.ResetDraftToRevision(ctx, r.PathValue("id"), request.RevisionID)
		}
	}
	if err != nil {
		return joinErrors(err, common.WriteAPIResultContext(w, ctx, result.Err[domaindrafts.Draft](err)))
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(saved))
}
