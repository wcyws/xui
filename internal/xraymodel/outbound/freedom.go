package outbound

import (
	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	// CodeBuildFreedomOutbound identifies invalid input to
	// BuildFreedomOutboundIR.
	CodeBuildFreedomOutbound derr.Code = "xray.outbound.freedom_invalid"

	buildFreedomOperation = "outbound.BuildFreedomOutboundIR"
)

// ErrBuildFreedomOutboundIR matches errors returned by BuildFreedomOutboundIR.
var ErrBuildFreedomOutboundIR = derr.New(CodeBuildFreedomOutbound, "freedom outbound input is invalid")

// ResolvedOutbound is the caller-shaped input for outbound builders. The
// neutral resolved outbound carries stable identity fields and protocol
// settings remain PM05-owned typed arms.
type ResolvedOutbound struct {
	ir.ResolvedOutbound
	Sockopt   advanced.SockoptConfig
	XMUX      advanced.XMUXConfig
	Mux       advanced.MuxConfig
	Freedom   FreedomConfig
	VLESS     VLESSConfig
	Blackhole BlackholeConfig
	Hysteria2 Hysteria2Config
	Socks     SocksConfig
	HTTP      HTTPConfig
	WireGuard WireGuardConfig
}

// OutboundIR is the PM05-owned, neutral view returned by an outbound builder.
// It carries no final Xray JSON aliases; protocol settings are represented by
// typed neutral arms.
type OutboundIR struct {
	ID                   string                 `json:"id"`
	Tag                  string                 `json:"tag"`
	Protocol             ir.ProtocolKind        `json:"protocol"`
	SendThrough          string                 `json:"send_through,omitempty"`
	DependencyOutboundID string                 `json:"dependency_outbound_id,omitempty"`
	Sockopt              advanced.SockoptConfig `json:"sockopt"`
	XMUX                 advanced.XMUXConfig    `json:"xmux"`
	Mux                  advanced.MuxConfig     `json:"mux"`
	Freedom              FreedomConfig          `json:"freedom"`
	VLESS                *VLESSConfig           `json:"vless,omitempty"`
	Blackhole            *BlackholeConfig       `json:"blackhole,omitempty"`
	Hysteria2            *Hysteria2Config       `json:"hysteria2,omitempty"`
	Socks                *SocksConfig           `json:"socks,omitempty"`
	HTTP                 *HTTPConfig            `json:"http,omitempty"`
	WireGuard            *WireGuardConfig       `json:"wireguard,omitempty"`
}

// FreedomConfig is the typed PM05 view of the pinned Freedom configuration
// surface. Its JSON tags are neutral IR names rather than Xray's final JSON
// aliases.
type FreedomConfig struct {
	DomainStrategy string             `json:"domain_strategy,omitempty"`
	Redirect       string             `json:"redirect,omitempty"`
	UserLevel      uint32             `json:"user_level,omitempty"`
	Fragment       *FreedomFragment   `json:"fragment,omitempty"`
	Noises         []FreedomNoise     `json:"noises,omitempty"`
	ProxyProtocol  uint32             `json:"proxy_protocol,omitempty"`
	FinalRules     []FreedomFinalRule `json:"final_rules,omitempty"`
}

// FreedomFragment is the typed fragment arm of FreedomConfig.
type FreedomFragment struct {
	Packets  string        `json:"packets"`
	Length   *FreedomRange `json:"length,omitempty"`
	Interval *FreedomRange `json:"interval,omitempty"`
	MaxSplit *FreedomRange `json:"max_split,omitempty"`
}

// FreedomRange is the typed integer range used by the Freedom surface.
type FreedomRange struct {
	From int32 `json:"from"`
	To   int32 `json:"to"`
}

// FreedomNoise is one entry in the pinned plural noises surface.
type FreedomNoise struct {
	Type    string        `json:"type"`
	Packet  string        `json:"packet"`
	Delay   *FreedomRange `json:"delay,omitempty"`
	ApplyTo string        `json:"apply_to"`
}

// FreedomFinalRule is one typed final rule in FreedomConfig.
type FreedomFinalRule struct {
	Action     string             `json:"action"`
	Network    []string           `json:"network,omitempty"`
	Port       []FreedomPortRange `json:"port,omitempty"`
	IP         []string           `json:"ip,omitempty"`
	BlockDelay *FreedomRange      `json:"block_delay,omitempty"`
}

// FreedomPortRange is one inclusive port range in a Freedom final rule.
type FreedomPortRange struct {
	From uint32 `json:"from"`
	To   uint32 `json:"to"`
}

// BuildFreedomOutboundIR validates the frozen Freedom combination, then maps
// neutral outbound identity fields and typed Freedom settings without
// mutating the input.
func BuildFreedomOutboundIR(outbound ResolvedOutbound) (OutboundIR, error) {
	report := ValidateOutboundCombination(Config{
		Protocol:  ir.ProtocolFreedom,
		Transport: transport.Config{},
		Security:  security.SecurityConfig{Kind: security.KindNone},
		FinalMask: advanced.FinalMaskConfig{},
	})
	if !report.Valid {
		path := "protocol"
		code := ""
		if len(report.Findings) > 0 {
			path = report.Findings[0].Path
			code = report.Findings[0].Code
		}
		return OutboundIR{}, buildFreedomError(outbound.ID, "outbound combination is invalid", path, code)
	}
	if outbound.Protocol != ir.ProtocolFreedom {
		return OutboundIR{}, buildFreedomError(outbound.ID, "outbound protocol is not freedom", "protocol", "")
	}

	return OutboundIR{
		ID:                   outbound.ID,
		Tag:                  outbound.Tag,
		Protocol:             outbound.Protocol,
		SendThrough:          outbound.SendThrough,
		DependencyOutboundID: outbound.DependencyOutboundID,
		Sockopt:              cloneOutboundSockopt(outbound.Sockopt),
		XMUX:                 outbound.XMUX,
		Mux:                  outbound.Mux,
		Freedom:              outbound.Freedom,
	}, nil
}

func buildFreedomError(outboundID, message, path, validationCode string) *derr.DomainError {
	pairs := []string{"outbound_id", outboundID, "path", path}
	if validationCode != "" {
		pairs = append(pairs, "validation_code", validationCode)
	}
	return derr.New(CodeBuildFreedomOutbound, message).WithOp(buildFreedomOperation).WithContext(pairs...)
}
