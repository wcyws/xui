// Package relay adapts the normal Relay UI to the existing Controller services.
package relay

import (
	"bytes"
	"encoding/json"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	taskhttp "github.com/wcyws/xui/internal/controller/httpapi/tasks"
	"github.com/wcyws/xui/internal/controller/relay"
)

type Handler struct {
	service *relay.Service
	deploy  *relay.Deployer
	action  string
}

func NewHandler(service *relay.Service, deploy *relay.Deployer, action string) *Handler {
	return &Handler{service, deploy, action}
}
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var data any
	var err error
	if h.service == nil || (h.action == "deploy" && h.deploy == nil) {
		err = derrors.New(derrors.CodeUnavailable, "relay service is unavailable")
	} else {
		switch h.action {
		case "list":
			data, err = h.service.ListRelayLinks(r.Context(), relay.RelayFilter{})
		case "create":
			var input relay.CreateInput
			if err = decode(r, &input, "source_node_id", "landing_node_id", "source_inbound_ids", "mode", "landing_address", "landing_listen", "landing_port", "reality_target", "server_name", "fingerprint", "flow"); err == nil {
				data, err = h.service.CreateRelayLink(r.Context(), input)
			}
		case "update":
			var input relay.UpdateInput
			if err = decode(r, &input, "landing_address", "landing_listen", "landing_port", "reality_target", "server_name", "fingerprint", "flow"); err == nil {
				data, err = h.service.UpdateRelayLink(r.Context(), r.PathValue("id"), input)
			}
		case "delete":
			data, err = h.service.DeleteRelayLink(r.Context(), r.PathValue("id"))
		case "deploy":
			var input struct{}
			if err = decode(r, &input); err == nil {
				var accepted []contracttask.Task
				accepted, err = h.deploy.DeployRelayLink(r.Context(), r.PathValue("id"))
				if err == nil {
					values := make([]taskhttp.TaskResponse, 0, len(accepted))
					for _, t := range accepted {
						status := string(t.Status)
						if t.Status == contracttask.StatusSuccess {
							status = "succeeded"
						}
						values = append(values, taskhttp.TaskResponse{ID: t.ID, Kind: t.Kind, NodeID: t.NodeID, Payload: t.Payload, Status: status, Phase: t.Phase, Progress: t.Progress, CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt})
					}
					data = values
				}
			}
		}
	}
	if err != nil {
		_ = common.WriteAPIResultContext(w, r.Context(), result.Err[any](err))
		return
	}
	_ = common.WriteAPIResultContext(w, r.Context(), result.Ok(data))
}
func decode(r *http.Request, target any, allowed ...string) error {
	var raw map[string]json.RawMessage
	if err := common.DecodeJSON(r, &raw); err != nil {
		return err
	}
	if raw == nil {
		return derrors.New(derrors.CodeInvalid, "relay request must be an object")
	}
	known := map[string]bool{}
	for _, key := range allowed {
		known[key] = true
	}
	for key, value := range raw {
		if !known[key] || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return derrors.New(derrors.CodeInvalid, "relay request contains an unknown or null field").WithContext("path", key)
		}
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(encoded, target); err != nil {
		return derrors.New(derrors.CodeInvalid, "relay request field type is invalid").WithWrap(err)
	}
	return nil
}
