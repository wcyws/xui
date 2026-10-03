package traffic

import (
	"context"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domain "github.com/wcyws/xui/internal/controller/traffic"
)

type NodeTrafficReader interface {
	GetNodeTraffic(context.Context, string) (domain.NodeTrafficView, error)
}
type NodeTrafficHandler struct{ reader NodeTrafficReader }

func NewNodeTrafficHandler(reader NodeTrafficReader) *NodeTrafficHandler {
	return &NodeTrafficHandler{reader}
}
func (h *NodeTrafficHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleGetNodeTraffic(w, r)
}
func (h *NodeTrafficHandler) HandleGetNodeTraffic(w http.ResponseWriter, r *http.Request) error {
	if h == nil || h.reader == nil {
		return common.WriteAPIResultContext(w, r.Context(), result.Err[domain.NodeTrafficView](derrors.New(derrors.CodeUnavailable, "Node traffic reader is unavailable")))
	}
	view, err := h.reader.GetNodeTraffic(r.Context(), r.PathValue("id"))
	if err != nil {
		return common.WriteAPIResultContext(w, r.Context(), result.Err[domain.NodeTrafficView](err))
	}
	return common.WriteAPIResultContext(w, r.Context(), result.Ok(view))
}
