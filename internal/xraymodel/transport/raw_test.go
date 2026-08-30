package transport

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
)

func TestRenderRawSettingsReturnsZeroValueAndEmptyJSON(t *testing.T) {
	config := Config{Kind: KindRaw, Raw: &RawSettings{}}

	got, err := RenderRawSettings(config)
	if err != nil {
		t.Fatalf("RenderRawSettings() error = %v", err)
	}
	if got != (RawSettingsJSON{}) {
		t.Fatalf("RenderRawSettings() = %#v, want zero value", got)
	}

	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(encoded) != `{}` {
		t.Fatalf("JSON = %s, want {}", encoded)
	}
}

func TestRenderRawSettingsRejectsValidatorFailuresWithZeroOutput(t *testing.T) {
	tests := []struct {
		name   string
		config Config
		path   string
		code   string
	}{
		{
			name:   "mismatched kind",
			config: Config{Kind: KindWS, Raw: &RawSettings{}},
			path:   "config.kind",
			code:   CodeKindMismatch,
		},
		{
			name:   "missing matching arm",
			config: Config{Kind: KindRaw},
			path:   "config.raw",
			code:   CodeMissingSettings,
		},
		{
			name: "multiple settings arms",
			config: Config{
				Kind: KindRaw,
				Raw:  &RawSettings{},
				WS:   &WSSettings{},
			},
			path: "config",
			code: CodeMultipleSettings,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RenderRawSettings(tc.config)
			assertRawSettingsError(t, got, err, tc.path, tc.code)
		})
	}
}

func TestRenderRawSettingsIsDeterministicAndDoesNotMutateInput(t *testing.T) {
	config := Config{Kind: KindRaw, Raw: &RawSettings{}}
	wantConfig := config
	wantSettings := *config.Raw

	first, firstErr := RenderRawSettings(config)
	second, secondErr := RenderRawSettings(config)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("RenderRawSettings() errors = %v, %v", firstErr, secondErr)
	}
	if first != second {
		t.Fatalf("repeated results differ: first=%#v second=%#v", first, second)
	}
	if !reflect.DeepEqual(config, wantConfig) || *config.Raw != wantSettings {
		t.Fatalf("RenderRawSettings() mutated input: got=%#v", config)
	}
}

func assertRawSettingsError(t *testing.T, got RawSettingsJSON, err error, path, code string) {
	t.Helper()
	if got != (RawSettingsJSON{}) {
		t.Fatalf("output = %#v, want zero output", got)
	}
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	if !errors.Is(err, ErrRenderRawSettings) {
		t.Fatalf("errors.Is(err, ErrRenderRawSettings) = false; err=%v", err)
	}
	if gotCode, ok := derr.CodeOf(err); !ok || gotCode != CodeRenderRawSettings {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", gotCode, ok, CodeRenderRawSettings)
	}
	if !strings.Contains(err.Error(), "path="+path) ||
		!strings.Contains(err.Error(), "validation_code="+code) {
		t.Fatalf("error = %v, want path=%q validation_code=%q", err, path, code)
	}
}
