package systemops

import (
	"context"
	"errors"
	"net/http"
	"reflect"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type NodeRebooter interface {
	RebootNode(context.Context, string) (contracttask.Task, error)
}

type NodeRebootHandler struct{ service NodeRebooter }

func NewNodeRebootHandler(service NodeRebooter) *NodeRebootHandler {
	return &NodeRebootHandler{service: service}
}

func (h *NodeRebootHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleNodeReboot(w, r)
}

func (h *NodeRebootHandler) HandleNodeReboot(w http.ResponseWriter, r *http.Request) error {
	var task contracttask.Task
	var err error
	if h == nil || h.service == nil || reflect.ValueOf(h.service).Kind() == reflect.Pointer && reflect.ValueOf(h.service).IsNil() {
		err = derrors.New(derrors.CodeUnavailable, "node reboot is unavailable")
	} else {
		task, err = h.service.RebootNode(r.Context(), r.PathValue("id"))
	}
	if err != nil {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err)))
	}
	return common.WriteAPIResultContext(aptAcceptedWriter{w}, r.Context(), result.Ok(task))
}
