package nodes

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
)

type NodeDeleter interface {
	DeleteNode(context.Context, string) (domainnodes.DeleteReport, error)
}

type DeleteHandler struct{ deleter NodeDeleter }

func NewDeleteHandler(deleter NodeDeleter) *DeleteHandler { return &DeleteHandler{deleter: deleter} }

func (h *DeleteHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleDeleteNode(w, r)
}

// HandleDeleteNode consumes only the native exact path ID and request context.
func (h *DeleteHandler) HandleDeleteNode(w http.ResponseWriter, r *http.Request) error {
	if isNilLike(w) || r == nil {
		return errors.New("node HTTP request or response writer is unavailable")
	}
	ctx := r.Context()
	failure := func(err error) error {
		return joinErrors(err, common.WriteAPIResultContext(w, ctx, result.Err[domainnodes.DeleteReport](err)))
	}
	if h == nil || isNilLike(h.deleter) {
		return failure(derrors.Unavailable("node deleter is unavailable", "httpapi.nodes.HandleDeleteNode"))
	}
	report, err := h.deleter.DeleteNode(ctx, r.PathValue("id"))
	if err != nil {
		return failure(err)
	}
	slog.DebugContext(ctx, "API_NODE_DELETE", "node_id", report.ID)
	return common.WriteAPIResultContext(w, ctx, result.Ok(report))
}
