package systemops

import (
	"bytes"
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

type SystemUpgrader interface {
	RunSystemUpgrade(context.Context, string, string) (contracttask.Task, error)
}
type SystemUpgradeHandler struct{ service SystemUpgrader }

func NewSystemUpgradeHandler(service SystemUpgrader) *SystemUpgradeHandler {
	return &SystemUpgradeHandler{service}
}
func (h *SystemUpgradeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleSystemUpgrade(w, r)
}
func (h *SystemUpgradeHandler) HandleSystemUpgrade(w http.ResponseWriter, r *http.Request) error {
	var raw json.RawMessage
	err := common.DecodeJSON(r, &raw)
	var mode string
	if err == nil {
		mode, err = decodeUpgradeMode(raw)
	}
	var task contracttask.Task
	if err == nil {
		if h == nil || h.service == nil || reflect.ValueOf(h.service).Kind() == reflect.Pointer && reflect.ValueOf(h.service).IsNil() {
			err = derrors.New(derrors.CodeUnavailable, "system upgrade is unavailable")
		} else {
			task, err = h.service.RunSystemUpgrade(r.Context(), r.PathValue("id"), mode)
		}
	}
	if err != nil {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err)))
	}
	return common.WriteAPIResultContext(aptAcceptedWriter{w}, r.Context(), result.Ok(task))
}
func decodeUpgradeMode(raw json.RawMessage) (string, error) {
	invalid := derrors.New(derrors.CodeInvalid, "system upgrade requires exactly one mode string: upgrade or dist-upgrade")
	d := json.NewDecoder(bytes.NewReader(raw))
	token, err := d.Token()
	if err != nil || token != json.Delim('{') {
		return "", invalid
	}
	token, err = d.Token()
	if err != nil || token != "mode" {
		return "", invalid
	}
	token, err = d.Token()
	mode, ok := token.(string)
	if err != nil || !ok || !domain.ValidUpgradeMode(mode) || d.More() {
		return "", invalid
	}
	token, err = d.Token()
	if err != nil || token != json.Delim('}') {
		return "", invalid
	}
	return mode, nil
}
