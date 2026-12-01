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

type NodeManagementUpdater interface {
	UpdateManagement(context.Context, string, string) (contracttask.Task, error)
}

func NewManagementUpdateHandler(service NodeManagementUpdater) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" || r.URL.ForceQuery {
			common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](derrors.New(derrors.CodeInvalid, "management update takes no selectors")))
			return
		}
		var raw json.RawMessage
		if err := common.DecodeJSON(r, &raw); err != nil {
			common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
			return
		}
		tag, err := domain.ParseManagementUpdate(raw)
		if err != nil {
			common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
			return
		}
		if service == nil {
			common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](derrors.New(derrors.CodeUnavailable, "management update is unavailable")))
			return
		}
		task, err := service.UpdateManagement(r.Context(), r.PathValue("id"), tag)
		if err != nil {
			common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
			return
		}
		common.WriteAPIResultContext(acceptedWriter{w}, r.Context(), result.Ok(task))
	})
}

type acceptedWriter struct{ http.ResponseWriter }

func (w acceptedWriter) WriteHeader(status int) {
	if status == http.StatusOK {
		status = http.StatusAccepted
	}
	w.ResponseWriter.WriteHeader(status)
}
