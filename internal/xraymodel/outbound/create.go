package outbound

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

// OutboundConfig is the complete pure carrier, including inactive typed arms.
type OutboundConfig struct {
	ir.OutboundConfig `json:",inline"`
	Sockopt           advanced.SockoptConfig `json:"sockopt"`
	XMUX              advanced.XMUXConfig    `json:"xmux"`
	Mux               advanced.MuxConfig     `json:"mux"`
	Freedom           FreedomConfig          `json:"freedom"`
	VLESS             VLESSConfig            `json:"vless"`
	Hysteria2         Hysteria2Config        `json:"hysteria2"`
	WireGuard         WireGuardConfig        `json:"wireguard"`
	Socks             SocksConfig            `json:"socks"`
	HTTP              HTTPConfig             `json:"http"`
	Blackhole         BlackholeConfig        `json:"blackhole"`
}

type CreateInput struct {
	Source                                     OutboundConfig
	ID, Tag, DependencyOutboundID, DialerProxy string
	// Nil keeps the saved download reference for existing non-cross-node callers.
	DownloadDialerProxy *string
}

// CreateOutbound copies one value. Collection checks and persistence belong to the caller.
func CreateOutbound(nodeID string, input CreateInput) (OutboundConfig, error) {
	if nodeID == "" || input.ID == "" || input.Tag == "" {
		return OutboundConfig{}, derrors.New(derrors.CodeInvalid, "outbound copy input is invalid")
	}
	switch input.Source.Protocol {
	case ir.ProtocolFreedom, ir.ProtocolBlackhole, ir.ProtocolSocks, ir.ProtocolHTTP, ir.ProtocolHysteria2, ir.ProtocolWireGuard:
	case ir.ProtocolVLESS:
		v := input.Source.VLESS
		matching := false
		switch v.Transport.Kind {
		case transport.KindRaw:
			matching = v.Transport.Raw != nil
		case transport.KindXHTTP:
			matching = v.Transport.XHTTP != nil
		case transport.KindWS:
			matching = v.Transport.WS != nil
		case transport.KindGRPC:
			matching = v.Transport.GRPC != nil
		}
		securityMatching := v.Security.Kind == security.KindNone ||
			(v.Security.Kind == security.KindTLS && v.Security.TLS != nil) ||
			(v.Security.Kind == security.KindReality && v.Security.Reality != nil)
		if v.ServiceUUID != "" || !matching || !securityMatching {
			return OutboundConfig{}, derrors.New(derrors.CodeInvalid, "saved VLESS outbound cannot be copied")
		}
	default:
		return OutboundConfig{}, derrors.New(derrors.CodeInvalid, "saved outbound protocol cannot be copied")
	}
	c := input.Source
	c.ID, c.Tag, c.DependencyOutboundID = input.ID, input.Tag, input.DependencyOutboundID
	c.ProtocolConfig = slices.Clone(c.ProtocolConfig)
	c.UIOnlyFields = maps.Clone(c.UIOnlyFields)
	c.Sockopt = cloneOutboundSockopt(c.Sockopt)
	c.Sockopt.TCPFastOpen = cloneCopyJSONValue(c.Sockopt.TCPFastOpen)
	c.Sockopt.DialerProxy = input.DialerProxy
	if c.Freedom.Fragment != nil {
		f := *c.Freedom.Fragment
		f.Length = cloneFreedomRange(f.Length)
		f.Interval = cloneFreedomRange(f.Interval)
		f.MaxSplit = cloneFreedomRange(f.MaxSplit)
		c.Freedom.Fragment = &f
	}
	c.Freedom.Noises = slices.Clone(c.Freedom.Noises)
	for i := range c.Freedom.Noises {
		c.Freedom.Noises[i].Delay = cloneFreedomRange(c.Freedom.Noises[i].Delay)
	}
	c.Freedom.FinalRules = slices.Clone(c.Freedom.FinalRules)
	for i := range c.Freedom.FinalRules {
		r := &c.Freedom.FinalRules[i]
		r.Network = slices.Clone(r.Network)
		r.Port = slices.Clone(r.Port)
		r.IP = slices.Clone(r.IP)
		r.BlockDelay = cloneFreedomRange(r.BlockDelay)
	}
	if c.VLESS.ID != nil {
		id := *c.VLESS.ID
		c.VLESS.ID = &id
	}
	if c.VLESS.Level != nil {
		level := *c.VLESS.Level
		c.VLESS.Level = &level
	}
	c.VLESS.DownloadSettings = cloneXHTTPDownload(c.VLESS.DownloadSettings)
	if input.DownloadDialerProxy != nil && c.VLESS.DownloadSettings != nil && c.VLESS.DownloadSettings.Sockopt != nil {
		c.VLESS.DownloadSettings.Sockopt.DialerProxy = *input.DownloadDialerProxy
	}
	c.VLESS.Transport = cloneCopyTransport(c.VLESS.Transport)
	c.VLESS.Security = cloneCopySecurity(c.VLESS.Security)
	c.VLESS.FinalMask = cloneVLESSFinalMask(c.VLESS.FinalMask)
	c.Hysteria2.Transport = cloneCopyTransport(c.Hysteria2.Transport)
	c.Hysteria2.Security = cloneCopySecurity(c.Hysteria2.Security)
	c.Hysteria2.FinalMask = cloneVLESSFinalMask(c.Hysteria2.FinalMask)
	c.WireGuard = cloneWireGuardConfig(c.WireGuard)
	return c, nil
}

func cloneFreedomRange(v *FreedomRange) *FreedomRange {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}
func cloneCopyTransport(v transport.Config) transport.Config {
	c := cloneVLESSTransport(v)
	if v.XHTTP != nil && v.XHTTP.Headers != nil {
		h := maps.Clone(*v.XHTTP.Headers)
		c.XHTTP.Headers = &h
	}
	if v.Hysteria != nil {
		h := transport.CloneHysteriaSettings(*v.Hysteria)
		c.Hysteria = &h
	}
	return c
}
func cloneCopySecurity(v security.SecurityConfig) security.SecurityConfig {
	c := cloneVLESSSecurity(v)
	if c.TLS != nil {
		c.TLS.ALPN = slices.Clone(v.TLS.ALPN)
		c.TLS.CurvePreferences = slices.Clone(v.TLS.CurvePreferences)
		c.TLS.Certificates = slices.Clone(v.TLS.Certificates)
	}
	return c
}

// Preserve JSON-valued TCPFastOpen even when a later validator rejects its shape.
func cloneCopyJSONValue(value any) any {
	switch v := value.(type) {
	case json.RawMessage:
		return slices.Clone(v)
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
