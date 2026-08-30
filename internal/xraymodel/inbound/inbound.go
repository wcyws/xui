// Package inbound contains the typed PM05 inbound configuration seams.
package inbound

import (
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	// CodeUnsupportedProtocol identifies a protocol outside the P0 inbound
	// surface.
	CodeUnsupportedProtocol = "inbound.protocol_unsupported"
	// CodeUnsupportedTransport identifies a transport that is not accepted by
	// the selected inbound protocol.
	CodeUnsupportedTransport = "inbound.transport_unsupported"
	// CodeUnsupportedSecurity identifies a security kind that is not accepted
	// by the selected inbound protocol.
	CodeUnsupportedSecurity = "inbound.security_unsupported"
	// CodeIncompatibleTransportSecurity identifies a transport/security pair
	// that is not accepted by the selected inbound protocol.
	CodeIncompatibleTransportSecurity = "inbound.transport_security_incompatible"
)

// Config is the PM05-owned typed aggregate used to validate one inbound's
// protocol, transport, and security combination.
type Config struct {
	Protocol  ir.ProtocolKind
	Transport transport.Config
	Security  security.SecurityConfig
}

// ValidateInboundCombination validates only the protocol/transport/security
// compatibility matrix. It does not inspect or mutate either typed settings
// arm and does not correct the supplied configuration.
func ValidateInboundCombination(inbound Config) ir.ValidationReport {
	findings := make([]ir.Validation, 0, 2)

	switch inbound.Protocol {
	case ir.ProtocolVLESS:
		validateVLESS(inbound, &findings)
	case ir.ProtocolHysteria2:
		validateHysteria2(inbound, &findings)
	default:
		findings = append(findings, ir.Validation{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedProtocol,
			Message:  "inbound protocol is not supported in P0",
			Path:     "protocol",
		})
	}

	return ir.ValidationReport{
		Valid:    len(findings) == 0,
		Findings: findings,
	}
}

func validateVLESS(inbound Config, findings *[]ir.Validation) {
	if !isVLESSTransport(inbound.Transport.Kind) {
		*findings = append(*findings, ir.Validation{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedTransport,
			Message:  "transport is not supported for vless inbound",
			Path:     "transport.kind",
		})
	}

	switch inbound.Security.Kind {
	case security.KindNone, security.KindTLS:
	case security.KindReality:
		if inbound.Transport.Kind == transport.KindWS {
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
			Message:  "security is not supported for vless inbound",
			Path:     "security.kind",
		})
	}
}

func validateHysteria2(inbound Config, findings *[]ir.Validation) {
	if inbound.Transport.Kind != transport.KindHysteria {
		*findings = append(*findings, ir.Validation{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedTransport,
			Message:  "hysteria2 inbound requires hysteria transport",
			Path:     "transport.kind",
		})
	}
	if inbound.Security.Kind != security.KindTLS {
		*findings = append(*findings, ir.Validation{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedSecurity,
			Message:  "hysteria2 inbound requires tls security",
			Path:     "security.kind",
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
