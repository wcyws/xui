package recovery

import (
	"encoding/json"
	"errors"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/dd"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type DDHandler struct {
	service *dd.Service
	action  string
}

func NewDDHandler(service *dd.Service, action string) *DDHandler {
	return &DDHandler{service: service, action: action}
}
func (h *DDHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) { _ = h.Handle(w, r) }
func (h *DDHandler) Handle(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	fail := func(err error) error {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[any](err)))
	}
	if h.service == nil {
		return fail(derrors.New(derrors.CodeUnavailable, "Node DD is unavailable"))
	}
	if r.URL.RawQuery != "" {
		return fail(derrors.New(derrors.CodeInvalid, "Node DD does not accept query inputs"))
	}
	var raw json.RawMessage
	if err := common.DecodeJSON(r, &raw); err != nil {
		return fail(err)
	}
	var task contracttask.Task
	var err error
	if h.action == "resume" {
		options, decodeErr := dd.ParseResumeOptions(raw)
		if decodeErr != nil {
			return fail(decodeErr)
		}
		task, err = h.service.ResumeDDTask(r.Context(), r.PathValue("id"), options)
	} else {
		options, decodeErr := dd.ParseOptions(raw)
		if decodeErr != nil {
			return fail(decodeErr)
		}
		task, err = h.service.StartDD(r.Context(), r.PathValue("id"), options)
	}
	if err != nil {
		return fail(err)
	}
	return common.WriteAPIResultContext(acceptedWriter{w}, r.Context(), result.Ok(task))
}
