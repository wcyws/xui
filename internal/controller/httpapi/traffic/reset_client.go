package traffic

import (
	"context"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type ClientTrafficResetter interface {
	ResetClientTraffic(context.Context, string) (contracttask.Task, error)
}
type ClientResetHandler struct{ reset ClientTrafficResetter }

func NewClientResetHandler(reset ClientTrafficResetter) *ClientResetHandler {
	return &ClientResetHandler{reset: reset}
}
func (h *ClientResetHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleResetClientTraffic(w, r)
}

// The exact path is the sole target. This operation does not consume a body.
func (h *ClientResetHandler) HandleResetClientTraffic(w http.ResponseWriter, r *http.Request) error {
	if h == nil || h.reset == nil {
		return common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](derrors.New(derrors.CodeUnavailable, "client reset runtime is unavailable")))
	}
	accepted, err := h.reset.ResetClientTraffic(r.Context(), r.PathValue("id"))
	if err != nil {
		return common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
	}
	return common.WriteAPIResultContext(resetAcceptedWriter{w}, r.Context(), result.Ok(accepted))
}

type resetAcceptedWriter struct{ http.ResponseWriter }

func (w resetAcceptedWriter) WriteHeader(status int) {
	if status == http.StatusOK {
		status = http.StatusAccepted
	}
	w.ResponseWriter.WriteHeader(status)
}
