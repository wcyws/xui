package systemops

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domain "github.com/wcyws/xui/internal/controller/systemops"
)

type KernelInstaller interface {
	InstallKernel(context.Context, string, domain.KernelSelection) (contracttask.Task, error)
}
type KernelInstallHandler struct{ service KernelInstaller }

func NewKernelInstallHandler(service KernelInstaller) *KernelInstallHandler {
	return &KernelInstallHandler{service}
}
func (h *KernelInstallHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleKernelInstall(w, r)
}
func (h *KernelInstallHandler) HandleKernelInstall(w http.ResponseWriter, r *http.Request) error {
	var fields map[string]json.RawMessage
	err := common.DecodeJSON(r, &fields)
	var selection domain.KernelSelection
	if err == nil {
		if len(fields) != 3 {
			err = derrors.New(derrors.CodeInvalid, "kernel selection requires name, version and architecture")
		} else {
			for key, dst := range map[string]*string{"name": &selection.Name, "version": &selection.Version, "architecture": &selection.Architecture} {
				value, ok := fields[key]
				if !ok || string(value) == "null" {
					err = derrors.New(derrors.CodeInvalid, "kernel selection fields must be non-null strings")
					break
				}
				if err = json.Unmarshal(value, dst); err != nil {
					err = derrors.New(derrors.CodeInvalid, "kernel selection fields must be strings")
					break
				}
			}
		}
	}
	var task contracttask.Task
	if err == nil {
		if h == nil || h.service == nil || reflect.ValueOf(h.service).Kind() == reflect.Pointer && reflect.ValueOf(h.service).IsNil() {
			err = derrors.New(derrors.CodeUnavailable, "kernel installation is unavailable")
		} else {
			task, err = h.service.InstallKernel(r.Context(), r.PathValue("id"), selection)
		}
	}
	if err != nil {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err)))
	}
	return common.WriteAPIResultContext(aptAcceptedWriter{w}, r.Context(), result.Ok(task))
}
