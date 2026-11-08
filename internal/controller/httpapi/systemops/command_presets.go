package systemops

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domain "github.com/wcyws/xui/internal/controller/systemops"
)

type CommandPresetsHandler struct {
	service *domain.CommandPresetService
}

func NewCommandPresetsHandler(service *domain.CommandPresetService) *CommandPresetsHandler {
	return &CommandPresetsHandler{service: service}
}

func (h *CommandPresetsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.handle(w, r)
}

func (h *CommandPresetsHandler) handle(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		items, err := h.service.List(r.Context())
		return writePresetResult(w, r, items, err)
	case http.MethodPost, http.MethodPut:
		name, command, err := decodePreset(r)
		var preset domain.CommandPreset
		if err == nil {
			if r.Method == http.MethodPost {
				preset, err = h.service.Create(r.Context(), name, command)
			} else {
				preset, err = h.service.Update(r.Context(), r.PathValue("id"), name, command)
			}
		}
		if err == nil && r.Method == http.MethodPost {
			w = presetCreatedWriter{w}
		}
		return writePresetResult(w, r, preset, err)
	case http.MethodDelete:
		id := r.PathValue("id")
		var err error
		if r.Body != nil {
			var first [1]byte
			if _, readErr := io.ReadFull(r.Body, first[:]); readErr != io.EOF {
				err = derrors.New(derrors.CodeInvalid, "delete requires an empty request body").WithWrap(readErr)
			}
		}
		if err == nil {
			err = h.service.Delete(r.Context(), id)
		}
		return writePresetResult(w, r, map[string]string{"preset_id": id}, err)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		return nil
	}
}

func writePresetResult[T any](w http.ResponseWriter, r *http.Request, data T, err error) error {
	if err != nil {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[T](err)))
	}
	return common.WriteAPIResultContext(w, r.Context(), result.Ok(data))
}

type presetCreatedWriter struct{ http.ResponseWriter }

func (w presetCreatedWriter) WriteHeader(status int) {
	if status == http.StatusOK {
		status = http.StatusCreated
	}
	w.ResponseWriter.WriteHeader(status)
}

func decodePreset(r *http.Request) (name, command string, err error) {
	var raw json.RawMessage
	if err := common.DecodeJSON(r, &raw); err != nil {
		return "", "", err
	}
	invalid := derrors.New(derrors.CodeInvalid, "request requires exactly the name and command strings")
	d := json.NewDecoder(bytes.NewReader(raw))
	if token, err := d.Token(); err != nil || token != json.Delim('{') {
		return "", "", invalid
	}
	values := make(map[string]string, 2)
	for d.More() {
		key, err := d.Token()
		if err != nil || (key != "name" && key != "command") {
			return "", "", invalid
		}
		field := key.(string)
		if _, duplicate := values[field]; duplicate {
			return "", "", invalid
		}
		token, err := d.Token()
		value, ok := token.(string)
		if err != nil || !ok {
			return "", "", invalid
		}
		values[field] = value
	}
	if len(values) != 2 {
		return "", "", invalid
	}
	return values["name"], values["command"], nil
}
