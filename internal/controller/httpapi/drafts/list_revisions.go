package drafts

import (
	"context"
	"net/http"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	domaindrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type RevisionLister interface {
	ListRevisions(context.Context, string) ([]domaindrafts.NodeRevision, error)
}

// RevisionSummary is the entire public history projection. Frozen identities
// and configuration never enter this DTO; an entry need not have been applied.
type RevisionSummary struct {
	RevisionID   string    `json:"revision_id"`
	NodeID       string    `json:"node_id"`
	DraftVersion int64     `json:"draft_version"`
	CreatedAt    time.Time `json:"created_at"`
}

type ListRevisionsHandler struct{ lister RevisionLister }

func NewListRevisionsHandler(lister RevisionLister) *ListRevisionsHandler {
	return &ListRevisionsHandler{lister: lister}
}
func (h *ListRevisionsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleListRevisions(w, r)
}

// HandleListRevisions is a bodyless GET with a safe four-field response.
func (h *ListRevisionsHandler) HandleListRevisions(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	var revisions []domaindrafts.NodeRevision
	var err error
	if h == nil || h.lister == nil {
		err = derrors.New(derrors.CodeUnavailable, "revision list is unavailable")
	} else {
		revisions, err = h.lister.ListRevisions(ctx, r.PathValue("id"))
	}
	if err != nil {
		return joinErrors(err, common.WriteAPIResultContext(w, ctx, result.Err[[]RevisionSummary](err)))
	}
	summaries := make([]RevisionSummary, 0, len(revisions))
	for _, revision := range revisions {
		summaries = append(summaries, RevisionSummary{RevisionID: revision.RevisionID,
			NodeID: revision.Frozen.Draft.NodeID, DraftVersion: revision.Frozen.Draft.Version, CreatedAt: revision.CreatedAt})
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(summaries))
}
