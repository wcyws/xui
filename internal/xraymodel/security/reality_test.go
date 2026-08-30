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

func TestRenderRealitySettingsRendersBySideWithFrozenJSONNames(t *testing.T) {
	config := SecurityConfig{
		Kind: KindReality,
		Reality: &RealitySettings{
			Target:      "target.example:443",
			ServerNames: []string{"target.example", "backup.example"},
			PrivateKey:  "server-private-key-secret",
			ShortIDs:    []string{"00112233", "aabbccdd"},
			Fingerprint: "chrome",
			ServerName:  "target.example",
			PublicKey:   "client-public-key",
			ShortID:     "aabbccdd",
			SpiderX:     "/resource",
		},
	}

	inbound, err := RenderRealitySettings(config, transport.SideInbound)
	if err != nil {
		t.Fatalf("RenderRealitySettings(inbound) error = %v", err)
	}
	if want := (RealitySettingsJSON{
		Target:      "target.example:443",
		ServerNames: []string{"target.example", "backup.example"},
		PrivateKey:  "server-private-key-secret",
		ShortIDs:    []string{"00112233", "aabbccdd"},
	}); !reflect.DeepEqual(inbound, want) {
		t.Fatalf("inbound output = %#v, want %#v", inbound, want)
	}
	assertJSON(t, inbound, `{"target":"target.example:443","serverNames":["target.example","backup.example"],"privateKey":"server-private-key-secret","shortIds":["00112233","aabbccdd"]}`)

	outbound, err := RenderRealitySettings(config, transport.SideOutbound)
	if err != nil {
		t.Fatalf("RenderRealitySettings(outbound) error = %v", err)
	}
	if want := (RealitySettingsJSON{
		Fingerprint: "chrome",
		ServerName:  "target.example",
		PublicKey:   "client-public-key",
		ShortID:     "aabbccdd",
		SpiderX:     "/resource",
	}); !reflect.DeepEqual(outbound, want) {
		t.Fatalf("outbound output = %#v, want %#v", outbound, want)
	}
	assertJSON(t, outbound, `{"fingerprint":"chrome","serverName":"target.example","publicKey":"client-public-key","shortId":"aabbccdd","spiderX":"/resource"}`)
}

func TestRenderRealitySettingsRejectsValidatorAndRendererFailures(t *testing.T) {
	tests := []struct {
		name   string
		config SecurityConfig
		side   transport.Side
		path   string
		code   string
	}{
		{
			name:   "missing reality arm",
			config: SecurityConfig{Kind: KindReality},
			side:   transport.SideInbound,
			path:   "config.reality",
			code:   CodeMissingSettings,
		},
		{
			name: "wrong reality arm",
			config: SecurityConfig{
				Kind: KindReality,
				TLS:  &TLSSettings{},
			},
			side: transport.SideInbound,
			path: "config.reality",
			code: CodeMissingSettings,
		},
		{
			name: "non-reality kind",
			config: SecurityConfig{
				Kind: KindTLS,
				TLS:  &TLSSettings{},
			},
			side: transport.SideOutbound,
			path: "config.kind",
			code: CodeUnsupportedRealityKind,
		},
		{
			name:   "unsupported side",
			config: validRealityConfig(),
			side:   transport.Side("invalid"),
			path:   "side",
			code:   CodeUnsupportedSide,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RenderRealitySettings(tc.config, tc.side)
			assertRealitySettingsError(t, got, err, tc.side, tc.path, tc.code)
		})
	}
}

func TestRenderRealitySettingsIsDeterministicAndIsolatesSlices(t *testing.T) {
	config := validRealityConfig()
	wantConfig := cloneRealityConfig(config)

	first, firstErr := RenderRealitySettings(config, transport.SideInbound)
	second, secondErr := RenderRealitySettings(config, transport.SideInbound)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("RenderRealitySettings() errors = %v, %v", firstErr, secondErr)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated results differ: first=%#v second=%#v", first, second)
	}

	first.ServerNames[0] = "changed.example"
	first.ShortIDs[0] = "changed"
	if !reflect.DeepEqual(config, wantConfig) {
		t.Fatalf("RenderRealitySettings() mutated input: got=%#v want=%#v", config, wantConfig)
	}
	if second.ServerNames[0] != "target.example" || second.ShortIDs[0] != "00112233" {
		t.Fatalf("output slices alias each other: second=%#v", second)
	}
}

func TestRenderRealitySettingsErrorsDoNotLeakPrivateKey(t *testing.T) {
	privateKey := "private-key-must-not-appear"
	config := validRealityConfig()
	config.Reality.PrivateKey = privateKey
	config.TLS = &TLSSettings{}

	got, err := RenderRealitySettings(config, transport.SideInbound)
	assertRealitySettingsError(t, got, err, transport.SideInbound, "config", CodeMultipleSettings)
	if strings.Contains(err.Error(), privateKey) {
		t.Fatalf("error = %v, must not contain private key", err)
	}
}

func validRealityConfig() SecurityConfig {
	return SecurityConfig{
		Kind: KindReality,
		Reality: &RealitySettings{
			Target:      "target.example:443",
			ServerNames: []string{"target.example"},
			PrivateKey:  "private-key",
			ShortIDs:    []string{"00112233"},
			Fingerprint: "chrome",
			ServerName:  "target.example",
			PublicKey:   "public-key",
			ShortID:     "00112233",
			SpiderX:     "/",
		},
	}
}

func cloneRealityConfig(config SecurityConfig) SecurityConfig {
	clone := config
	settings := *config.Reality
	settings.ServerNames = append([]string(nil), config.Reality.ServerNames...)
	settings.ShortIDs = append([]string(nil), config.Reality.ShortIDs...)
	clone.Reality = &settings
	return clone
}

func assertJSON(t *testing.T, value RealitySettingsJSON, want string) {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(encoded) != want {
		t.Fatalf("JSON = %s, want %s", encoded, want)
	}
}

func assertRealitySettingsError(t *testing.T, got RealitySettingsJSON, err error, side transport.Side, path, code string) {
	t.Helper()
	if !reflect.DeepEqual(got, RealitySettingsJSON{}) {
		t.Fatalf("output = %#v, want zero output", got)
	}
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	if !errors.Is(err, ErrRenderRealitySettings) {
		t.Fatalf("errors.Is(err, ErrRenderRealitySettings) = false; err=%v", err)
	}
	if gotCode, ok := derr.CodeOf(err); !ok || gotCode != CodeRenderRealitySettings {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", gotCode, ok, CodeRenderRealitySettings)
	}
	if !strings.Contains(err.Error(), "side="+string(side)) ||
		!strings.Contains(err.Error(), "path="+path) ||
		!strings.Contains(err.Error(), "validation_code="+code) {
		t.Fatalf("error = %v, want side=%q path=%q validation_code=%q", err, side, path, code)
	}
}
