package bootstrap

import (
	"context"
	"encoding/json"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	domain "github.com/wcyws/xui/internal/controller/bootstrap"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type NodeBootstrapper interface {
	BootstrapNode(context.Context, string, domain.Options) (contracttask.Task, error)
}
type Handler struct{ service NodeBootstrapper }

func NewHandler(service NodeBootstrapper) *Handler { return &Handler{service: service} }
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var raw json.RawMessage
	if err := common.DecodeJSON(r, &raw); err != nil {
		common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
		return
	}
	options, err := domain.ParseOptions(raw)
	if err != nil {
		common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
		return
	}
	if h == nil || h.service == nil {
		common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](derrors.New(derrors.CodeUnavailable, "Bootstrap is unavailable")))
		return
	}
	task, err := h.service.BootstrapNode(r.Context(), r.PathValue("id"), options)
	if err != nil {
		common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
		return
	}
	common.WriteAPIResultContext(acceptedWriter{w}, r.Context(), result.Ok(task))
}

type acceptedWriter struct{ http.ResponseWriter }

func (w acceptedWriter) WriteHeader(status int) {
	if status == http.StatusOK {
		status = http.StatusAccepted
	}
	w.ResponseWriter.WriteHeader(status)
}
