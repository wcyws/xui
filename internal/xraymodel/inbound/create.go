package inbound

import (
	"encoding/json"
	"maps"
	"slices"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

// InboundConfig is a pure configuration value; membership belongs to the caller.
type InboundConfig struct {
	ID                string                   `json:"id"`
	Tag               string                   `json:"tag"`
	Protocol          ir.ProtocolKind          `json:"protocol"`
	Listen            string                   `json:"listen,omitempty"`
	Port              int                      `json:"port"`
	AdvertisedAddress string                   `json:"advertised_address,omitempty"`
	ProfileRefs       []ir.ProfileRef          `json:"profile_refs,omitempty"`
	DefaultOutboundID string                   `json:"default_outbound_id,omitempty"`
	TrafficPolicyRef  string                   `json:"traffic_policy_ref,omitempty"`
	ProtocolConfig    json.RawMessage          `json:"protocol_config,omitempty"`
	UIOnlyFields      map[string]string        `json:"ui_only_fields,omitempty"`
	Transport         transport.Config         `json:"transport"`
	Security          security.SecurityConfig  `json:"security"`
	Sockopt           advanced.SockoptConfig   `json:"sockopt"`
	FinalMask         advanced.FinalMaskConfig `json:"final_mask"`
	XMUX              advanced.XMUXConfig      `json:"xmux"`
}

// CreateInput identifies the independent target value and its explicit overrides.
type CreateInput struct {
	Source            InboundConfig
	ID                string
	Tag               string
	Port              int
	DefaultOutboundID string
}

// CreateInbound detaches all mutable configuration and overrides only target identity/routing.
func CreateInbound(nodeID string, input CreateInput) (InboundConfig, error) {
	if nodeID == "" || input.ID == "" || input.Port < 1 || input.Port > 65535 || (input.Source.Protocol != ir.ProtocolVLESS && input.Source.Protocol != ir.ProtocolHysteria2) {
		return InboundConfig{}, derrors.New(derrors.CodeInvalid, "inbound copy input is invalid")
	}
	c := input.Source
	c.ID, c.Tag, c.Port, c.DefaultOutboundID = input.ID, input.Tag, input.Port, input.DefaultOutboundID
	if c.Tag == "" {
		c.Tag = input.ID
	}
	c.ProfileRefs = slices.Clone(c.ProfileRefs)
	c.ProtocolConfig = slices.Clone(c.ProtocolConfig)
	c.UIOnlyFields = maps.Clone(c.UIOnlyFields)
	t := c.Transport
	if t.Raw != nil {
		v := transport.CloneRawSettings(*t.Raw)
		t.Raw = &v
	}
	if t.XHTTP != nil {
		v := transport.CloneXHTTPSettings(*t.XHTTP)
		if t.XHTTP.Headers != nil {
			headers := maps.Clone(*t.XHTTP.Headers)
			v.Headers = &headers
		}
		t.XHTTP = &v
	}
	if t.WS != nil {
		v := *t.WS
		v.Headers = maps.Clone(v.Headers)
		t.WS = &v
	}
	if t.GRPC != nil {
		v := *t.GRPC
		t.GRPC = &v
	}
	if t.Hysteria != nil {
		v := transport.CloneHysteriaSettings(*t.Hysteria)
		t.Hysteria = &v
	}
	c.Transport = t
	if c.Security.TLS != nil {
		v := *c.Security.TLS
		v.ALPN = slices.Clone(v.ALPN)
		v.CurvePreferences = slices.Clone(v.CurvePreferences)
		v.Certificates = slices.Clone(v.Certificates)
		c.Security.TLS = &v
	}
	if c.Security.Reality != nil {
		v := *c.Security.Reality
		v.ServerNames = slices.Clone(v.ServerNames)
		v.ShortIDs = slices.Clone(v.ShortIDs)
		c.Security.Reality = &v
	}
	c.Sockopt = cloneInboundSockopt(c.Sockopt)
	c.Sockopt.TCPFastOpen = cloneCopyJSONValue(c.Sockopt.TCPFastOpen)
	c.FinalMask = cloneInboundFinalMask(c.FinalMask)
	return c, nil
}

// TCPFastOpen is an existing JSON-valued carrier. Preserve even saved values
// that the later compiler may reject; Copy is not a protocol validator.
func cloneCopyJSONValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		c := maps.Clone(v)
		for k, x := range v {
			c[k] = cloneCopyJSONValue(x)
		}
		return c
	case []any:
		c := slices.Clone(v)
		for i, x := range v {
			c[i] = cloneCopyJSONValue(x)
		}
		return c
	default:
		return value
	}
}
