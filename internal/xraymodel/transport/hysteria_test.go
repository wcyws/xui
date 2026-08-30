package transport

import (
	"encoding/json"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
)

func TestRenderHysteriaSettingsRendersBothSidesAndNormalizesZeroTimeout(t *testing.T) {
	config := Config{
		Kind: KindHysteria,
		Hysteria: &HysteriaSettings{
			Version:        2,
			UDPIdleTimeout: 0,
		},
	}
	want := HysteriaSettingsJSON{Version: 2, UDPIdleTimeout: 60}

	for _, side := range []Side{SideInbound, SideOutbound} {
		t.Run(string(side), func(t *testing.T) {
			got, err := RenderHysteriaSettings(config, side)
			if err != nil {
				t.Fatalf("RenderHysteriaSettings() error = %v", err)
			}
			if got != want {
				t.Fatalf("RenderHysteriaSettings() = %#v, want %#v", got, want)
			}
		})
	}
}

func TestRenderHysteriaSettingsPreservesValidTimeouts(t *testing.T) {
	for _, timeout := range []uint32{2, 600} {
		t.Run("timeout_"+strconv.FormatUint(uint64(timeout), 10), func(t *testing.T) {
			got, err := RenderHysteriaSettings(
				Config{
					Kind: KindHysteria,
					Hysteria: &HysteriaSettings{
						Version:        2,
						UDPIdleTimeout: timeout,
					},
				},
				SideInbound,
			)
			if err != nil {
				t.Fatalf("RenderHysteriaSettings() error = %v", err)
			}
			if got != (HysteriaSettingsJSON{Version: 2, UDPIdleTimeout: timeout}) {
				t.Fatalf("RenderHysteriaSettings() = %#v, want timeout %d", got, timeout)
			}
		})
	}
}

func TestRenderHysteriaSettingsRejectsValidatorFailuresWithZeroOutput(t *testing.T) {
	tests := []struct {
		name   string
		config Config
		path   string
		code   string
	}{
		{
			name:   "mismatched kind",
			config: Config{Kind: KindRaw, Raw: &RawSettings{}},
			path:   "config.kind",
			code:   CodeKindMismatch,
		},
		{
			name:   "wrong active arm",
			config: Config{Kind: KindHysteria, WS: &WSSettings{}},
			path:   "config.hysteria",
			code:   CodeMissingSettings,
		},
		{
			name: "unsupported version",
			config: Config{
				Kind:     KindHysteria,
				Hysteria: &HysteriaSettings{Version: 1, UDPIdleTimeout: 60},
			},
			path: "config.hysteria.version",
			code: CodeUnsupportedHysteriaVersion,
		},
		{
			name: "invalid timeout",
			config: Config{
				Kind:     KindHysteria,
				Hysteria: &HysteriaSettings{Version: 2, UDPIdleTimeout: 1},
			},
			path: "config.hysteria.udp_idle_timeout",
			code: CodeInvalidHysteriaUDPIdleTimeout,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RenderHysteriaSettings(tc.config, SideInbound)
			assertHysteriaSettingsError(t, got, err, SideInbound, tc.path, tc.code)
		})
	}
}

func TestRenderHysteriaSettingsValidatesBeforeSideFailure(t *testing.T) {
	got, err := RenderHysteriaSettings(Config{Kind: KindHysteria}, Side("invalid"))
	assertHysteriaSettingsError(t, got, err, Side("invalid"), "config.hysteria", CodeMissingSettings)
}

func TestRenderHysteriaSettingsRejectsInvalidSideWithZeroOutput(t *testing.T) {
	config := Config{
		Kind:     KindHysteria,
		Hysteria: &HysteriaSettings{Version: 2, UDPIdleTimeout: 60},
	}
	got, err := RenderHysteriaSettings(config, Side("invalid"))
	assertHysteriaSettingsError(t, got, err, Side("invalid"), "side", CodeUnsupportedHysteriaSide)
}

func TestRenderHysteriaSettingsIsDeterministicAndDoesNotMutateInput(t *testing.T) {
	config := Config{
		Kind:     KindHysteria,
		Hysteria: &HysteriaSettings{Version: 2, UDPIdleTimeout: 60},
	}
	wantConfig := config
	wantSettings := *config.Hysteria

	first, firstErr := RenderHysteriaSettings(config, SideOutbound)
	second, secondErr := RenderHysteriaSettings(config, SideOutbound)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("RenderHysteriaSettings() errors = %v, %v", firstErr, secondErr)
	}
	if first != second {
		t.Fatalf("repeated results differ: first=%#v second=%#v", first, second)
	}
	if !reflect.DeepEqual(config, wantConfig) || *config.Hysteria != wantSettings {
		t.Fatalf("RenderHysteriaSettings() mutated input: got=%#v", config)
	}
}

func TestRenderHysteriaSettingsJSONHasOnlyFrozenFields(t *testing.T) {
	got, err := json.Marshal(HysteriaSettingsJSON{Version: 2, UDPIdleTimeout: 60})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(got) != `{"version":2,"udpIdleTimeout":60}` {
		t.Fatalf("JSON = %s, want {\"version\":2,\"udpIdleTimeout\":60}", got)
	}
}

func assertHysteriaSettingsError(t *testing.T, got HysteriaSettingsJSON, err error, side Side, path, code string) {
	t.Helper()
	if got != (HysteriaSettingsJSON{}) {
		t.Fatalf("output = %#v, want zero output", got)
	}
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	if !errors.Is(err, ErrRenderHysteriaSettings) {
		t.Fatalf("errors.Is(err, ErrRenderHysteriaSettings) = false; err=%v", err)
	}
	if gotCode, ok := derr.CodeOf(err); !ok || gotCode != CodeRenderHysteriaSettings {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", gotCode, ok, CodeRenderHysteriaSettings)
	}
	if !strings.Contains(err.Error(), "side="+string(side)) ||
		!strings.Contains(err.Error(), "path="+path) ||
		!strings.Contains(err.Error(), "validation_code="+code) {
		t.Fatalf("error = %v, want side=%q path=%q validation_code=%q", err, side, path, code)
	}
}
