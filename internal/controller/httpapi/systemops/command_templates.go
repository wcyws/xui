package systemops

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contract "github.com/wcyws/xui/internal/contracts/systemops"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domain "github.com/wcyws/xui/internal/controller/systemops"
)

type CommandTemplates interface {
	ListCommandTemplates(context.Context) (domain.CommandTemplateCatalog, error)
	PreviewCommandTemplate(context.Context, string, string, string, map[string]string) (domain.CommandTemplatePreview, error)
	RunCommandTemplate(context.Context, string, string, string, map[string]string) (contracttask.Task, error)
}
type CommandTemplateHandler struct{ service CommandTemplates }

func NewCommandTemplateHandler(service CommandTemplates) *CommandTemplateHandler {
	return &CommandTemplateHandler{service}
}

func (h *CommandTemplateHandler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var data domain.CommandTemplateCatalog
	err := templatePathQuery(r)
	if err == nil && r.ContentLength != 0 {
		err = derrors.New(derrors.CodeInvalid, "command template catalog requires no body")
	}
	if err == nil {
		if h.service == nil {
			err = derrors.New(derrors.CodeUnavailable, "command templates are unavailable")
		} else {
			data, err = h.service.ListCommandTemplates(r.Context())
		}
	}
	if err != nil {
		_ = common.WriteAPIResultContext(w, r.Context(), result.Err[domain.CommandTemplateCatalog](err))
		return
	}
	_ = common.WriteAPIResultContext(w, r.Context(), result.Ok(data))
}
func templatePathQuery(r *http.Request) error {
	if r.URL.RawQuery != "" || r.URL.ForceQuery {
		return derrors.New(derrors.CodeInvalid, "command template routes require no query")
	}
	return nil
}
func decodeTemplateBody(raw []byte, id string) (string, map[string]string, error) {
	invalid := derrors.New(derrors.CodeInvalid, "request requires the exact template version and string parameters")
	fields, err := contract.ExactObject(raw, "template_version", "params")
	if err != nil {
		return "", nil, invalid
	}
	var version *string
	if json.Unmarshal(fields["template_version"], &version) != nil || version == nil || *version == "" || *version != domain.CommandTemplateVersion(id) {
		return "", nil, invalid
	}
	names := []string{"unit", "lines"}
	if id == "https-basic-status" {
		names = []string{"url", "username", "password"}
	} else if id != "journal-unit" {
		return "", nil, invalid
	}
	paramsRaw, err := contract.ExactObject(fields["params"], names...)
	if err != nil {
		return "", nil, invalid
	}
	params := make(map[string]string, len(names))
	for name, value := range paramsRaw {
		var s *string
		if json.Unmarshal(value, &s) != nil || s == nil {
			return "", nil, invalid
		}
		params[name] = *s
	}
	if err := domain.ValidateCommandTemplateParams(id, params); err != nil {
		return "", nil, err
	}
	return *version, params, nil
}
func (h *CommandTemplateHandler) Preview(w http.ResponseWriter, r *http.Request) {
	_ = h.handle(w, r, false)
}
func (h *CommandTemplateHandler) Run(w http.ResponseWriter, r *http.Request) {
	_ = h.handle(w, r, true)
}
func (h *CommandTemplateHandler) handle(w http.ResponseWriter, r *http.Request, execute bool) error {
	w.Header().Set("Cache-Control", "no-store")
	err := templatePathQuery(r)
	var raw json.RawMessage
	if err == nil {
		err = common.DecodeJSON(r, &raw)
	}
	var version string
	var params map[string]string
	if err == nil {
		version, params, err = decodeTemplateBody(raw, r.PathValue("template"))
	}
	if err == nil && h.service == nil {
		err = derrors.New(derrors.CodeUnavailable, "command templates are unavailable")
	}
	var data any
	if err == nil {
		if execute {
			data, err = h.service.RunCommandTemplate(r.Context(), r.PathValue("id"), r.PathValue("template"), version, params)
		} else {
			data, err = h.service.PreviewCommandTemplate(r.Context(), r.PathValue("id"), r.PathValue("template"), version, params)
		}
	}
	if err != nil {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[any](err)))
	}
	if execute {
		return common.WriteAPIResultContext(aptAcceptedWriter{w}, r.Context(), result.Ok(data))
	}
	return common.WriteAPIResultContext(w, r.Context(), result.Ok(data))
}
