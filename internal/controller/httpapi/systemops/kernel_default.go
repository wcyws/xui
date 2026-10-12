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

type KernelDefaultReader interface {
	GetKernelDefault(context.Context, string) (domain.KernelDefaultState, error)
}

type KernelDefaultSetter interface {
	SetDefaultKernel(context.Context, string, domain.KernelDefaultSelection) (contracttask.Task, error)
}

type KernelDefaultHandler struct {
	reader KernelDefaultReader
	setter KernelDefaultSetter
}

func NewKernelDefaultHandler(reader KernelDefaultReader, setter KernelDefaultSetter) *KernelDefaultHandler {
	return &KernelDefaultHandler{reader, setter}
}

func (h *KernelDefaultHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleKernelDefault(w, r)
}

func (h *KernelDefaultHandler) HandleKernelDefault(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	var err error
	if r.URL.RawQuery != "" || r.Method == http.MethodGet && (r.ContentLength != 0 || len(r.TransferEncoding) != 0) {
		err = derrors.New(derrors.CodeInvalid, "kernel default request must have no query or GET body")
	}
	if r.Method == http.MethodGet {
		var state domain.KernelDefaultState
		if err == nil {
			if h == nil || kernelDefaultNil(h.reader) {
				err = derrors.New(derrors.CodeUnavailable, "kernel default reader is unavailable")
			} else {
				state, err = h.reader.GetKernelDefault(r.Context(), r.PathValue("id"))
			}
		}
		if err != nil {
			return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[domain.KernelDefaultState](err)))
		}
		return common.WriteAPIResultContext(w, r.Context(), result.Ok(state))
	}
	var selection kernelDefaultRequest
	if err == nil {
		err = common.DecodeJSON(r, &selection)
	}
	var task contracttask.Task
	if err == nil {
		if h == nil || kernelDefaultNil(h.setter) {
			err = derrors.New(derrors.CodeUnavailable, "kernel default setter is unavailable")
		} else {
			task, err = h.setter.SetDefaultKernel(r.Context(), r.PathValue("id"), domain.KernelDefaultSelection(selection))
		}
	}
	if err != nil {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err)))
	}
	return common.WriteAPIResultContext(aptAcceptedWriter{w}, r.Context(), result.Ok(task))
}

// Decode individual fields so duplicate names cannot silently replace the
// originally confirmed selection.
type kernelDefaultRequest domain.KernelDefaultSelection

func (s *kernelDefaultRequest) UnmarshalJSON(raw []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	token, err := decoder.Token()
	if err != nil || token != json.Delim('{') {
		return errors.New("kernel default selection requires an object")
	}
	seen := map[string]bool{}
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		key, ok := token.(string)
		if !ok || seen[key] || key != "entry_id" && key != "snapshot" {
			return errors.New("kernel default selection has an unknown or duplicate field")
		}
		seen[key] = true
		var value *string
		if err := decoder.Decode(&value); err != nil || value == nil {
			return errors.New("kernel default selection fields must be non-null strings")
		}
		if key == "entry_id" {
			s.EntryID = *value
		} else {
			s.Snapshot = *value
		}
	}
	if _, err := decoder.Token(); err != nil {
		return err
	}
	if len(seen) != 2 {
		return errors.New("kernel default selection requires entry_id and snapshot")
	}
	return nil
}

func kernelDefaultNil(value any) bool {
	return value == nil || reflect.ValueOf(value).Kind() == reflect.Pointer && reflect.ValueOf(value).IsNil()
}
