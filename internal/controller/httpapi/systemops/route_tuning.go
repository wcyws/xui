package systemops

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domain "github.com/wcyws/xui/internal/controller/systemops"
)

type RouteTuner interface {
	PreviewRouteTuning(context.Context, domain.RouteTuningInput) (domain.RouteTuningPlan, error)
	ApplyRouteTuning(context.Context, string, domain.RouteTuningApplyRequest) (contracttask.Task, error)
	PreviewRouteRestore(context.Context, string, string) (domain.RouteTuningRestorePlan, error)
	RestoreRouteTuning(context.Context, string, string, string) (contracttask.Task, error)
}

func NewRouteTuningPreviewHandler(service RouteTuner) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		plan, err := readRouteInput(r)
		if err == nil {
			if routeTunerUnavailable(service) {
				err = derrors.New(derrors.CodeUnavailable, "route tuning is unavailable")
			} else {
				value, previewErr := service.PreviewRouteTuning(r.Context(), plan)
				_ = writeRouteResult(w, r, value, previewErr)
				return
			}
		}
		_ = writeRouteResult(w, r, domain.RouteTuningPlan{}, err)
	})
}

func NewRouteTuningApplyHandler(service RouteTuner) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var request domain.RouteTuningApplyRequest
		fields, err := readRouteObject(r, "input", "preview_id")
		if err == nil {
			request.Input, err = decodeRouteInput(fields["input"])
		}
		if err == nil {
			request.PreviewID, err = routePreviewID(fields["preview_id"])
		}
		var task contracttask.Task
		if err == nil {
			if routeTunerUnavailable(service) {
				err = derrors.New(derrors.CodeUnavailable, "route tuning is unavailable")
			} else {
				task, err = service.ApplyRouteTuning(r.Context(), r.PathValue("id"), request)
			}
		}
		writeRouteTask(w, r, task, err)
	})
}

func NewRouteTuningRestorePreviewHandler(service RouteTuner) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var plan domain.RouteTuningRestorePlan
		var err error
		switch {
		case r.ContentLength != 0 || len(r.TransferEncoding) != 0 || r.URL.RawQuery != "" || r.URL.ForceQuery:
			err = derrors.New(derrors.CodeInvalid, "restore preview requires no body or query")
		case routeTunerUnavailable(service):
			err = derrors.New(derrors.CodeUnavailable, "route tuning is unavailable")
		default:
			plan, err = service.PreviewRouteRestore(r.Context(), r.PathValue("id"), r.PathValue("taskID"))
		}
		_ = writeRouteResult(w, r, plan, err)
	})
}

func NewRouteTuningRestoreHandler(service RouteTuner) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var previewID string
		fields, err := readRouteObject(r, "preview_id")
		if err == nil {
			previewID, err = routePreviewID(fields["preview_id"])
		}
		var task contracttask.Task
		if err == nil {
			if routeTunerUnavailable(service) {
				err = derrors.New(derrors.CodeUnavailable, "route tuning is unavailable")
			} else {
				task, err = service.RestoreRouteTuning(r.Context(), r.PathValue("id"), r.PathValue("taskID"), previewID)
			}
		}
		writeRouteTask(w, r, task, err)
	})
}

func readRouteObject(r *http.Request, keys ...string) (map[string]json.RawMessage, error) {
	var raw json.RawMessage
	if err := common.DecodeJSON(r, &raw); err != nil {
		return nil, err
	}
	return exactRouteObject(raw, keys...)
}

func routePreviewID(raw json.RawMessage) (string, error) {
	var id string
	if json.Unmarshal(raw, &id) != nil || len(id) != 64 {
		return "", derrors.New(derrors.CodeInvalid, "requires the current preview_id")
	}
	return id, nil
}

func writeRouteTask(w http.ResponseWriter, r *http.Request, task contracttask.Task, err error) {
	if err == nil {
		w = aptAcceptedWriter{w}
	}
	_ = writeRouteResult(w, r, task, err)
}

func routeTunerUnavailable(service RouteTuner) bool {
	return service == nil || reflect.ValueOf(service).Kind() == reflect.Pointer && reflect.ValueOf(service).IsNil()
}

func writeRouteResult[T any](w http.ResponseWriter, r *http.Request, value T, err error) error {
	if err != nil {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[T](err)))
	}
	return common.WriteAPIResultContext(w, r.Context(), result.Ok(value))
}

func readRouteInput(r *http.Request) (domain.RouteTuningInput, error) {
	var raw json.RawMessage
	if err := common.DecodeJSON(r, &raw); err != nil {
		return domain.RouteTuningInput{}, err
	}
	return decodeRouteInput(raw)
}

func decodeRouteInput(raw json.RawMessage) (domain.RouteTuningInput, error) {
	var input domain.RouteTuningInput
	keys := []string{"mode", "client_mbps", "client_window", "first_hop", "server"}
	var mode string
	if fields, err := routeObject(raw); err == nil {
		_ = json.Unmarshal(fields["mode"], &mode)
	}
	if mode == "proxy" || mode == "dnat" {
		keys = append(keys, "second_hop", "relay")
	}
	fields, err := exactRouteObject(raw, keys...)
	if err != nil {
		return input, err
	}
	windowKeys := []string{"kind"}
	if window, err := routeObject(fields["client_window"]); err == nil {
		var kind string
		if json.Unmarshal(window["kind"], &kind) == nil && kind == "exact" {
			windowKeys = append(windowKeys, "bytes")
		}
	}
	if _, err := exactRouteObject(fields["client_window"], windowKeys...); err != nil {
		return input, err
	}
	for _, name := range []string{"first_hop", "second_hop"} {
		if value, exists := fields[name]; exists {
			if _, err := exactRouteObject(value, "rtt_ms", "loss_percent"); err != nil {
				return input, err
			}
		}
	}
	for _, name := range []string{"server", "relay"} {
		if value, exists := fields[name]; exists {
			if _, err := exactRouteObject(value, "node_id", "port_mbps", "memory_mib", "congestion"); err != nil {
				return input, err
			}
		}
	}
	if err := json.Unmarshal(raw, &input); err != nil {
		return input, derrors.New(derrors.CodeInvalid, "invalid route tuning input types")
	}
	return input, nil
}

func exactRouteObject(raw json.RawMessage, keys ...string) (map[string]json.RawMessage, error) {
	values, err := routeObject(raw)
	if err != nil {
		return nil, err
	}
	if len(values) != len(keys) {
		return nil, derrors.New(derrors.CodeInvalid, "route tuning input contains missing or unexpected fields")
	}
	for _, key := range keys {
		if _, present := values[key]; !present {
			return nil, derrors.New(derrors.CodeInvalid, fmt.Sprintf("route tuning input requires %s", key))
		}
	}
	return values, nil
}

func routeObject(raw json.RawMessage) (map[string]json.RawMessage, error) {
	invalid := derrors.New(derrors.CodeInvalid, "route tuning requires an object with unique, non-null fields")
	d := json.NewDecoder(bytes.NewReader(raw))
	token, err := d.Token()
	if err != nil || token != json.Delim('{') {
		return nil, invalid
	}
	fields := make(map[string]json.RawMessage)
	for d.More() {
		token, err := d.Token()
		key, ok := token.(string)
		if err != nil || !ok {
			return nil, invalid
		}
		if _, exists := fields[key]; exists {
			return nil, invalid
		}
		var value json.RawMessage
		if err := d.Decode(&value); err != nil || bytes.Equal(value, []byte("null")) {
			return nil, invalid
		}
		fields[key] = value
	}
	return fields, nil
}
