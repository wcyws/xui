package security

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestRenderTLSSettingsRendersFieldsBySideWithFrozenJSONNames(t *testing.T) {
	config := validTLSConfig()

	inbound, err := RenderTLSSettings(config, transport.SideInbound)
	if err != nil {
		t.Fatalf("RenderTLSSettings(inbound) error = %v", err)
	}
	wantInbound := TLSSettingsJSON{
		ALPN:                    []string{"h2", "http/1.1"},
		MinVersion:              TLSVersion12,
		MaxVersion:              TLSVersion13,
		CipherSuites:            "TLS_AES_128_GCM_SHA256",
		EnableSessionResumption: true,
		CurvePreferences:        []string{"X25519", "P-256"},
		Certificates: []TLSCertificateJSON{{
			CertificateFile: "server.crt",
			KeyFile:         "server.key",
			Usage:           "encipherment",
			OCSPStapling:    60,
			OneTimeLoading:  true,
			BuildChain:      true,
		}},
		RejectUnknownSNI: true,
		ECHServerKeys:    "server-ech-keys",
	}
	if !reflect.DeepEqual(inbound, wantInbound) {
		t.Fatalf("inbound output = %#v, want %#v", inbound, wantInbound)
	}
	assertTLSJSON(t, inbound, `{"alpn":["h2","http/1.1"],"minVersion":"1.2","maxVersion":"1.3","cipherSuites":"TLS_AES_128_GCM_SHA256","enableSessionResumption":true,"curvePreferences":["X25519","P-256"],"certificates":[{"certificateFile":"server.crt","keyFile":"server.key","usage":"encipherment","ocspStapling":60,"oneTimeLoading":true,"buildChain":true}],"rejectUnknownSni":true,"echServerKeys":"server-ech-keys"}`)
	if inbound.ServerName != "" || inbound.Fingerprint != "" || inbound.DisableSystemRoot || inbound.PinnedPeerCertSHA256 != "" || inbound.VerifyPeerCertByName != "" || inbound.ECHConfigList != "" {
		t.Fatalf("inbound output leaked outbound fields: %#v", inbound)
	}

	outbound, err := RenderTLSSettings(config, transport.SideOutbound)
	if err != nil {
		t.Fatalf("RenderTLSSettings(outbound) error = %v", err)
	}
	wantOutbound := TLSSettingsJSON{
		ALPN:                    []string{"h2", "http/1.1"},
		MinVersion:              TLSVersion12,
		MaxVersion:              TLSVersion13,
		CipherSuites:            "TLS_AES_128_GCM_SHA256",
		EnableSessionResumption: true,
		CurvePreferences:        []string{"X25519", "P-256"},
		ServerName:              "target.example",
		Fingerprint:             "chrome",
		DisableSystemRoot:       true,
		PinnedPeerCertSHA256:    "sha256-pin",
		VerifyPeerCertByName:    "target.example",
		ECHConfigList:           "outbound-ech-config",
	}
	if !reflect.DeepEqual(outbound, wantOutbound) {
		t.Fatalf("outbound output = %#v, want %#v", outbound, wantOutbound)
	}
	assertTLSJSON(t, outbound, `{"alpn":["h2","http/1.1"],"minVersion":"1.2","maxVersion":"1.3","cipherSuites":"TLS_AES_128_GCM_SHA256","enableSessionResumption":true,"curvePreferences":["X25519","P-256"],"serverName":"target.example","fingerprint":"chrome","disableSystemRoot":true,"pinnedPeerCertSha256":"sha256-pin","verifyPeerCertByName":"target.example","echConfigList":"outbound-ech-config"}`)
	if len(outbound.Certificates) != 0 || outbound.RejectUnknownSNI || outbound.ECHServerKeys != "" {
		t.Fatalf("outbound output leaked inbound fields: %#v", outbound)
	}
}

func TestRenderTLSSettingsRejectsValidatorKindAndVersionFailures(t *testing.T) {
	tests := []struct {
		name   string
		config SecurityConfig
		side   transport.Side
		path   string
		code   string
	}{
		{
			name:   "missing tls arm",
			config: SecurityConfig{Kind: KindTLS},
			side:   transport.SideInbound,
			path:   "config.tls",
			code:   CodeMissingSettings,
		},
		{
			name: "non tls kind",
			config: SecurityConfig{
				Kind:    KindReality,
				Reality: &RealitySettings{},
			},
			side: transport.SideOutbound,
			path: "config.kind",
			code: CodeUnsupportedTLSKind,
		},
		{
			name:   "unsupported side",
			config: validTLSConfig(),
			side:   transport.Side("invalid"),
			path:   "side",
			code:   CodeUnsupportedSide,
		},
		{
			name: "unsupported min version",
			config: func() SecurityConfig {
				config := validTLSConfig()
				config.TLS.MinVersion = "1.4"
				return config
			}(),
			side: transport.SideOutbound,
			path: "config.tls.minVersion",
			code: CodeUnsupportedTLSVersion,
		},
		{
			name: "unsupported max version",
			config: func() SecurityConfig {
				config := validTLSConfig()
				config.TLS.MaxVersion = "TLS1.3"
				return config
			}(),
			side: transport.SideOutbound,
			path: "config.tls.maxVersion",
			code: CodeUnsupportedTLSVersion,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RenderTLSSettings(tc.config, tc.side)
			assertTLSSettingsError(t, got, err, tc.side, tc.path, tc.code)
		})
	}
}

func TestRenderTLSSettingsRejectsAllowInsecureWithZeroOutput(t *testing.T) {
	config := validTLSConfig()
	config.TLS.AllowInsecure = true
	config.TLS.PinnedPeerCertSHA256 = "must-not-be-used"
	config.TLS.VerifyPeerCertByName = "must-not-be-used.example"

	got, err := RenderTLSSettings(config, transport.SideOutbound)
	assertTLSSettingsError(t, got, err, transport.SideOutbound, "config.tls.allowInsecure", CodeUnsupportedTLSAllowInsecure)
	if strings.Contains(err.Error(), "must-not-be-used") {
		t.Fatalf("error = %v, must not include TLS field values", err)
	}

	repeated, repeatedErr := RenderTLSSettings(config, transport.SideOutbound)
	if !reflect.DeepEqual(got, repeated) || err.Error() != repeatedErr.Error() {
		t.Fatalf("allowInsecure failure is not stable: first=(%#v, %v), second=(%#v, %v)", got, err, repeated, repeatedErr)
	}
}

func TestRenderTLSSettingsIsDeterministicAndIsolatesSlices(t *testing.T) {
	config := validTLSConfig()
	wantConfig := cloneTLSConfig(config)

	first, firstErr := RenderTLSSettings(config, transport.SideInbound)
	second, secondErr := RenderTLSSettings(config, transport.SideInbound)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("RenderTLSSettings() errors = %v, %v", firstErr, secondErr)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated results differ: first=%#v second=%#v", first, second)
	}

	first.ALPN[0] = "changed"
	first.CurvePreferences[0] = "changed"
	first.Certificates[0].CertificateFile = "changed"
	if !reflect.DeepEqual(config, wantConfig) {
		t.Fatalf("RenderTLSSettings() mutated input: got=%#v want=%#v", config, wantConfig)
	}
	if second.ALPN[0] != "h2" || second.CurvePreferences[0] != "X25519" || second.Certificates[0].CertificateFile != "server.crt" {
		t.Fatalf("output slices alias each other: second=%#v", second)
	}
}

func validTLSConfig() SecurityConfig {
	return SecurityConfig{
		Kind: KindTLS,
		TLS: &TLSSettings{
			ServerName:              "target.example",
			ALPN:                    []string{"h2", "http/1.1"},
			MinVersion:              TLSVersion12,
			MaxVersion:              TLSVersion13,
			CipherSuites:            "TLS_AES_128_GCM_SHA256",
			Fingerprint:             "chrome",
			RejectUnknownSNI:        true,
			DisableSystemRoot:       true,
			EnableSessionResumption: true,
			CurvePreferences:        []string{"X25519", "P-256"},
			PinnedPeerCertSHA256:    "sha256-pin",
			VerifyPeerCertByName:    "target.example",
			ECHServerKeys:           "server-ech-keys",
			ECHConfigList:           "outbound-ech-config",
			Certificates: []TLSCertificate{{
				CertificateFile: "server.crt",
				KeyFile:         "server.key",
				Usage:           "encipherment",
				OCSPStapling:    60,
				OneTimeLoading:  true,
				BuildChain:      true,
			}},
		},
	}
}

func cloneTLSConfig(config SecurityConfig) SecurityConfig {
	clone := config
	settings := *config.TLS
	settings.ALPN = append([]string(nil), config.TLS.ALPN...)
	settings.CurvePreferences = append([]string(nil), config.TLS.CurvePreferences...)
	settings.Certificates = append([]TLSCertificate(nil), config.TLS.Certificates...)
	clone.TLS = &settings
	return clone
}

func assertTLSJSON(t *testing.T, value TLSSettingsJSON, want string) {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(encoded) != want {
		t.Fatalf("JSON = %s, want %s", encoded, want)
	}
	if string(encoded) == "{}" {
		t.Fatal("JSON = {}, want non-empty TLS output")
	}
}

func assertTLSSettingsError(t *testing.T, got TLSSettingsJSON, err error, side transport.Side, path, code string) {
	t.Helper()
	if !reflect.DeepEqual(got, TLSSettingsJSON{}) {
		t.Fatalf("output = %#v, want zero output", got)
	}
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	if !errors.Is(err, ErrRenderTLSSettings) {
		t.Fatalf("errors.Is(err, ErrRenderTLSSettings) = false; err=%v", err)
	}
	if gotCode, ok := derr.CodeOf(err); !ok || gotCode != CodeRenderTLSSettings {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", gotCode, ok, CodeRenderTLSSettings)
	}
	if !strings.Contains(err.Error(), "side="+string(side)) ||
		!strings.Contains(err.Error(), "path="+path) ||
		!strings.Contains(err.Error(), "validation_code="+code) {
		t.Fatalf("error = %v, want side=%q path=%q validation_code=%q", err, side, path, code)
	}
}
