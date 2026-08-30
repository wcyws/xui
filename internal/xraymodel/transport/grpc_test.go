package transport

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
)

func TestRenderGRPCSettingsRendersAllFieldsAndJSON(t *testing.T) {
	config := Config{
		Kind: KindGRPC,
		GRPC: &GRPCSettings{
			ServiceName:         "grpc-service",
			Authority:           "authority.example",
			MultiMode:           true,
			IdleTimeout:         30,
			HealthCheckTimeout:  15,
			PermitWithoutStream: true,
			InitialWindowsSize:  65536,
			UserAgent:           "xui-agent",
		},
	}

	want := GRPCSettingsJSON{
		ServiceName:         "grpc-service",
		Authority:           "authority.example",
		MultiMode:           true,
		IdleTimeout:         30,
		HealthCheckTimeout:  15,
		PermitWithoutStream: true,
		InitialWindowsSize:  65536,
		UserAgent:           "xui-agent",
	}

	got, err := RenderGRPCSettings(config)
	if err != nil {
		t.Fatalf("RenderGRPCSettings() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("RenderGRPCSettings() = %#v, want %#v", got, want)
	}

	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	wantJSON := `{"serviceName":"grpc-service","authority":"authority.example","multiMode":true,"idle_timeout":30,"health_check_timeout":15,"permit_without_stream":true,"initial_windows_size":65536,"user_agent":"xui-agent"}`
	if string(encoded) != wantJSON {
		t.Fatalf("JSON = %s, want %s", encoded, wantJSON)
	}

	var roundTrip GRPCSettingsJSON
	if err := json.Unmarshal(encoded, &roundTrip); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if !reflect.DeepEqual(roundTrip, got) {
		t.Fatalf("JSON round-trip = %#v, want %#v", roundTrip, got)
	}
}

func TestRenderGRPCSettingsReturnsZeroValueForZeroSettings(t *testing.T) {
	got, err := RenderGRPCSettings(Config{Kind: KindGRPC, GRPC: &GRPCSettings{}})
	if err != nil {
		t.Fatalf("RenderGRPCSettings() error = %v", err)
	}
	if !reflect.DeepEqual(got, GRPCSettingsJSON{}) {
		t.Fatalf("RenderGRPCSettings() = %#v, want zero value", got)
	}
}

func TestRenderGRPCSettingsNormalizesCoreNonPositiveValues(t *testing.T) {
	config := Config{
		Kind: KindGRPC,
		GRPC: &GRPCSettings{
			IdleTimeout:        -1,
			HealthCheckTimeout: 0,
			InitialWindowsSize: -1,
		},
	}
	wantSettings := *config.GRPC

	got, err := RenderGRPCSettings(config)
	if err != nil {
		t.Fatalf("RenderGRPCSettings() error = %v", err)
	}
	if got.IdleTimeout != 0 || got.HealthCheckTimeout != 0 || got.InitialWindowsSize != 0 {
		t.Fatalf("RenderGRPCSettings() = %#v, want all three normalized values zero", got)
	}
	if *config.GRPC != wantSettings {
		t.Fatalf("RenderGRPCSettings() mutated source GRPC settings: got=%#v, want=%#v", *config.GRPC, wantSettings)
	}
}

func TestRenderGRPCSettingsRejectsValidatorFailuresWithZeroOutput(t *testing.T) {
	tests := []struct {
		name   string
		config Config
		path   string
		code   string
	}{
		{
			name:   "wrong kind and arm",
			config: Config{Kind: KindWS, WS: &WSSettings{}},
			path:   "config.kind",
			code:   CodeKindMismatch,
		},
		{
			name:   "missing matching arm",
			config: Config{Kind: KindGRPC},
			path:   "config.grpc",
			code:   CodeMissingSettings,
		},
		{
			name: "multiple arms",
			config: Config{
				Kind: KindGRPC,
				GRPC: &GRPCSettings{},
				WS:   &WSSettings{},
			},
			path: "config",
			code: CodeMultipleSettings,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RenderGRPCSettings(tc.config)
			assertGRPCSettingsError(t, got, err, tc.path, tc.code)
		})
	}
}

func TestRenderGRPCSettingsValidatesBeforeReadingSettings(t *testing.T) {
	got, err := RenderGRPCSettings(Config{Kind: KindGRPC})
	assertGRPCSettingsError(t, got, err, "config.grpc", CodeMissingSettings)
}

func TestRenderGRPCSettingsIsDeterministicAndDoesNotMutateInput(t *testing.T) {
	config := Config{
		Kind: KindGRPC,
		GRPC: &GRPCSettings{
			ServiceName:         "/xui",
			Authority:           "authority.example",
			MultiMode:           true,
			IdleTimeout:         30,
			HealthCheckTimeout:  15,
			PermitWithoutStream: true,
			InitialWindowsSize:  65536,
			UserAgent:           "xui-agent",
		},
	}
	wantConfig := config
	wantSettings := *config.GRPC

	first, firstErr := RenderGRPCSettings(config)
	second, secondErr := RenderGRPCSettings(config)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("RenderGRPCSettings() errors = %v, %v", firstErr, secondErr)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated results differ: first=%#v second=%#v", first, second)
	}
	if !reflect.DeepEqual(config, wantConfig) || *config.GRPC != wantSettings {
		t.Fatalf("RenderGRPCSettings() mutated input: got=%#v", config)
	}
}

func assertGRPCSettingsError(t *testing.T, got GRPCSettingsJSON, err error, path, code string) {
	t.Helper()
	if !reflect.DeepEqual(got, GRPCSettingsJSON{}) {
		t.Fatalf("output = %#v, want zero output", got)
	}
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	if !errors.Is(err, ErrRenderGRPCSettings) {
		t.Fatalf("errors.Is(err, ErrRenderGRPCSettings) = false; err=%v", err)
	}
	if gotCode, ok := derr.CodeOf(err); !ok || gotCode != CodeRenderGRPCSettings {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", gotCode, ok, CodeRenderGRPCSettings)
	}
	var domainErr *derr.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("errors.As(err, *DomainError) = false; err=%v", err)
	}
	if domainErr.Code != CodeRenderGRPCSettings {
		t.Fatalf("DomainError.Code = %q, want %q", domainErr.Code, CodeRenderGRPCSettings)
	}
	if !hasGRPCSettingsContext(domainErr, "path", path) ||
		!hasGRPCSettingsContext(domainErr, "validation_code", code) {
		t.Fatalf("DomainError.Context = %#v, want path=%q validation_code=%q", domainErr.Context, path, code)
	}
	if strings.Contains(err.Error(), "serviceName=") || strings.Contains(err.Error(), "user_agent=") {
		t.Fatalf("error = %v, must not contain partial settings", err)
	}
	if !strings.Contains(err.Error(), "path="+path) ||
		!strings.Contains(err.Error(), "validation_code="+code) {
		t.Fatalf("error = %v, want path=%q validation_code=%q", err, path, code)
	}
}

func hasGRPCSettingsContext(err *derr.DomainError, key, value string) bool {
	for _, pair := range err.Context {
		if pair.Key == key && pair.Value == value {
			return true
		}
	}
	return false
}
