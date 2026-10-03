package clients

import (
	"context"
	"log/slog"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type ClientDeleter interface {
	DeleteClient(context.Context, string) (domainclients.DeleteReport, error)
}

type DeleteHandler struct{ deleter ClientDeleter }

func NewDeleteHandler(deleter ClientDeleter) *DeleteHandler { return &DeleteHandler{deleter: deleter} }
func (h *DeleteHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleDeleteClient(w, r)
}

// HandleDeleteClient consumes only the exact path ID, never the body or query.
func (h *DeleteHandler) HandleDeleteClient(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	failure := func(err error) error {
		return joinErrors(err, common.WriteAPIResultContext(w, ctx, result.Err[deleteResponse](err)))
	}
	if h == nil || h.deleter == nil {
		return failure(derrors.New(derrors.CodeUnavailable, "client deleter is unavailable"))
	}
	report, err := h.deleter.DeleteClient(ctx, r.PathValue("id"))
	if err != nil {
		return failure(err)
	}
	slog.DebugContext(ctx, "API_CLIENT_DELETE", "client_id", report.ClientID)
	return common.WriteAPIResultContext(w, ctx, result.Ok(deleteResponse{ClientID: report.ClientID, AffectedNodeIDs: report.AffectedNodeIDs}))
}

type deleteResponse struct {
	ClientID        string   `json:"client_id"`
	AffectedNodeIDs []string `json:"affected_node_ids"`
}
