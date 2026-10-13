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

type NetworkTuner interface {
	ApplyNetworkTuning(context.Context, string, string) (contracttask.Task, error)
}

type NetworkTuningHandler struct{ service NetworkTuner }

func NewNetworkTuningHandler(service NetworkTuner) *NetworkTuningHandler {
	return &NetworkTuningHandler{service: service}
}

func (h *NetworkTuningHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleApplyNetworkTuning(w, r)
}

func (h *NetworkTuningHandler) HandleApplyNetworkTuning(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	var raw json.RawMessage
	err := common.DecodeJSON(r, &raw)
	var preset string
	if err == nil {
		preset, err = decodeNetworkTuning(raw)
	}
	var t contracttask.Task
	if err == nil {
		if h == nil || h.service == nil || reflect.ValueOf(h.service).Kind() == reflect.Pointer && reflect.ValueOf(h.service).IsNil() {
			err = derrors.New(derrors.CodeUnavailable, "network tuning is unavailable")
		} else {
			t, err = h.service.ApplyNetworkTuning(r.Context(), r.PathValue("id"), preset)
		}
	}
	if err != nil {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err)))
	}
	return common.WriteAPIResultContext(aptAcceptedWriter{w}, r.Context(), result.Ok(t))
}

func decodeNetworkTuning(raw json.RawMessage) (string, error) {
	invalid := derrors.New(derrors.CodeInvalid, "request requires exactly one preset string: bbr-fq-tfo")
	d := json.NewDecoder(bytes.NewReader(raw))
	token, err := d.Token()
	if err != nil || token != json.Delim('{') {
		return "", invalid
	}
	token, err = d.Token()
	if err != nil || token != "preset" {
		return "", invalid
	}
	token, err = d.Token()
	preset, ok := token.(string)
	if err != nil || !ok || preset != domain.NetworkTuningPreset || d.More() {
		return "", invalid
	}
	token, err = d.Token()
	if err != nil || token != json.Delim('}') {
		return "", invalid
	}
	return preset, nil
}
