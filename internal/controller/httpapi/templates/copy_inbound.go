package templates

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	"github.com/wcyws/xui/internal/controller/templates"
)

type InboundCopier interface {
	CopyInbound(context.Context, string, string, string, templates.CopyInput) (templates.CopyResult, error)
}
type CopyHandler struct{ copier InboundCopier }

func NewCopyHandler(copier InboundCopier) *CopyHandler { return &CopyHandler{copier: copier} }

type CopyRequest struct {
	TargetNodeID      *string           `json:"target_node_id"`
	Tag               *string           `json:"tag"`
	Port              *int              `json:"port"`
	DefaultOutboundID *string           `json:"default_outbound_id"`
	BindingDefaults   *map[string]*bool `json:"binding_defaults"`
	fields            map[string]json.RawMessage
}

func (p *CopyRequest) UnmarshalJSON(data []byte) error {
	type wire CopyRequest
	if err := json.Unmarshal(data, &p.fields); err != nil {
		return err
	}
	return json.Unmarshal(data, (*wire)(p))
}

type BindingDTO struct {
	NodeID     string    `json:"node_id"`
	ClientID   string    `json:"client_id"`
	InboundIDs []string  `json:"inbound_ids"`
	Enabled    bool      `json:"enabled"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
type CopyResponse struct {
	Draft     drafts.Draft `json:"draft"`
	InboundID string       `json:"inbound_id"`
	Bindings  []BindingDTO `json:"bindings"`
}

func (h *CopyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleCopyInbound(w, r)
}
func (h *CopyHandler) HandleCopyInbound(w http.ResponseWriter, r *http.Request) error {
	fail := func(err error) error {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[CopyResponse](err)))
	}
	var request CopyRequest
	if err := common.DecodeJSON(r, &request); err != nil {
		return fail(err)
	}
	for k := range request.fields {
		switch k {
		case "target_node_id", "tag", "port", "default_outbound_id", "binding_defaults":
		default:
			return fail(derrors.New(derrors.CodeInvalid, "copy body contains an unknown field"))
		}
	}
	if request.TargetNodeID == nil || request.Tag == nil || request.Port == nil || request.DefaultOutboundID == nil || request.BindingDefaults == nil {
		return fail(derrors.New(derrors.CodeInvalid, "all five copy fields are required and must not be null"))
	}
	defaults := make(map[string]bool, len(*request.BindingDefaults))
	for id, v := range *request.BindingDefaults {
		if v == nil {
			return fail(derrors.New(derrors.CodeInvalid, "binding choices must not be null"))
		}
		defaults[id] = *v
	}
	if h == nil || h.copier == nil {
		return fail(derrors.New(derrors.CodeUnavailable, "inbound copy is unavailable"))
	}
	copied, err := h.copier.CopyInbound(r.Context(), r.PathValue("id"), r.PathValue("inbound_id"), *request.TargetNodeID, templates.CopyInput{Tag: *request.Tag, Port: *request.Port, DefaultOutboundID: *request.DefaultOutboundID, BindingDefaults: defaults})
	if err != nil {
		return fail(err)
	}
	bindings := make([]BindingDTO, 0, len(copied.Bindings))
	for _, b := range copied.Bindings {
		bindings = append(bindings, BindingDTO{NodeID: b.NodeID, ClientID: b.ClientID, InboundIDs: b.InboundIDs, Enabled: b.Enabled, CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt})
	}
	return common.WriteAPIResultContext(w, r.Context(), result.Ok(CopyResponse{Draft: copied.Draft, InboundID: copied.InboundID, Bindings: bindings}))
}
