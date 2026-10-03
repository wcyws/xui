package traffic

import (
	"context"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type NodeTrafficResetter interface {
	ResetNodeTraffic(context.Context, string) (contracttask.Task, error)
}
type NodeResetHandler struct{ reset NodeTrafficResetter }

func NewNodeResetHandler(reset NodeTrafficResetter) *NodeResetHandler {
	return &NodeResetHandler{reset}
}
func (h *NodeResetHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleResetNodeTraffic(w, r)
}
func (h *NodeResetHandler) HandleResetNodeTraffic(w http.ResponseWriter, r *http.Request) error {
	if h == nil || h.reset == nil {
		return common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](derrors.New(derrors.CodeUnavailable, "Node reset runtime is unavailable")))
	}
	accepted, err := h.reset.ResetNodeTraffic(r.Context(), r.PathValue("id"))
	if err != nil {
		return common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
	}
	return common.WriteAPIResultContext(resetAcceptedWriter{w}, r.Context(), result.Ok(accepted))
}
