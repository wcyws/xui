package templates

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	"github.com/wcyws/xui/internal/controller/templates"
)

type OutboundCopier interface {
	CopyOutbound(context.Context, string, string, string, templates.OutboundCopyInput) (templates.OutboundCopyResult, error)
}
type OutboundCopyHandler struct{ copier OutboundCopier }

func NewOutboundCopyHandler(copier OutboundCopier) *OutboundCopyHandler {
	return &OutboundCopyHandler{copier: copier}
}

type OutboundCopyRequest struct {
	TargetNodeID                  *string `json:"target_node_id"`
	Tag                           *string `json:"tag"`
	DependencyOutboundID          *string `json:"dependency_outbound_id"`
	DialerProxyOutboundID         *string `json:"dialer_proxy_outbound_id"`
	DownloadDialerProxyOutboundID *string `json:"download_dialer_proxy_outbound_id"`
	fields                        map[string]json.RawMessage
}

func (p *OutboundCopyRequest) UnmarshalJSON(data []byte) error {
	type wire OutboundCopyRequest
	if err := json.Unmarshal(data, &p.fields); err != nil {
		return err
	}
	return json.Unmarshal(data, (*wire)(p))
}

type OutboundCopyResponse struct {
	Draft      drafts.Draft `json:"draft"`
	OutboundID string       `json:"outbound_id"`
}

func (h *OutboundCopyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleCopyOutbound(w, r)
}
func (h *OutboundCopyHandler) HandleCopyOutbound(w http.ResponseWriter, r *http.Request) error {
	fail := func(err error) error {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[OutboundCopyResponse](err)))
	}
	var request OutboundCopyRequest
	if err := common.DecodeJSON(r, &request); err != nil {
		return fail(err)
	}
	for k := range request.fields {
		switch k {
		case "target_node_id", "tag", "dependency_outbound_id", "dialer_proxy_outbound_id", "download_dialer_proxy_outbound_id":
		default:
			return fail(derrors.New(derrors.CodeInvalid, "outbound copy body contains an unknown field"))
		}
	}
	if request.TargetNodeID == nil || request.Tag == nil || request.DependencyOutboundID == nil || request.DialerProxyOutboundID == nil {
		return fail(derrors.New(derrors.CodeInvalid, "all four outbound copy fields are required and must not be null"))
	}
	downloadDialerID := ""
	if _, present := request.fields["download_dialer_proxy_outbound_id"]; present {
		if request.DownloadDialerProxyOutboundID == nil {
			return fail(derrors.New(derrors.CodeInvalid, "download dialer copy field must not be null"))
		}
		downloadDialerID = *request.DownloadDialerProxyOutboundID
	}
	if h == nil || h.copier == nil {
		return fail(derrors.New(derrors.CodeUnavailable, "outbound copy is unavailable"))
	}
	copied, err := h.copier.CopyOutbound(r.Context(), r.PathValue("id"), r.PathValue("outbound_id"), *request.TargetNodeID, templates.OutboundCopyInput{Tag: *request.Tag, DependencyOutboundID: *request.DependencyOutboundID, DialerProxyOutboundID: *request.DialerProxyOutboundID, DownloadDialerProxyOutboundID: downloadDialerID})
	if err != nil {
		return fail(err)
	}
	return common.WriteAPIResultContext(w, r.Context(), result.Ok(OutboundCopyResponse{Draft: copied.Draft, OutboundID: copied.OutboundID}))
}
