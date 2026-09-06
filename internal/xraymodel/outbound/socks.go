package outbound

import (
	"strings"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	// CodeBuildSocksOutbound identifies invalid input to
	// BuildSocksOutboundIR.
	CodeBuildSocksOutbound derr.Code = "xray.outbound.socks_invalid"

	buildSocksOperation = "outbound.BuildSocksOutboundIR"

	codeSocksAddressInvalid        = "outbound.socks_address_invalid"
	codeSocksPortInvalid           = "outbound.socks_port_invalid"
	codeSocksAuthenticationInvalid = "outbound.socks_authentication_invalid"
)

// ErrBuildSocksOutboundIR matches errors returned by BuildSocksOutboundIR.
var ErrBuildSocksOutboundIR = derr.New(CodeBuildSocksOutbound, "socks outbound input is invalid")

// SocksConfig is the PM05-owned neutral surface for one SOCKS client server.
// It intentionally excludes Xray runtime options such as client-side UDP.
type SocksConfig struct {
	Address   string `json:"address"`
	Port      int    `json:"port"`
	Username  string `json:"username,omitempty"`
	Password  string `json:"password,omitempty"`
	UserLevel uint32 `json:"user_level"`
}

// BuildSocksOutboundIR validates the outbound combination first, then maps
// one typed SOCKS server endpoint without modifying the input.
func BuildSocksOutboundIR(outbound ResolvedOutbound) (OutboundIR, error) {
	report := ValidateOutboundCombination(Config{
		Protocol:  outbound.Protocol,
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
		return OutboundIR{}, buildSocksError(outbound.ID, "outbound combination is invalid", path, code)
	}
	if outbound.Protocol != ir.ProtocolSocks {
		return OutboundIR{}, buildSocksError(outbound.ID, "outbound protocol is not socks", "protocol", "outbound.protocol_mismatch")
	}
	if outbound.Socks.Address == "" || strings.TrimSpace(outbound.Socks.Address) != outbound.Socks.Address {
		return OutboundIR{}, buildSocksError(
			outbound.ID,
			"socks server address is invalid",
			"socks.address",
			codeSocksAddressInvalid,
		)
	}
	if outbound.Socks.Port < 1 || outbound.Socks.Port > 65535 {
		return OutboundIR{}, buildSocksError(
			outbound.ID,
			"socks server port is invalid",
			"socks.port",
			codeSocksPortInvalid,
		)
	}
	if (outbound.Socks.Username == "") != (outbound.Socks.Password == "") {
		return OutboundIR{}, buildSocksError(
			outbound.ID,
			"socks authentication must include username and password together",
			"socks.authentication",
			codeSocksAuthenticationInvalid,
		)
	}

	socks := outbound.Socks
	return OutboundIR{
		ID:                   outbound.ID,
		Tag:                  outbound.Tag,
		Protocol:             outbound.Protocol,
		SendThrough:          outbound.SendThrough,
		DependencyOutboundID: outbound.DependencyOutboundID,
		Sockopt:              cloneOutboundSockopt(outbound.Sockopt),
		XMUX:                 outbound.XMUX,
		Mux:                  outbound.Mux,
		Socks:                &socks,
	}, nil
}

func buildSocksError(outboundID, message, path, validationCode string) *derr.DomainError {
	pairs := []string{"outbound_id", outboundID, "path", path}
	if validationCode != "" {
		pairs = append(pairs, "validation_code", validationCode)
	}
	return derr.New(CodeBuildSocksOutbound, message).WithOp(buildSocksOperation).WithContext(pairs...)
}
