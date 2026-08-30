package inbound

import (
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestValidateInboundCombinationAcceptsVLESSMatrix(t *testing.T) {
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

func TestValidateInboundCombinationRejectsVLESSWebSocketReality(t *testing.T) {
	report := ValidateInboundCombination(Config{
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

func TestValidateInboundCombinationAcceptsHysteria2(t *testing.T) {
	assertValid(t, Config{
		Protocol:  ir.ProtocolHysteria2,
		Transport: transport.Config{Kind: transport.KindHysteria},
		Security:  security.SecurityConfig{Kind: security.KindTLS},
	})
}

func TestValidateInboundCombinationRejectsHysteria2Matrix(t *testing.T) {
	tests := []struct {
		name      string
		transport transport.Kind
		security  security.Kind
		want      []ir.Validation
	}{
		{
			name:      "wrong transport",
			transport: transport.KindRaw,
			security:  security.KindTLS,
			want: []ir.Validation{{
				Severity: ir.SeverityError,
				Code:     CodeUnsupportedTransport,
				Message:  "hysteria2 inbound requires hysteria transport",
				Path:     "transport.kind",
			}},
		},
		{
			name:      "wrong security",
			transport: transport.KindHysteria,
			security:  security.KindNone,
			want: []ir.Validation{{
				Severity: ir.SeverityError,
				Code:     CodeUnsupportedSecurity,
				Message:  "hysteria2 inbound requires tls security",
				Path:     "security.kind",
			}},
		},
		{
			name:      "both wrong",
			transport: transport.KindRaw,
			security:  security.KindReality,
			want: []ir.Validation{
				{
					Severity: ir.SeverityError,
					Code:     CodeUnsupportedTransport,
					Message:  "hysteria2 inbound requires hysteria transport",
					Path:     "transport.kind",
				},
				{
					Severity: ir.SeverityError,
					Code:     CodeUnsupportedSecurity,
					Message:  "hysteria2 inbound requires tls security",
					Path:     "security.kind",
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			report := ValidateInboundCombination(Config{
				Protocol:  ir.ProtocolHysteria2,
				Transport: transport.Config{Kind: tc.transport},
				Security:  security.SecurityConfig{Kind: tc.security},
			})
			assertFindings(t, report, tc.want)
		})
	}
}

func TestValidateInboundCombinationRejectsUnsupportedProtocol(t *testing.T) {
	report := ValidateInboundCombination(Config{
		Protocol:  ir.ProtocolKind("trojan"),
		Transport: transport.Config{Kind: transport.KindRaw},
		Security:  security.SecurityConfig{Kind: security.KindTLS},
	})

	assertFindings(t, report, []ir.Validation{{
		Severity: ir.SeverityError,
		Code:     CodeUnsupportedProtocol,
		Message:  "inbound protocol is not supported in P0",
		Path:     "protocol",
	}})
}

func TestValidateInboundCombinationFindingsAreStableAndInputIsUnchanged(t *testing.T) {
	input := Config{
		Protocol: ir.ProtocolHysteria2,
		Transport: transport.Config{
			Kind: transport.KindRaw,
			Raw:  &transport.RawSettings{},
		},
		Security: security.SecurityConfig{
			Kind:    security.KindReality,
			Reality: &security.RealitySettings{},
		},
	}
	wantInput := input

	first := ValidateInboundCombination(input)
	second := ValidateInboundCombination(input)

	if !reflect.DeepEqual(input, wantInput) {
		t.Fatalf("input changed: got %#v, want %#v", input, wantInput)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated validation differs: first=%#v second=%#v", first, second)
	}
	assertFindings(t, first, []ir.Validation{
		{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedTransport,
			Message:  "hysteria2 inbound requires hysteria transport",
			Path:     "transport.kind",
		},
		{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedSecurity,
			Message:  "hysteria2 inbound requires tls security",
			Path:     "security.kind",
		},
	})
}

func TestValidateInboundCombinationDoesNotValidateNestedSettings(t *testing.T) {
	assertValid(t, Config{
		Protocol:  ir.ProtocolVLESS,
		Transport: transport.Config{Kind: transport.KindRaw},
		Security:  security.SecurityConfig{Kind: security.KindTLS},
	})
}

func assertValid(t *testing.T, input Config) {
	t.Helper()
	report := ValidateInboundCombination(input)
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
