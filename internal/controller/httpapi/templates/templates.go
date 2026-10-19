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

// Decode the key set before typed values so unknown fields keep their domain error.
type templateRequest struct {
	Input   domain.TemplateInput
	Invalid bool
}

func (p *templateRequest) UnmarshalJSON(b []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(b, &fields); err != nil {
		return err
	}
	var kind *string
	var kindErr error
	if raw, ok := fields["type"]; ok {
		kindErr = json.Unmarshal(raw, &kind)
	}
	sourceKey := "source_outbound_id"
	if kind != nil && *kind == "inbound" {
		sourceKey = "source_inbound_id"
	}
	for k := range fields {
		if k != "type" && k != "name" && k != "source_node_id" && k != sourceKey || (kind != nil && *kind == "node" && k == sourceKey) {
			p.Invalid = true
			return nil
		}
	}
	if kindErr != nil {
		return kindErr
	}
	var wire struct {
		Type     *string `json:"type"`
		Name     *string `json:"name"`
		Node     *string `json:"source_node_id"`
		Outbound *string `json:"source_outbound_id"`
		Inbound  *string `json:"source_inbound_id"`
	}
	if err := json.Unmarshal(b, &wire); err != nil {
		return err
	}
	source := wire.Outbound
	if kind != nil && *kind == "inbound" {
		source = wire.Inbound
	}
	if wire.Type == nil || wire.Name == nil || wire.Node == nil || (source == nil && (kind == nil || *kind != "node")) {
		p.Invalid = true
		return nil
	}
	p.Input = domain.TemplateInput{Type: *wire.Type, Name: *wire.Name, SourceNodeID: *wire.Node}
	if *wire.Type == "node" {
		return nil
	}
	if *wire.Type == "inbound" {
		p.Input.SourceInboundID = *source
	} else {
		p.Input.SourceOutboundID = *source
	}
	return nil
}

type instantiateRequest struct {
	Input   domain.InstantiateInput
	Invalid bool
}

func (p *instantiateRequest) UnmarshalJSON(b []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(b, &fields); err != nil {
		return err
	}
	var kind *string
	if raw, ok := fields["type"]; ok {
		if err := json.Unmarshal(raw, &kind); err != nil {
			p.Invalid = true
			return nil
		}
	}
	node := kind != nil && *kind == "node"
	inbound := kind != nil && *kind == "inbound"
	for k := range fields {
		allowed := k == "target_node_id" || k == "tag" || k == "dialer_proxy_outbound_id" || (!inbound && (k == "dependency_outbound_id" || k == "download_dialer_proxy_outbound_id")) || (inbound && (k == "type" || k == "port" || k == "default_outbound_id"))
		if node {
			allowed = k == "type" || k == "target_node_id" || k == "api_address" || k == "replace_document"
		}
		if !allowed {
			p.Invalid = true
			return nil
		}
	}
	var wire struct {
		APIAddress *string `json:"api_address"`
		Type       *string `json:"type"`
		Node       *string `json:"target_node_id"`
		Tag        *string `json:"tag"`
		Dependency *string `json:"dependency_outbound_id"`
		Dialer     *string `json:"dialer_proxy_outbound_id"`
		Download   *string `json:"download_dialer_proxy_outbound_id"`
		Default    *string `json:"default_outbound_id"`
		Port       *int    `json:"port"`
		Replace    *bool   `json:"replace_document"`
	}
	if err := json.Unmarshal(b, &wire); err != nil {
		return err
	}
	if node {
		_, replacePresent := fields["replace_document"]
		if wire.Node == nil || wire.APIAddress == nil || (replacePresent && (wire.Replace == nil || !*wire.Replace)) {
			p.Invalid = true
			return nil
		}
		p.Input = domain.InstantiateInput{Type: "node", TargetNodeID: *wire.Node, APIAddress: *wire.APIAddress}
		p.Input.ReplaceDocument = replacePresent
		return nil
	}
	if wire.Node == nil || wire.Tag == nil || wire.Dialer == nil || (inbound && (wire.Port == nil || wire.Default == nil)) || (!inbound && wire.Dependency == nil) {
		p.Invalid = true
		return nil
	}
	p.Input = domain.InstantiateInput{TargetNodeID: *wire.Node, Tag: *wire.Tag, DialerProxyOutboundID: *wire.Dialer}
	if inbound {
		p.Input.Type = "inbound"
		p.Input.Port = *wire.Port
		p.Input.DefaultOutboundID = *wire.Default
	} else {
		p.Input.DependencyOutboundID = *wire.Dependency
		if _, present := fields["download_dialer_proxy_outbound_id"]; present {
			if wire.Download == nil {
				p.Invalid = true
				return nil
			}
			p.Input.DownloadDialerProxyOutboundID = *wire.Download
		}
	}
	return nil
}
func invalidRequest() error {
	return derrors.New(derrors.CodeInvalid, "template fields must match the selected type and be present and non-null")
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
		if request.Invalid {
			return write(w, r, domain.InstantiateResult{}, invalidRequest())
		}
		if h == nil || h.service == nil {
			return write(w, r, domain.InstantiateResult{}, derrors.New(derrors.CodeUnavailable, "templates are unavailable"))
		}
		v, err := h.service.InstantiateTemplate(r.Context(), r.PathValue("id"), request.Input)
		return write(w, r, v, err)
	}
	if r.Method == http.MethodPost || r.Method == http.MethodPatch {
		var request templateRequest
		if err := common.DecodeJSON(r, &request); err != nil {
			return write(w, r, domain.TemplateView{}, err)
		}
		if request.Invalid {
			return write(w, r, domain.TemplateView{}, invalidRequest())
		}
		if h == nil || h.service == nil {
			return write(w, r, domain.TemplateView{}, derrors.New(derrors.CodeUnavailable, "templates are unavailable"))
		}
		input := request.Input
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
