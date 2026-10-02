package clients

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

// ClientAssigner consumes only the independent complete-binding service.
type ClientAssigner interface {
	AssignClientToNode(context.Context, domainclients.NodeClientBinding) (domainclients.NodeClientBinding, error)
}

// AssignClientRequest records presence without defaulting Enabled or the list.
type AssignClientRequest struct {
	NodeID     *string   `json:"node_id"`
	InboundIDs *[]string `json:"inbound_ids"`
	Enabled    *bool     `json:"enabled"`
	fields     map[string]json.RawMessage
}

func (p *AssignClientRequest) UnmarshalJSON(data []byte) error {
	type wire AssignClientRequest
	if err := json.Unmarshal(data, &p.fields); err != nil {
		return err
	}
	return json.Unmarshal(data, (*wire)(p))
}

type AssignHandler struct{ assigner ClientAssigner }

func NewAssignHandler(assigner ClientAssigner) *AssignHandler {
	return &AssignHandler{assigner: assigner}
}

func (h *AssignHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleAssignClient(w, r)
}

func (h *AssignHandler) HandleAssignClient(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	writeFailure := func(err error) error {
		return joinErrors(err, common.WriteAPIResultContext(w, ctx, result.Err[bindingResponse](err)))
	}
	var request AssignClientRequest
	if err := common.DecodeJSON(r, &request); err != nil {
		return writeFailure(err)
	}
	for key := range request.fields {
		if key != "node_id" && key != "inbound_ids" && key != "enabled" {
			return writeFailure(derrors.New(derrors.CodeInvalid, "binding body allows only node_id, inbound_ids and enabled"))
		}
	}
	if request.NodeID == nil || request.InboundIDs == nil || request.Enabled == nil {
		return writeFailure(derrors.New(derrors.CodeInvalid, "node_id, inbound_ids and enabled are required and must not be null"))
	}
	persisted, err := h.assigner.AssignClientToNode(ctx, domainclients.NodeClientBinding{
		NodeID: *request.NodeID, ClientID: r.PathValue("id"), InboundIDs: *request.InboundIDs, Enabled: *request.Enabled,
	})
	if err != nil {
		return writeFailure(err)
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(bindingResponse{
		NodeID: persisted.NodeID, ClientID: persisted.ClientID, InboundIDs: persisted.InboundIDs,
		Enabled: persisted.Enabled, CreatedAt: persisted.CreatedAt, UpdatedAt: persisted.UpdatedAt,
	}))
}

type bindingResponse struct {
	NodeID     string    `json:"node_id"`
	ClientID   string    `json:"client_id"`
	InboundIDs []string  `json:"inbound_ids"`
	Enabled    bool      `json:"enabled"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
