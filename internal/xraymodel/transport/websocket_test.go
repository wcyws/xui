package transport

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
)

func TestRenderWebSocketSettingsRendersAllFieldsAndJSON(t *testing.T) {
	config := Config{
		Kind: KindWS,
		WS: &WSSettings{
			Host:                "example.com",
			Path:                "/websocket",
			Headers:             map[string]string{"Host": "example.com", "X-Test": "value"},
			AcceptProxyProtocol: true,
			HeartbeatPeriod:     30,
		},
	}
	want := WebSocketSettingsJSON{
		Host:                "example.com",
		Path:                "/websocket",
		Headers:             map[string]string{"Host": "example.com", "X-Test": "value"},
		AcceptProxyProtocol: true,
		HeartbeatPeriod:     30,
	}

	got, err := RenderWebSocketSettings(config)
	if err != nil {
		t.Fatalf("RenderWebSocketSettings() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("RenderWebSocketSettings() = %#v, want %#v", got, want)
	}

	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(encoded) != `{"host":"example.com","path":"/websocket","headers":{"Host":"example.com","X-Test":"value"},"acceptProxyProtocol":true,"heartbeatPeriod":30}` {
		t.Fatalf("JSON = %s, want all five WebSocket fields", encoded)
	}

	var roundTrip WebSocketSettingsJSON
	if err := json.Unmarshal(encoded, &roundTrip); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if !reflect.DeepEqual(roundTrip, got) {
		t.Fatalf("JSON round-trip = %#v, want %#v", roundTrip, got)
	}
}

func TestRenderWebSocketSettingsReturnsZeroValueForZeroSettings(t *testing.T) {
	got, err := RenderWebSocketSettings(Config{Kind: KindWS, WS: &WSSettings{}})
	if err != nil {
		t.Fatalf("RenderWebSocketSettings() error = %v", err)
	}
	if !reflect.DeepEqual(got, WebSocketSettingsJSON{}) {
		t.Fatalf("RenderWebSocketSettings() = %#v, want zero value", got)
	}
}

func TestRenderWebSocketSettingsRejectsValidatorFailuresWithZeroOutput(t *testing.T) {
	tests := []struct {
		name   string
		config Config
		path   string
		code   string
	}{
		{
			name:   "missing matching arm with wrong settings arm",
			config: Config{Kind: KindWS, Raw: &RawSettings{}},
			path:   "config.ws",
			code:   CodeMissingSettings,
		},
		{
			name:   "missing matching settings arm",
			config: Config{Kind: KindWS},
			path:   "config.ws",
			code:   CodeMissingSettings,
		},
		{
			name: "multiple settings arms",
			config: Config{
				Kind: KindWS,
				WS:   &WSSettings{},
				Raw:  &RawSettings{},
			},
			path: "config",
			code: CodeMultipleSettings,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RenderWebSocketSettings(tc.config)
			assertWebSocketSettingsError(t, got, err, tc.path, tc.code)
		})
	}
}

func TestRenderWebSocketSettingsIsDeterministicAndDoesNotMutateInput(t *testing.T) {
	config := Config{
		Kind: KindWS,
		WS: &WSSettings{
			Host:                "example.com",
			Path:                "/ws",
			Headers:             map[string]string{"host": "example.com", "X-Test": "value"},
			AcceptProxyProtocol: true,
			HeartbeatPeriod:     15,
		},
	}
	wantConfig := Config{
		Kind: config.Kind,
		WS: &WSSettings{
			Host:                config.WS.Host,
			Path:                config.WS.Path,
			Headers:             map[string]string{"host": "example.com", "X-Test": "value"},
			AcceptProxyProtocol: config.WS.AcceptProxyProtocol,
			HeartbeatPeriod:     config.WS.HeartbeatPeriod,
		},
	}

	first, firstErr := RenderWebSocketSettings(config)
	second, secondErr := RenderWebSocketSettings(config)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("RenderWebSocketSettings() errors = %v, %v", firstErr, secondErr)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated results differ: first=%#v second=%#v", first, second)
	}
	if !reflect.DeepEqual(config, wantConfig) {
		t.Fatalf("RenderWebSocketSettings() mutated input: got=%#v", config)
	}
}

func assertWebSocketSettingsError(t *testing.T, got WebSocketSettingsJSON, err error, path, code string) {
	t.Helper()
	if !reflect.DeepEqual(got, WebSocketSettingsJSON{}) {
		t.Fatalf("output = %#v, want zero output", got)
	}
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	if !errors.Is(err, ErrRenderWebSocketSettings) {
		t.Fatalf("errors.Is(err, ErrRenderWebSocketSettings) = false; err=%v", err)
	}
	if gotCode, ok := derr.CodeOf(err); !ok || gotCode != CodeRenderWebSocketSettings {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", gotCode, ok, CodeRenderWebSocketSettings)
	}
	if strings.Contains(err.Error(), "host=") || strings.Contains(err.Error(), "headers=") {
		t.Fatalf("error = %v, must not contain partial settings", err)
	}
	if !strings.Contains(err.Error(), "path="+path) ||
		!strings.Contains(err.Error(), "validation_code="+code) {
		t.Fatalf("error = %v, want path=%q validation_code=%q", err, path, code)
	}
}
