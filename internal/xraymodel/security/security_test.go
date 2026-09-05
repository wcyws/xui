package security

import (
	"errors"
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestCreateSecurity(t *testing.T) {
	tests := []struct {
		name  string
		kind  Kind
		check func(*testing.T, SecurityConfig)
	}{
		{
			name: "none",
			kind: KindNone,
			check: func(t *testing.T, got SecurityConfig) {
				if got.TLS != nil || got.Reality != nil {
					t.Fatalf("none settings = %#v, want no settings arms", got)
				}
			},
		},
		{
			name: "tls",
			kind: KindTLS,
			check: func(t *testing.T, got SecurityConfig) {
				if got.TLS == nil || !reflect.DeepEqual(*got.TLS, TLSSettings{}) {
					t.Fatalf("tls settings = %#v, want zero settings", got.TLS)
				}
				if got.Reality != nil {
					t.Fatalf("tls reality settings = %#v, want nil", got.Reality)
				}
			},
		},
		{
			name: "reality",
			kind: KindReality,
			check: func(t *testing.T, got SecurityConfig) {
				if got.Reality == nil || !reflect.DeepEqual(*got.Reality, RealitySettings{}) {
					t.Fatalf("reality settings = %#v, want zero settings", got.Reality)
				}
				if got.TLS != nil {
					t.Fatalf("reality tls settings = %#v, want nil", got.TLS)
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CreateSecurity(tc.kind)
			if err != nil {
				t.Fatalf("CreateSecurity(%q) error = %v", tc.kind, err)
			}
			if got.Kind != tc.kind {
				t.Fatalf("CreateSecurity(%q) kind = %q", tc.kind, got.Kind)
			}
			tc.check(t, got)

			again, err := CreateSecurity(tc.kind)
			if err != nil {
				t.Fatalf("CreateSecurity(%q) second call error = %v", tc.kind, err)
			}
			if !reflect.DeepEqual(got, again) {
				t.Fatalf("CreateSecurity(%q) is not deterministic: first=%#v second=%#v", tc.kind, got, again)
			}
		})
	}
}

func TestCreateSecurityRejectsUnsupportedKind(t *testing.T) {
	for _, kind := range []Kind{"", "quic"} {
		t.Run(string(kind), func(t *testing.T) {
			got, err := CreateSecurity(kind)
			if !errors.Is(err, ErrUnsupportedKind) {
				t.Fatalf("CreateSecurity(%q) error = %v, want ErrUnsupportedKind", kind, err)
			}
			if got != (SecurityConfig{}) {
				t.Fatalf("CreateSecurity(%q) config = %#v, want zero config", kind, got)
			}
		})
	}
}

func TestValidateSecurityAcceptsFrozenMatrix(t *testing.T) {
	for _, protocol := range []ir.ProtocolKind{ir.ProtocolVLESS} {
		for _, transportKind := range []transport.Kind{
			transport.KindRaw,
			transport.KindXHTTP,
			transport.KindWS,
			transport.KindGRPC,
		} {
			for _, securityKind := range []Kind{KindNone, KindTLS} {
				t.Run(string(protocol)+"/"+string(transportKind)+"/"+string(securityKind), func(t *testing.T) {
					assertValidSecurity(t, newSecurityConfig(t, securityKind), protocol, transport.Config{Kind: transportKind}, transport.SideInbound)
				})
			}
		}
	}

	for _, transportKind := range []transport.Kind{transport.KindRaw, transport.KindXHTTP, transport.KindGRPC} {
		t.Run("vless/"+string(transportKind)+"/reality", func(t *testing.T) {
			assertValidSecurity(t, newSecurityConfig(t, KindReality), ir.ProtocolVLESS, transport.Config{Kind: transportKind}, transport.SideOutbound)
		})
	}

	assertValidSecurity(t, newSecurityConfig(t, KindTLS), ir.ProtocolHysteria2, transport.Config{Kind: transport.KindHysteria}, transport.SideInbound)
	assertValidSecurity(t, newSecurityConfig(t, KindTLS), ir.ProtocolHysteria2, transport.Config{Kind: transport.KindHysteria}, transport.SideOutbound)
}

func TestValidateSecurityRejectsFrozenMatrixErrors(t *testing.T) {
	tests := []struct {
		name      string
		config    SecurityConfig
		protocol  ir.ProtocolKind
		transport transport.Config
		side      transport.Side
		want      []ir.Validation
	}{
		{
			name:      "invalid side",
			config:    SecurityConfig{Kind: KindNone},
			protocol:  ir.ProtocolVLESS,
			transport: transport.Config{Kind: transport.KindRaw},
			side:      transport.Side("invalid"),
			want: []ir.Validation{{
				Severity: ir.SeverityError,
				Code:     CodeUnsupportedSide,
				Message:  "side must be inbound or outbound",
				Path:     "side",
			}},
		},
		{
			name:      "unsupported protocol",
			config:    SecurityConfig{Kind: KindNone},
			protocol:  ir.ProtocolKind("trojan"),
			transport: transport.Config{Kind: transport.KindRaw},
			side:      transport.SideInbound,
			want: []ir.Validation{{
				Severity: ir.SeverityError,
				Code:     CodeUnsupportedProtocol,
				Message:  "protocol is not supported in P0",
				Path:     "protocol",
			}},
		},
		{
			name:      "vless unsupported transport",
			config:    SecurityConfig{Kind: KindTLS, TLS: &TLSSettings{}},
			protocol:  ir.ProtocolVLESS,
			transport: transport.Config{Kind: transport.KindHysteria},
			side:      transport.SideInbound,
			want: []ir.Validation{{
				Severity: ir.SeverityError,
				Code:     CodeUnsupportedTransport,
				Message:  "transport is not supported for vless",
				Path:     "transport.kind",
			}},
		},
		{
			name:      "vless websocket reality",
			config:    SecurityConfig{Kind: KindReality, Reality: &RealitySettings{}},
			protocol:  ir.ProtocolVLESS,
			transport: transport.Config{Kind: transport.KindWS},
			side:      transport.SideInbound,
			want: []ir.Validation{{
				Severity: ir.SeverityError,
				Code:     CodeIncompatibleTransportSecurity,
				Message:  "reality security is not compatible with websocket transport",
				Path:     "transport.kind",
			}},
		},
		{
			name:      "hysteria2 both wrong",
			config:    SecurityConfig{Kind: KindNone},
			protocol:  ir.ProtocolHysteria2,
			transport: transport.Config{Kind: transport.KindRaw},
			side:      transport.SideOutbound,
			want: []ir.Validation{
				{
					Severity: ir.SeverityError,
					Code:     CodeUnsupportedSecurity,
					Message:  "hysteria2 requires tls security",
					Path:     "config.kind",
				},
				{
					Severity: ir.SeverityError,
					Code:     CodeUnsupportedTransport,
					Message:  "hysteria2 requires hysteria transport",
					Path:     "transport.kind",
				},
			},
		},
		{
			name:      "unsupported security kind",
			config:    SecurityConfig{Kind: Kind("quic")},
			protocol:  ir.ProtocolVLESS,
			transport: transport.Config{Kind: transport.KindRaw},
			side:      transport.SideInbound,
			want: []ir.Validation{{
				Severity: ir.SeverityError,
				Code:     CodeUnsupportedKind,
				Message:  "security kind is not supported",
				Path:     "config.kind",
			}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertSecurityFindings(t, ValidateSecurity(tc.config, tc.protocol, tc.transport, tc.side), tc.want)
		})
	}
}

func TestValidateSecurityRejectsInvalidSettingsArms(t *testing.T) {
	tests := []struct {
		name   string
		config SecurityConfig
		want   []ir.Validation
	}{
		{
			name:   "tls missing",
			config: SecurityConfig{Kind: KindTLS},
			want: []ir.Validation{{
				Severity: ir.SeverityError,
				Code:     CodeMissingSettings,
				Message:  "security settings arm is missing",
				Path:     "config.tls",
			}},
		},
		{
			name: "wrong arm",
			config: SecurityConfig{
				Kind:    KindTLS,
				Reality: &RealitySettings{},
			},
			want: []ir.Validation{
				{
					Severity: ir.SeverityError,
					Code:     CodeMissingSettings,
					Message:  "security settings arm is missing",
					Path:     "config.tls",
				},
				{
					Severity: ir.SeverityError,
					Code:     CodeWrongSettingsArm,
					Message:  "security settings arm does not match kind",
					Path:     "config.reality",
				},
			},
		},
		{
			name: "multiple arms",
			config: SecurityConfig{
				Kind:    KindTLS,
				TLS:     &TLSSettings{},
				Reality: &RealitySettings{},
			},
			want: []ir.Validation{
				{
					Severity: ir.SeverityError,
					Code:     CodeMultipleSettings,
					Message:  "security has multiple active settings arms",
					Path:     "config",
				},
				{
					Severity: ir.SeverityError,
					Code:     CodeWrongSettingsArm,
					Message:  "security settings arm does not match kind",
					Path:     "config.reality",
				},
			},
		},
		{
			name: "none has settings",
			config: SecurityConfig{
				Kind: KindNone,
				TLS:  &TLSSettings{},
			},
			want: []ir.Validation{{
				Severity: ir.SeverityError,
				Code:     CodeWrongSettingsArm,
				Message:  "security settings arm does not match kind",
				Path:     "config.tls",
			}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			report := ValidateSecurity(tc.config, ir.ProtocolVLESS, transport.Config{Kind: transport.KindRaw}, transport.SideInbound)
			assertSecurityFindings(t, report, tc.want)
		})
	}
}

func TestValidateSecurityIsDeterministicAndDoesNotMutateInput(t *testing.T) {
	input := SecurityConfig{
		Kind:    KindTLS,
		Reality: &RealitySettings{},
	}
	transportConfig := transport.Config{
		Kind: transport.KindRaw,
		Raw:  &transport.RawSettings{},
	}
	wantInput := input
	wantTransportConfig := transportConfig

	first := ValidateSecurity(input, ir.ProtocolVLESS, transportConfig, transport.SideInbound)
	second := ValidateSecurity(input, ir.ProtocolVLESS, transportConfig, transport.SideInbound)

	if !reflect.DeepEqual(input, wantInput) || !reflect.DeepEqual(transportConfig, wantTransportConfig) {
		t.Fatalf("input changed: security=%#v transport=%#v", input, transportConfig)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated validation differs: first=%#v second=%#v", first, second)
	}
	assertSecurityFindings(t, first, []ir.Validation{
		{
			Severity: ir.SeverityError,
			Code:     CodeMissingSettings,
			Message:  "security settings arm is missing",
			Path:     "config.tls",
		},
		{
			Severity: ir.SeverityError,
			Code:     CodeWrongSettingsArm,
			Message:  "security settings arm does not match kind",
			Path:     "config.reality",
		},
	})
}

func assertValidSecurity(t *testing.T, config SecurityConfig, protocol ir.ProtocolKind, transportConfig transport.Config, side transport.Side) {
	t.Helper()
	report := ValidateSecurity(config, protocol, transportConfig, side)
	if !report.Valid {
		t.Fatalf("ValidateSecurity() valid = false, findings = %#v", report.Findings)
	}
	if report.Findings == nil {
		t.Fatal("ValidateSecurity() findings = nil, want non-nil empty slice")
	}
	if len(report.Findings) != 0 {
		t.Fatalf("ValidateSecurity() findings = %#v, want empty", report.Findings)
	}
}

func newSecurityConfig(t *testing.T, kind Kind) SecurityConfig {
	t.Helper()
	config, err := CreateSecurity(kind)
	if err != nil {
		t.Fatalf("CreateSecurity(%q) error = %v", kind, err)
	}
	return config
}

func assertSecurityFindings(t *testing.T, report ir.ValidationReport, want []ir.Validation) {
	t.Helper()
	if report.Valid {
		t.Fatalf("ValidateSecurity() valid = true, findings = %#v", report.Findings)
	}
	if !reflect.DeepEqual(report.Findings, want) {
		t.Fatalf("ValidateSecurity() findings = %#v, want %#v", report.Findings, want)
	}
}
