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
	// CodeBuildHysteria2Outbound identifies invalid input to
	// BuildHysteria2OutboundIR.
	CodeBuildHysteria2Outbound derr.Code = "xray.outbound.hysteria2_invalid"

	buildHysteria2Operation = "outbound.BuildHysteria2OutboundIR"

	codeHysteria2VersionInvalid = "outbound.hysteria2_version_invalid"
	codeHysteria2AddressInvalid = "outbound.hysteria2_address_invalid"
	codeHysteria2PortInvalid    = "outbound.hysteria2_port_invalid"
)

// ErrBuildHysteria2OutboundIR matches errors returned by
// BuildHysteria2OutboundIR.
var ErrBuildHysteria2OutboundIR = derr.New(CodeBuildHysteria2Outbound, "hysteria2 outbound input is invalid")

// Hysteria2Config is the minimal typed PM05 surface for a Hysteria2 client
// outbound. Transport, security, and FinalMask remain typed seams owned by
// their respective model packages.
type Hysteria2Config struct {
	Version   int                      `json:"version"`
	Address   string                   `json:"address"`
	Port      int                      `json:"port"`
	Transport transport.Config         `json:"transport"`
	Security  security.SecurityConfig  `json:"security"`
	FinalMask advanced.FinalMaskConfig `json:"final_mask"`
}

// BuildHysteria2OutboundIR validates the supplied outbound combination first,
// then maps the neutral identity and typed Hysteria2 arm without modifying the
// input. It does not resolve or probe the endpoint.
func BuildHysteria2OutboundIR(outbound ResolvedOutbound) (OutboundIR, error) {
	report := ValidateOutboundCombination(Config{
		Protocol:  outbound.Protocol,
		Transport: outbound.Hysteria2.Transport,
		Security:  outbound.Hysteria2.Security,
		FinalMask: outbound.Hysteria2.FinalMask,
	})
	if !report.Valid {
		path := "protocol"
		code := ""
		if len(report.Findings) > 0 {
			path = report.Findings[0].Path
			code = report.Findings[0].Code
		}
		return OutboundIR{}, buildHysteria2Error(outbound.ID, "outbound combination is invalid", path, code)
	}
	if outbound.Protocol != ir.ProtocolHysteria2 {
		return OutboundIR{}, buildHysteria2Error(outbound.ID, "outbound protocol is not hysteria2", "protocol", "outbound.protocol_mismatch")
	}
	if outbound.Hysteria2.Version != 2 {
		return OutboundIR{}, buildHysteria2Error(
			outbound.ID,
			"hysteria2 client version is invalid",
			"hysteria2.version",
			codeHysteria2VersionInvalid,
		)
	}
	if outbound.Hysteria2.Address == "" || strings.TrimSpace(outbound.Hysteria2.Address) != outbound.Hysteria2.Address {
		return OutboundIR{}, buildHysteria2Error(
			outbound.ID,
			"hysteria2 client address is invalid",
			"hysteria2.address",
			codeHysteria2AddressInvalid,
		)
	}
	if outbound.Hysteria2.Port < 1 || outbound.Hysteria2.Port > 65535 {
		return OutboundIR{}, buildHysteria2Error(
			outbound.ID,
			"hysteria2 client port is invalid",
			"hysteria2.port",
			codeHysteria2PortInvalid,
		)
	}

	hysteria2 := outbound.Hysteria2
	return OutboundIR{
		ID:                   outbound.ID,
		Tag:                  outbound.Tag,
		Protocol:             outbound.Protocol,
		SendThrough:          outbound.SendThrough,
		DependencyOutboundID: outbound.DependencyOutboundID,
		Sockopt:              cloneOutboundSockopt(outbound.Sockopt),
		XMUX:                 outbound.XMUX,
		Mux:                  outbound.Mux,
		Hysteria2:            &hysteria2,
	}, nil
}

func buildHysteria2Error(outboundID, message, path, validationCode string) *derr.DomainError {
	pairs := []string{"outbound_id", outboundID, "path", path}
	if validationCode != "" {
		pairs = append(pairs, "validation_code", validationCode)
	}
	return derr.New(CodeBuildHysteria2Outbound, message).WithOp(buildHysteria2Operation).WithContext(pairs...)
}
