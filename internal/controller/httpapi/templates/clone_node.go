package templates

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	"github.com/wcyws/xui/internal/controller/templates"
)

type NodeCloner interface {
	CloneNode(context.Context, string, templates.CloneNodeInput) (templates.CloneNodeResult, error)
}
type CloneNodeHandler struct{ cloner NodeCloner }

func NewCloneNodeHandler(cloner NodeCloner) *CloneNodeHandler { return &CloneNodeHandler{cloner} }

type CloneNodeRequest struct {
	Alias      *string `json:"alias"`
	Host       *string `json:"host"`
	Port       *int    `json:"port"`
	Credential *string `json:"credential"`
	APIAddress *string `json:"api_address"`
	fields     map[string]json.RawMessage
}

func (p *CloneNodeRequest) UnmarshalJSON(data []byte) error {
	type wire CloneNodeRequest
	if err := json.Unmarshal(data, &p.fields); err != nil {
		return err
	}
	return json.Unmarshal(data, (*wire)(p))
}
func (h *CloneNodeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleCloneNode(w, r)
}
func (h *CloneNodeHandler) HandleCloneNode(w http.ResponseWriter, r *http.Request) error {
	fail := func(err error) error {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[templates.CloneNodeResult](err)))
	}
	var request CloneNodeRequest
	if err := common.DecodeJSON(r, &request); err != nil {
		return fail(err)
	}
	for k := range request.fields {
		switch k {
		case "alias", "host", "port", "credential", "api_address":
		default:
			return fail(derrors.Invalid("node clone body contains an unknown field", "HandleCloneNode"))
		}
	}
	if request.Alias == nil || request.Host == nil || request.Port == nil || request.Credential == nil || request.APIAddress == nil {
		return fail(derrors.Invalid("all five node clone fields are required and must not be null", "HandleCloneNode"))
	}
	if h == nil || h.cloner == nil {
		return fail(derrors.Unavailable("node clone is unavailable", "HandleCloneNode"))
	}
	created, err := h.cloner.CloneNode(r.Context(), r.PathValue("id"), templates.CloneNodeInput{Alias: *request.Alias, Host: *request.Host, Port: *request.Port, Credential: *request.Credential, APIAddress: *request.APIAddress})
	if err != nil {
		return fail(err)
	}
	return common.WriteAPIResultContext(w, r.Context(), result.Ok(created))
}
