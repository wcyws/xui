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

type CustomCommandRunner interface {
	RunCustomCommand(context.Context, string, string) (contracttask.Task, error)
}
type CustomCommandHandler struct{ service CustomCommandRunner }

func NewCustomCommandHandler(service CustomCommandRunner) *CustomCommandHandler {
	return &CustomCommandHandler{service}
}
func (h *CustomCommandHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleRunCommand(w, r)
}
func (h *CustomCommandHandler) HandleRunCommand(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	var raw json.RawMessage
	err := common.DecodeJSON(r, &raw)
	var command string
	if err == nil {
		command, err = decodeCustomCommand(raw)
	}
	var task contracttask.Task
	if err == nil {
		if h == nil || h.service == nil || reflect.ValueOf(h.service).Kind() == reflect.Pointer && reflect.ValueOf(h.service).IsNil() {
			err = derrors.New(derrors.CodeUnavailable, "custom command is unavailable")
		} else {
			task, err = h.service.RunCustomCommand(r.Context(), r.PathValue("id"), command)
		}
	}
	if err != nil {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err)))
	}
	return common.WriteAPIResultContext(aptAcceptedWriter{w}, r.Context(), result.Ok(task))
}

func decodeCustomCommand(raw json.RawMessage) (string, error) {
	invalid := derrors.New(derrors.CodeInvalid, "request requires exactly one nonblank command string without NUL")
	d := json.NewDecoder(bytes.NewReader(raw))
	token, err := d.Token()
	if err != nil || token != json.Delim('{') {
		return "", invalid
	}
	token, err = d.Token()
	if err != nil || token != "command" {
		return "", invalid
	}
	token, err = d.Token()
	command, ok := token.(string)
	if err != nil || !ok || !domain.ValidCustomCommand(command) || d.More() {
		return "", invalid
	}
	token, err = d.Token()
	if err != nil || token != json.Delim('}') {
		return "", invalid
	}
	return command, nil
}
