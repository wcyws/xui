package deployment

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	domaindeployment "github.com/wcyws/xui/internal/controller/deployment"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type NodePusher interface {
	PushNodeConfig(context.Context, string) (contracttask.Task, error)
}
type PushHandler struct{ push NodePusher }

func NewPushHandler(push NodePusher) *PushHandler                       { return &PushHandler{push: push} }
func (h *PushHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) { _ = h.HandlePushNode(w, r) }

// HandlePushNode accepts only {} and returns the complete persisted queued
// Task through the common envelope. Its execution belongs to the process.
func (h *PushHandler) HandlePushNode(w http.ResponseWriter, r *http.Request) error {
	var request map[string]json.RawMessage
	if err := common.DecodeJSON(r, &request); err != nil {
		return common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
	}
	if request == nil || len(request) != 0 {
		return common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](derrors.New(derrors.CodeInvalid, "Push request must be an empty object")))
	}
	if h == nil || h.push == nil {
		return common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](derrors.New(derrors.CodeUnavailable, "Push runtime is unavailable")))
	}
	task, err := h.push.PushNodeConfig(r.Context(), r.PathValue("id"))
	if err != nil {
		if errors.Is(err, domaindeployment.ErrSingBoxPushPrerequisites) {
			return common.WriteAPIErrorWithDetails(w, r.Context(), err, map[string]string{"reason": "sing_box_push_prerequisites"})
		}
		return common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
	}
	return common.WriteAPIResultContext(acceptedWriter{w}, r.Context(), result.Ok(task))
}

type acceptedWriter struct{ http.ResponseWriter }

func (w acceptedWriter) WriteHeader(status int) {
	if status == http.StatusOK {
		status = http.StatusAccepted
	}
	w.ResponseWriter.WriteHeader(status)
}
