// Package outbound contains the typed PM05 outbound configuration seams.
package outbound

import (
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	// CodeUnsupportedProtocol identifies a protocol outside the P0 outbound
	// surface.
	CodeUnsupportedProtocol = "outbound.protocol_unsupported"
	// CodeUnsupportedTransport identifies a transport that is not accepted by
	// the selected outbound protocol.
	CodeUnsupportedTransport = "outbound.transport_unsupported"
	// CodeUnsupportedSecurity identifies a security kind that is not accepted
	// by the selected outbound protocol.
	CodeUnsupportedSecurity = "outbound.security_unsupported"
	// CodeIncompatibleTransportSecurity identifies a transport/security pair
	// that is not accepted by the selected outbound protocol.
	CodeIncompatibleTransportSecurity = "outbound.transport_security_incompatible"
	// CodeUnsupportedFinalMask identifies a FinalMask supplied to a protocol
	// whose builder contract does not carry one.
	CodeUnsupportedFinalMask = "outbound.final_mask_unsupported"
)

// Config is the PM05-owned typed aggregate used to validate one outbound's
// protocol, transport, security, and FinalMask combination.
type Config struct {
	Protocol  ir.ProtocolKind
	Transport transport.Config
	Security  security.SecurityConfig
	FinalMask advanced.FinalMaskConfig
}

// ValidateOutboundCombination validates only the frozen P0 combination
// matrix. It does not inspect or mutate any typed settings arm.
func ValidateOutboundCombination(outbound Config) ir.ValidationReport {
	findings := make([]ir.Validation, 0, 3)

	switch outbound.Protocol {
	case ir.ProtocolVLESS:
		validateVLESS(outbound, &findings)
	case ir.ProtocolHysteria2:
		validateHysteria2(outbound, &findings)
	case ir.ProtocolFreedom, ir.ProtocolWireGuard, ir.ProtocolSocks, ir.ProtocolHTTP, ir.ProtocolBlackhole:
		validateNoCombinationSettings(outbound, &findings)
	default:
		findings = append(findings, ir.Validation{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedProtocol,
			Message:  "outbound protocol is not supported in P0",
			Path:     "protocol",
		})
	}

	return ir.ValidationReport{
		Valid:    len(findings) == 0,
		Findings: findings,
	}
}

func validateVLESS(outbound Config, findings *[]ir.Validation) {
	if !isVLESSTransport(outbound.Transport.Kind) {
		*findings = append(*findings, ir.Validation{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedTransport,
			Message:  "transport is not supported for vless outbound",
			Path:     "transport.kind",
		})
	}

	switch outbound.Security.Kind {
	case security.KindNone, security.KindTLS:
	case security.KindReality:
		if outbound.Transport.Kind == transport.KindWS {
			*findings = append(*findings, ir.Validation{
				Severity: ir.SeverityError,
				Code:     CodeIncompatibleTransportSecurity,
				Message:  "reality security is not compatible with websocket transport",
				Path:     "transport.kind",
			})
		}
	default:
		*findings = append(*findings, ir.Validation{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedSecurity,
			Message:  "security is not supported for vless outbound",
			Path:     "security.kind",
		})
	}
}

func validateHysteria2(outbound Config, findings *[]ir.Validation) {
	if outbound.Transport.Kind != transport.KindHysteria {
		*findings = append(*findings, ir.Validation{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedTransport,
			Message:  "hysteria2 outbound requires hysteria transport",
			Path:     "transport.kind",
		})
	}
	if outbound.Security.Kind != security.KindTLS {
		*findings = append(*findings, ir.Validation{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedSecurity,
			Message:  "hysteria2 outbound requires tls security",
			Path:     "security.kind",
		})
	}
}

func validateNoCombinationSettings(outbound Config, findings *[]ir.Validation) {
	if outbound.Transport.Kind != "" {
		*findings = append(*findings, ir.Validation{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedTransport,
			Message:  "this outbound protocol does not carry transport settings",
			Path:     "transport.kind",
		})
	}
	if outbound.Security.Kind != security.KindNone {
		*findings = append(*findings, ir.Validation{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedSecurity,
			Message:  "this outbound protocol does not carry security settings",
			Path:     "security.kind",
		})
	}
	if hasFinalMask(outbound.FinalMask) {
		*findings = append(*findings, ir.Validation{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedFinalMask,
			Message:  "this outbound protocol does not carry final mask settings",
			Path:     "final_mask",
		})
	}
}

func isVLESSTransport(kind transport.Kind) bool {
	switch kind {
	case transport.KindRaw, transport.KindXHTTP, transport.KindWS, transport.KindGRPC:
		return true
	default:
		return false
	}
}

func hasFinalMask(config advanced.FinalMaskConfig) bool {
	return len(config.TCP) > 0 || len(config.UDP) > 0 || config.QuicParams != nil
}
