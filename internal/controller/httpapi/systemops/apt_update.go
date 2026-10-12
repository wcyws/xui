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

type AptUpdater interface {
	RunAptUpdate(context.Context, string) (contracttask.Task, error)
}
type AptUpdateHandler struct{ service AptUpdater }

func NewAptUpdateHandler(service AptUpdater) *AptUpdateHandler {
	return &AptUpdateHandler{service: service}
}
func (h *AptUpdateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleAptUpdate(w, r)
}
func (h *AptUpdateHandler) HandleAptUpdate(w http.ResponseWriter, r *http.Request) error {
	var task contracttask.Task
	var err error
	if h == nil || h.service == nil || reflect.ValueOf(h.service).Kind() == reflect.Pointer && reflect.ValueOf(h.service).IsNil() {
		err = derrors.New(derrors.CodeUnavailable, "apt update is unavailable")
	} else {
		task, err = h.service.RunAptUpdate(r.Context(), r.PathValue("id"))
	}
	if err != nil {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err)))
	}
	return common.WriteAPIResultContext(aptAcceptedWriter{w}, r.Context(), result.Ok(task))
}

type aptAcceptedWriter struct{ http.ResponseWriter }

func (w aptAcceptedWriter) WriteHeader(status int) {
	if status == http.StatusOK {
		status = http.StatusAccepted
	}
	w.ResponseWriter.WriteHeader(status)
}
