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

type ClientUnassigner interface {
	UnassignClientFromNode(context.Context, string, string) (domainclients.DeleteReport, error)
}

type UnassignHandler struct{ unassigner ClientUnassigner }

func NewUnassignHandler(unassigner ClientUnassigner) *UnassignHandler {
	return &UnassignHandler{unassigner: unassigner}
}

func (h *UnassignHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleUnassignClient(w, r)
}

// HandleUnassignClient consumes only the two exact path IDs.
func (h *UnassignHandler) HandleUnassignClient(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	failure := func(err error) error {
		return joinErrors(err, common.WriteAPIResultContext(w, ctx, result.Err[deleteResponse](err)))
	}
	if h == nil || h.unassigner == nil {
		return failure(derrors.New(derrors.CodeUnavailable, "client unassigner is unavailable"))
	}
	report, err := h.unassigner.UnassignClientFromNode(ctx, r.PathValue("node_id"), r.PathValue("id"))
	if err != nil {
		return failure(err)
	}
	slog.DebugContext(ctx, "API_CLIENT_UNASSIGN", "client_id", report.ClientID, "node_id", r.PathValue("node_id"))
	return common.WriteAPIResultContext(w, ctx, result.Ok(deleteResponse{ClientID: report.ClientID, AffectedNodeIDs: report.AffectedNodeIDs}))
}
