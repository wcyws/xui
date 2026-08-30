package security

import (
	"sort"

	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	// CodeUnsupportedProtocol identifies a protocol outside the P0 security
	// validation surface.
	CodeUnsupportedProtocol = "security.protocol_unsupported"
	// CodeUnsupportedTransport identifies a transport outside the frozen P0
	// matrix for the selected protocol.
	CodeUnsupportedTransport = "security.transport_unsupported"
	// CodeUnsupportedSecurity identifies a supported security kind that is not
	// accepted by the selected protocol.
	CodeUnsupportedSecurity = "security.security_unsupported"
	// CodeIncompatibleTransportSecurity identifies a transport/security pair
	// outside the frozen P0 matrix.
	CodeIncompatibleTransportSecurity = "security.transport_security_incompatible"
	// CodeUnsupportedKind identifies a security kind outside the typed surface.
	CodeUnsupportedKind = "security.kind_unsupported"
	// CodeMissingSettings identifies a missing matching security settings arm.
	CodeMissingSettings = "security.settings_missing"
	// CodeWrongSettingsArm identifies an active non-matching security arm.
	CodeWrongSettingsArm = "security.settings_wrong_arm"
	// CodeMultipleSettings identifies more than one active security arm.
	CodeMultipleSettings = "security.settings_multiple"
	// CodeUnsupportedSide identifies a side outside the inbound/outbound
	// surface.
	CodeUnsupportedSide = "security.side_unsupported"
)

// ValidateSecurity validates one security configuration against the frozen P0
// protocol/transport/side matrix. It only reads the supplied typed values; it
// does not validate transport settings/value fields or mutate the input.
func ValidateSecurity(config SecurityConfig, protocol ir.ProtocolKind, transportConfig transport.Config, side transport.Side) ir.ValidationReport {
	findings := make([]ir.Validation, 0, 6)

	validateSecurityStructure(config, &findings)
	if side != transport.SideInbound && side != transport.SideOutbound {
		appendFinding(&findings, CodeUnsupportedSide, "side must be inbound or outbound", "side")
	}

	switch protocol {
	case ir.ProtocolVLESS:
		validateVLESS(config.Kind, transportConfig.Kind, &findings)
	case ir.ProtocolHysteria2:
		validateHysteria2(config.Kind, transportConfig.Kind, &findings)
	default:
		appendFinding(&findings, CodeUnsupportedProtocol, "protocol is not supported in P0", "protocol")
	}

	sortFindings(findings)
	return ir.ValidationReport{
		Valid:    len(findings) == 0,
		Findings: findings,
	}
}

func validateSecurityStructure(config SecurityConfig, findings *[]ir.Validation) {
	arms := []securitySettingsArm{
		{kind: KindTLS, path: "config.tls", active: config.TLS != nil},
		{kind: KindReality, path: "config.reality", active: config.Reality != nil},
	}

	supported := isSupportedKind(config.Kind)
	if !supported {
		appendFinding(findings, CodeUnsupportedKind, "security kind is not supported", "config.kind")
	}

	activeCount := 0
	for _, arm := range arms {
		if !arm.active {
			continue
		}
		activeCount++
		if !supported || arm.kind != config.Kind {
			appendFinding(findings, CodeWrongSettingsArm, "security settings arm does not match kind", arm.path)
		}
	}

	if config.Kind != KindNone && supported {
		for _, arm := range arms {
			if arm.kind == config.Kind && !arm.active {
				appendFinding(findings, CodeMissingSettings, "security settings arm is missing", arm.path)
				break
			}
		}
	}
	if activeCount > 1 {
		appendFinding(findings, CodeMultipleSettings, "security has multiple active settings arms", "config")
	}
}

func validateVLESS(kind Kind, transportKind transport.Kind, findings *[]ir.Validation) {
	if !isVLESSTransport(transportKind) {
		appendFinding(findings, CodeUnsupportedTransport, "transport is not supported for vless", "transport.kind")
	}

	switch kind {
	case KindNone, KindTLS:
	case KindReality:
		if transportKind == transport.KindWS {
			appendFinding(findings, CodeIncompatibleTransportSecurity, "reality security is not compatible with websocket transport", "transport.kind")
		}
	}
}

func validateHysteria2(kind Kind, transportKind transport.Kind, findings *[]ir.Validation) {
	if transportKind != transport.KindHysteria {
		appendFinding(findings, CodeUnsupportedTransport, "hysteria2 requires hysteria transport", "transport.kind")
	}
	if kind != KindTLS && isSupportedKind(kind) {
		appendFinding(findings, CodeUnsupportedSecurity, "hysteria2 requires tls security", "config.kind")
	}
}

type securitySettingsArm struct {
	kind   Kind
	path   string
	active bool
}

func isSupportedKind(kind Kind) bool {
	switch kind {
	case KindNone, KindTLS, KindReality:
		return true
	default:
		return false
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

func appendFinding(findings *[]ir.Validation, code, message, path string) {
	*findings = append(*findings, ir.Validation{
		Severity: ir.SeverityError,
		Code:     code,
		Message:  message,
		Path:     path,
	})
}

func sortFindings(findings []ir.Validation) {
	sort.SliceStable(findings, func(i, j int) bool {
		left, right := findings[i], findings[j]
		if left.Code != right.Code {
			return left.Code < right.Code
		}
		if left.Path != right.Path {
			return left.Path < right.Path
		}
		return left.Message < right.Message
	})
}
