package templates

import (
	"context"
	"encoding/json"
	"errors"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domain "github.com/wcyws/xui/internal/controller/templates"
	"net/http"
)

type TemplateService interface {
	CreateTemplate(context.Context, domain.TemplateInput) (domain.TemplateView, error)
	UpdateTemplate(context.Context, string, domain.TemplateInput) (domain.TemplateView, error)
	DeleteTemplate(context.Context, string) (domain.DeleteReport, error)
	ListTemplates(context.Context) ([]domain.TemplateView, error)
	GetTemplate(context.Context, string) (domain.TemplateView, error)
	InstantiateTemplate(context.Context, string, domain.InstantiateInput) (domain.InstantiateResult, error)
}
type Handler struct{ service TemplateService }

func NewHandler(service TemplateService) *Handler { return &Handler{service} }

type templateRequest struct {
	Type             *string `json:"type"`
	Name             *string `json:"name"`
	SourceNodeID     *string `json:"source_node_id"`
	SourceOutboundID *string `json:"source_outbound_id"`
	fields           map[string]json.RawMessage
}

func (p *templateRequest) UnmarshalJSON(b []byte) error {
	type wire templateRequest
	if err := json.Unmarshal(b, &p.fields); err != nil {
		return err
	}
	return json.Unmarshal(b, (*wire)(p))
}

type instantiateRequest struct {
	TargetNodeID          *string `json:"target_node_id"`
	Tag                   *string `json:"tag"`
	DependencyOutboundID  *string `json:"dependency_outbound_id"`
	DialerProxyOutboundID *string `json:"dialer_proxy_outbound_id"`
	fields                map[string]json.RawMessage
}

func (p *instantiateRequest) UnmarshalJSON(b []byte) error {
	type wire instantiateRequest
	if err := json.Unmarshal(b, &p.fields); err != nil {
		return err
	}
	return json.Unmarshal(b, (*wire)(p))
}
func invalidRequest() error {
	return derrors.New(derrors.CodeInvalid, "all four template fields are required and must not be null; unknown fields are not accepted")
}
func write[T any](w http.ResponseWriter, r *http.Request, v T, err error) error {
	if err != nil {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[T](err)))
	}
	return common.WriteAPIResultContext(w, r.Context(), result.Ok(v))
}
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) { _ = h.Handle(w, r) }
func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) error {
	if r.Method == http.MethodPost && r.PathValue("id") != "" {
		var request instantiateRequest
		if err := common.DecodeJSON(r, &request); err != nil {
			return write(w, r, domain.InstantiateResult{}, err)
		}
		for k := range request.fields {
			switch k {
			case "target_node_id", "tag", "dependency_outbound_id", "dialer_proxy_outbound_id":
			default:
				return write(w, r, domain.InstantiateResult{}, invalidRequest())
			}
		}
		if request.TargetNodeID == nil || request.Tag == nil || request.DependencyOutboundID == nil || request.DialerProxyOutboundID == nil {
			return write(w, r, domain.InstantiateResult{}, invalidRequest())
		}
		if h == nil || h.service == nil {
			return write(w, r, domain.InstantiateResult{}, derrors.New(derrors.CodeUnavailable, "templates are unavailable"))
		}
		v, err := h.service.InstantiateTemplate(r.Context(), r.PathValue("id"), domain.InstantiateInput{*request.TargetNodeID, *request.Tag, *request.DependencyOutboundID, *request.DialerProxyOutboundID})
		return write(w, r, v, err)
	}
	if r.Method == http.MethodPost || r.Method == http.MethodPatch {
		var request templateRequest
		if err := common.DecodeJSON(r, &request); err != nil {
			return write(w, r, domain.TemplateView{}, err)
		}
		for k := range request.fields {
			switch k {
			case "type", "name", "source_node_id", "source_outbound_id":
			default:
				return write(w, r, domain.TemplateView{}, invalidRequest())
			}
		}
		if request.Type == nil || request.Name == nil || request.SourceNodeID == nil || request.SourceOutboundID == nil {
			return write(w, r, domain.TemplateView{}, invalidRequest())
		}
		if h == nil || h.service == nil {
			return write(w, r, domain.TemplateView{}, derrors.New(derrors.CodeUnavailable, "templates are unavailable"))
		}
		input := domain.TemplateInput{*request.Type, *request.Name, *request.SourceNodeID, *request.SourceOutboundID}
		var v domain.TemplateView
		var err error
		if r.Method == http.MethodPost {
			v, err = h.service.CreateTemplate(r.Context(), input)
		} else {
			v, err = h.service.UpdateTemplate(r.Context(), r.PathValue("id"), input)
		}
		return write(w, r, v, err)
	}
	if h == nil || h.service == nil {
		return write(w, r, domain.TemplateView{}, derrors.New(derrors.CodeUnavailable, "templates are unavailable"))
	}
	switch r.Method {
	case http.MethodDelete:
		v, err := h.service.DeleteTemplate(r.Context(), r.PathValue("id"))
		return write(w, r, v, err)
	case http.MethodGet:
		if id := r.PathValue("id"); id != "" {
			v, err := h.service.GetTemplate(r.Context(), id)
			return write(w, r, v, err)
		}
		v, err := h.service.ListTemplates(r.Context())
		return write(w, r, v, err)
	}
	return write(w, r, domain.TemplateView{}, derrors.New(derrors.CodeInvalid, "template method is invalid"))
}
