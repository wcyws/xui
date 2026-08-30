package transport

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
)

func TestRenderXHTTPSettingsRendersBothSidesAndNormalizesEmptyMode(t *testing.T) {
	config := Config{Kind: KindXHTTP, XHTTP: &XHTTPSettings{}}
	want := XHTTPSettingsJSON{Mode: "auto"}

	for _, side := range []Side{SideInbound, SideOutbound} {
		t.Run(string(side), func(t *testing.T) {
			got, err := RenderXHTTPSettings(config, side)
			if err != nil {
				t.Fatalf("RenderXHTTPSettings() error = %v", err)
			}
			if got != want {
				t.Fatalf("RenderXHTTPSettings() = %#v, want %#v", got, want)
			}
		})
	}
}

func TestRenderXHTTPSettingsPreservesExplicitModes(t *testing.T) {
	for _, mode := range []string{"auto", "packet-up", "stream-up", "stream-one"} {
		t.Run(mode, func(t *testing.T) {
			got, err := RenderXHTTPSettings(
				Config{Kind: KindXHTTP, XHTTP: &XHTTPSettings{Mode: mode}},
				SideInbound,
			)
			if err != nil {
				t.Fatalf("RenderXHTTPSettings() error = %v", err)
			}
			if got != (XHTTPSettingsJSON{Mode: mode}) {
				t.Fatalf("RenderXHTTPSettings() = %#v, want mode %q", got, mode)
			}
		})
	}
}

func TestRenderXHTTPSettingsRejectsValidatorFailureWithZeroOutput(t *testing.T) {
	tests := []struct {
		name   string
		config Config
		path   string
		code   string
	}{
		{
			name:   "missing matching settings arm",
			config: Config{Kind: KindXHTTP},
			path:   "config.xhttp",
			code:   CodeMissingSettings,
		},
		{
			name:   "unsupported mode",
			config: Config{Kind: KindXHTTP, XHTTP: &XHTTPSettings{Mode: "invalid"}},
			path:   "config.xhttp.mode",
			code:   CodeUnsupportedXHTTPMode,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RenderXHTTPSettings(tc.config, SideInbound)
			assertXHTTPSettingsError(t, got, err, SideInbound, tc.path, tc.code)
		})
	}
}

func TestRenderXHTTPSettingsRejectsInvalidSideWithZeroOutput(t *testing.T) {
	got, err := RenderXHTTPSettings(
		Config{Kind: KindXHTTP, XHTTP: &XHTTPSettings{Mode: "stream-up"}},
		Side("invalid"),
	)
	assertXHTTPSettingsError(t, got, err, Side("invalid"), "side", CodeUnsupportedXHTTPSide)
}

func TestRenderXHTTPSettingsValidatesBeforeSideFailure(t *testing.T) {
	got, err := RenderXHTTPSettings(Config{Kind: KindXHTTP}, Side("invalid"))
	assertXHTTPSettingsError(t, got, err, Side("invalid"), "config.xhttp", CodeMissingSettings)
}

func TestRenderXHTTPSettingsIsDeterministicAndDoesNotMutateInput(t *testing.T) {
	config := Config{Kind: KindXHTTP, XHTTP: &XHTTPSettings{Mode: "stream-one"}}
	wantConfig := config
	wantSettings := *config.XHTTP

	first, firstErr := RenderXHTTPSettings(config, SideOutbound)
	second, secondErr := RenderXHTTPSettings(config, SideOutbound)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("RenderXHTTPSettings() errors = %v, %v", firstErr, secondErr)
	}
	if first != second {
		t.Fatalf("repeated results differ: first=%#v second=%#v", first, second)
	}
	if !reflect.DeepEqual(config, wantConfig) || *config.XHTTP != wantSettings {
		t.Fatalf("RenderXHTTPSettings() mutated input: got=%#v", config)
	}
}

func TestRenderXHTTPSettingsJSONHasOnlyMode(t *testing.T) {
	got, err := json.Marshal(XHTTPSettingsJSON{Mode: "auto"})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(got) != `{"mode":"auto"}` {
		t.Fatalf("JSON = %s, want {\"mode\":\"auto\"}", got)
	}
}

func assertXHTTPSettingsError(t *testing.T, got XHTTPSettingsJSON, err error, side Side, path, code string) {
	t.Helper()
	if got != (XHTTPSettingsJSON{}) {
		t.Fatalf("output = %#v, want zero output", got)
	}
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	if !errors.Is(err, ErrRenderXHTTPSettings) {
		t.Fatalf("errors.Is(err, ErrRenderXHTTPSettings) = false; err=%v", err)
	}
	if gotCode, ok := derr.CodeOf(err); !ok || gotCode != CodeRenderXHTTPSettings {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", gotCode, ok, CodeRenderXHTTPSettings)
	}
	if !strings.Contains(err.Error(), "side="+string(side)) ||
		!strings.Contains(err.Error(), "path="+path) ||
		!strings.Contains(err.Error(), "validation_code="+code) {
		t.Fatalf("error = %v, want side=%q path=%q validation_code=%q", err, side, path, code)
	}
}
