package clients

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type NodeClientBindingUpdater interface {
	UpdateNodeClientBinding(context.Context, string, string, domainclients.NodeClientBindingPatch) (domainclients.NodeClientBinding, error)
}

type PatchBindingRequest struct {
	InboundIDs *[]string `json:"inbound_ids"`
	Enabled    *bool     `json:"enabled"`
	fields     map[string]json.RawMessage
}

func (p *PatchBindingRequest) UnmarshalJSON(data []byte) error {
	type wire PatchBindingRequest
	if err := json.Unmarshal(data, &p.fields); err != nil {
		return err
	}
	return json.Unmarshal(data, (*wire)(p))
}

type PatchBindingHandler struct{ updater NodeClientBindingUpdater }

func NewPatchBindingHandler(updater NodeClientBindingUpdater) *PatchBindingHandler {
	return &PatchBindingHandler{updater: updater}
}

func (h *PatchBindingHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandlePatchNodeClient(w, r)
}

func (h *PatchBindingHandler) HandlePatchNodeClient(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	requestID := common.RequestIDFrom(ctx, "")
	failure := func(err error) error {
		code, _ := derrors.CodeOf(err)
		slog.DebugContext(ctx, "API_NODE_CLIENT_PATCH", "request_id", requestID, "node_id", r.PathValue("node"), "client_id", r.PathValue("client"), "phase", "failed", "code", code)
		return joinErrors(err, common.WriteAPIResultContext(w, ctx, result.Err[bindingResponse](err)))
	}
	var request PatchBindingRequest
	if err := common.DecodeJSON(r, &request); err != nil {
		return failure(err)
	}
	if len(request.fields) == 0 {
		return failure(derrors.New(derrors.CodeInvalid, "binding update requires inbound_ids or enabled"))
	}
	for key, raw := range request.fields {
		if (key != "inbound_ids" && key != "enabled") || string(raw) == "null" {
			return failure(derrors.New(derrors.CodeInvalid, "binding update allows only non-null inbound_ids and enabled"))
		}
	}
	if h == nil || h.updater == nil {
		return failure(derrors.New(derrors.CodeUnavailable, "binding updater is unavailable"))
	}
	saved, err := h.updater.UpdateNodeClientBinding(ctx, r.PathValue("node"), r.PathValue("client"), domainclients.NodeClientBindingPatch{InboundIDs: request.InboundIDs, Enabled: request.Enabled})
	if err != nil {
		return failure(err)
	}
	slog.DebugContext(ctx, "API_NODE_CLIENT_PATCH", "request_id", requestID, "node_id", saved.NodeID, "client_id", saved.ClientID, "phase", "saved")
	return common.WriteAPIResultContext(w, ctx, result.Ok(bindingResponse{NodeID: saved.NodeID, ClientID: saved.ClientID, InboundIDs: saved.InboundIDs, Enabled: saved.Enabled, CreatedAt: saved.CreatedAt, UpdatedAt: saved.UpdatedAt}))
}
