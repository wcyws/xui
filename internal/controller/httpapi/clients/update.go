package clients

import (
	"context"
	"encoding/json"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

// ClientUpdater is the single atomic update service consumed by PATCH.
type ClientUpdater interface {
	UpdateClient(context.Context, string, domainclients.ClientPatch) (domainclients.ClientUpdate, error)
}

// UpdateClientRequest decodes exact keys, presence, types and null without aliases.
type UpdateClientRequest struct {
	patch  domainclients.ClientPatch
	fields map[string]json.RawMessage
}

func (p *UpdateClientRequest) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &p.fields); err != nil {
		return err
	}
	for key, raw := range p.fields {
		var destination **string
		switch key {
		case "name":
			destination = &p.patch.Name
		case "email":
			destination = &p.patch.Email
		case "vless_uuid":
			destination = &p.patch.VLESSUUID
		case "hy2_auth":
			destination = &p.patch.HY2Auth
		default:
			continue
		}
		if err := json.Unmarshal(raw, destination); err != nil {
			return err
		}
	}
	return nil
}

type UpdateHandler struct{ updater ClientUpdater }

func NewUpdateHandler(updater ClientUpdater) *UpdateHandler { return &UpdateHandler{updater: updater} }
func (h *UpdateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleUpdateClient(w, r)
}

func (h *UpdateHandler) HandleUpdateClient(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	failure := func(err error) error {
		return joinErrors(err, common.WriteAPIResultContext(w, ctx, result.Err[clientUpdateResponse](err)))
	}
	var request UpdateClientRequest
	if err := common.DecodeJSON(r, &request); err != nil {
		return failure(err)
	}
	if len(request.fields) == 0 {
		return failure(derrors.New(derrors.CodeInvalid, "client update requires an identity field"))
	}
	for key, raw := range request.fields {
		switch key {
		case "name", "email", "vless_uuid", "hy2_auth":
		default:
			return failure(derrors.New(derrors.CodeInvalid, "client update allows only name, email, vless_uuid and hy2_auth"))
		}
		if string(raw) == "null" {
			return failure(derrors.New(derrors.CodeInvalid, "client identity fields must not be null"))
		}
	}
	if h == nil || h.updater == nil {
		return failure(derrors.New(derrors.CodeUnavailable, "client updater is unavailable"))
	}
	saved, err := h.updater.UpdateClient(ctx, r.PathValue("id"), request.patch)
	if err != nil {
		return failure(err)
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(clientUpdateResponse{Client: clientResponseFromDomain(saved.Client), AffectedNodeIDs: saved.AffectedNodeIDs}))
}

type clientUpdateResponse struct {
	Client          clientResponse `json:"client"`
	AffectedNodeIDs []string       `json:"affected_node_ids"`
}
