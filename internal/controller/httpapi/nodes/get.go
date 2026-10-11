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

type NodeDetailReader interface {
	GetNodeDetail(context.Context, string) (domainnodes.SavedNodeDetail, error)
}
type GetHandler struct{ reader NodeDetailReader }

func NewGetHandler(reader NodeDetailReader) *GetHandler                { return &GetHandler{reader: reader} }
func (h *GetHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) { _ = h.HandleGetNode(w, r) }
func (h *GetHandler) HandleGetNode(w http.ResponseWriter, r *http.Request) error {
	if isNilLike(w) || r == nil {
		return errors.New("node HTTP request or response writer is unavailable")
	}
	ctx := r.Context()
	w.Header().Set("Cache-Control", "no-store")
	failure := func(err error) error {
		return joinErrors(err, common.WriteAPIResultContext(w, ctx, result.Err[domainnodes.SavedNodeDetail](err)))
	}
	if h == nil || isNilLike(h.reader) {
		return failure(derrors.Unavailable("node detail reader is unavailable", "httpapi.nodes.HandleGetNode"))
	}
	detail, err := h.reader.GetNodeDetail(ctx, r.PathValue("id"))
	if err != nil {
		return failure(err)
	}
	slog.DebugContext(ctx, "API_NODE_GET", "node_id", detail.Node.ID)
	return common.WriteAPIResultContext(w, ctx, result.Ok(detail))
}
