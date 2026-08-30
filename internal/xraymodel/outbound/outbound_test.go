package outbound

import (
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestValidateOutboundCombinationAcceptsVLESSMatrix(t *testing.T) {
	transports := []transport.Kind{
		transport.KindRaw,
		transport.KindXHTTP,
		transport.KindWS,
		transport.KindGRPC,
	}
	securities := []security.Kind{security.KindNone, security.KindTLS}
	for _, transportKind := range transports {
		for _, securityKind := range securities {
			t.Run(string(transportKind)+"/"+string(securityKind), func(t *testing.T) {
				assertValid(t, Config{
					Protocol:  ir.ProtocolVLESS,
					Transport: transport.Config{Kind: transportKind},
					Security:  security.SecurityConfig{Kind: securityKind},
				})
			})
		}
	}

	for _, transportKind := range []transport.Kind{
		transport.KindRaw,
		transport.KindXHTTP,
		transport.KindGRPC,
	} {
		t.Run(string(transportKind)+"/"+string(security.KindReality), func(t *testing.T) {
			assertValid(t, Config{
				Protocol:  ir.ProtocolVLESS,
				Transport: transport.Config{Kind: transportKind},
				Security:  security.SecurityConfig{Kind: security.KindReality},
			})
		})
	}
}

func TestValidateOutboundCombinationAcceptsFinalMaskForVLESSAndHysteria2(t *testing.T) {
	finalMask := advanced.FinalMaskConfig{
		TCP:        []advanced.TCPMask{{Type: "not-validated-here"}},
		UDP:        []advanced.UDPMask{{Type: "not-validated-here"}},
		QuicParams: &advanced.QuicParamsConfig{},
	}

	assertValid(t, Config{
		Protocol:  ir.ProtocolVLESS,
		Transport: transport.Config{Kind: transport.KindRaw},
		Security:  security.SecurityConfig{Kind: security.KindNone},
		FinalMask: finalMask,
	})
	assertValid(t, Config{
		Protocol:  ir.ProtocolHysteria2,
		Transport: transport.Config{Kind: transport.KindHysteria},
		Security:  security.SecurityConfig{Kind: security.KindTLS},
		FinalMask: finalMask,
	})
}

func TestValidateOutboundCombinationAcceptsStandaloneProtocols(t *testing.T) {
	protocols := []ir.ProtocolKind{
		ir.ProtocolFreedom,
		ir.ProtocolWireGuard,
		ir.ProtocolSocks,
		ir.ProtocolHTTP,
		ir.ProtocolBlackhole,
	}
	for _, protocol := range protocols {
		t.Run(string(protocol), func(t *testing.T) {
			assertValid(t, Config{
				Protocol: protocol,
				Security: security.SecurityConfig{Kind: security.KindNone},
				FinalMask: advanced.FinalMaskConfig{
					TCP: []advanced.TCPMask{},
					UDP: []advanced.UDPMask{},
				},
			})
		})
	}
}

func TestValidateOutboundCombinationRejectsVLESSWebSocketReality(t *testing.T) {
	report := ValidateOutboundCombination(Config{
		Protocol:  ir.ProtocolVLESS,
		Transport: transport.Config{Kind: transport.KindWS},
		Security:  security.SecurityConfig{Kind: security.KindReality},
	})

	assertFindings(t, report, []ir.Validation{{
		Severity: ir.SeverityError,
		Code:     CodeIncompatibleTransportSecurity,
		Message:  "reality security is not compatible with websocket transport",
		Path:     "transport.kind",
	}})
}

func TestValidateOutboundCombinationRejectsUnsupportedVLESSFields(t *testing.T) {
	report := ValidateOutboundCombination(Config{
		Protocol:  ir.ProtocolVLESS,
		Transport: transport.Config{Kind: transport.KindHysteria},
		Security:  security.SecurityConfig{Kind: security.Kind("xtls")},
	})

	assertFindings(t, report, []ir.Validation{
		{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedTransport,
			Message:  "transport is not supported for vless outbound",
			Path:     "transport.kind",
		},
		{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedSecurity,
			Message:  "security is not supported for vless outbound",
			Path:     "security.kind",
		},
	})
}

func TestValidateOutboundCombinationRejectsHysteria2Fields(t *testing.T) {
	report := ValidateOutboundCombination(Config{
		Protocol:  ir.ProtocolHysteria2,
		Transport: transport.Config{Kind: transport.KindRaw},
		Security:  security.SecurityConfig{Kind: security.KindReality},
	})

	assertFindings(t, report, []ir.Validation{
		{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedTransport,
			Message:  "hysteria2 outbound requires hysteria transport",
			Path:     "transport.kind",
		},
		{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedSecurity,
			Message:  "hysteria2 outbound requires tls security",
			Path:     "security.kind",
		},
	})
}

func TestValidateOutboundCombinationRejectsStandaloneCombinationSettingsInOrder(t *testing.T) {
	report := ValidateOutboundCombination(Config{
		Protocol:  ir.ProtocolFreedom,
		Transport: transport.Config{Kind: transport.KindRaw},
		Security:  security.SecurityConfig{Kind: security.KindTLS},
		FinalMask: advanced.FinalMaskConfig{TCP: []advanced.TCPMask{{}}},
	})

	assertFindings(t, report, []ir.Validation{
		{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedTransport,
			Message:  "this outbound protocol does not carry transport settings",
			Path:     "transport.kind",
		},
		{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedSecurity,
			Message:  "this outbound protocol does not carry security settings",
			Path:     "security.kind",
		},
		{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedFinalMask,
			Message:  "this outbound protocol does not carry final mask settings",
			Path:     "final_mask",
		},
	})
}

func TestValidateOutboundCombinationReportsOnlyProtocolForUnsupportedProtocol(t *testing.T) {
	report := ValidateOutboundCombination(Config{
		Protocol:  ir.ProtocolKind("trojan"),
		Transport: transport.Config{Kind: transport.KindWS},
		Security:  security.SecurityConfig{Kind: security.KindReality},
		FinalMask: advanced.FinalMaskConfig{QuicParams: &advanced.QuicParamsConfig{}},
	})

	assertFindings(t, report, []ir.Validation{{
		Severity: ir.SeverityError,
		Code:     CodeUnsupportedProtocol,
		Message:  "outbound protocol is not supported in P0",
		Path:     "protocol",
	}})
}

func TestValidateOutboundCombinationIsDeterministicAndInputPreserving(t *testing.T) {
	input := Config{
		Protocol: ir.ProtocolFreedom,
		Transport: transport.Config{
			Kind: transport.KindRaw,
			Raw:  &transport.RawSettings{},
		},
		Security: security.SecurityConfig{
			Kind: security.KindTLS,
			TLS:  &security.TLSSettings{},
		},
		FinalMask: advanced.FinalMaskConfig{
			TCP: []advanced.TCPMask{{Type: "tcp"}},
			UDP: []advanced.UDPMask{{Type: "udp"}},
		},
	}
	wantInput := input

	first := ValidateOutboundCombination(input)
	second := ValidateOutboundCombination(input)

	if !reflect.DeepEqual(input, wantInput) {
		t.Fatalf("input changed: got %#v, want %#v", input, wantInput)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated validation differs: first=%#v second=%#v", first, second)
	}
}

func TestValidateOutboundCombinationDoesNotValidateNestedSettings(t *testing.T) {
	assertValid(t, Config{
		Protocol: ir.ProtocolVLESS,
		Transport: transport.Config{
			Kind:  transport.KindRaw,
			XHTTP: &transport.XHTTPSettings{Mode: "invalid"},
		},
		Security: security.SecurityConfig{
			Kind:    security.KindTLS,
			Reality: &security.RealitySettings{},
		},
		FinalMask: advanced.FinalMaskConfig{
			TCP: []advanced.TCPMask{{Type: "invalid"}},
		},
	})
}

func assertValid(t *testing.T, input Config) {
	t.Helper()
	report := ValidateOutboundCombination(input)
	if !report.Valid {
		t.Fatalf("Valid = false, findings = %#v", report.Findings)
	}
	if report.Findings == nil {
		t.Fatal("Findings = nil, want non-nil empty slice")
	}
	if len(report.Findings) != 0 {
		t.Fatalf("Findings = %#v, want empty", report.Findings)
	}
}

func assertFindings(t *testing.T, report ir.ValidationReport, want []ir.Validation) {
	t.Helper()
	if report.Valid {
		t.Fatalf("Valid = true, findings = %#v", report.Findings)
	}
	if !reflect.DeepEqual(report.Findings, want) {
		t.Fatalf("Findings = %#v, want %#v", report.Findings, want)
	}
}
