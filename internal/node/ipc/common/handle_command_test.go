package common

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

func TestCommandRegistryHandleCommandDispatchesOneRequestAndCloses(t *testing.T) {
	registry := NewCommandRegistry()
	request := []byte(`{"schema_version":"command.xui/v1","request_id":"req-1","command":"agent.health","payload":{}}`)
	var gotRequest []byte
	if err := registry.RegisterCommand("agent.health", func(_ context.Context, raw []byte) ([]byte, error) {
		gotRequest = append([]byte(nil), raw...)
		return []byte(`{"healthy":true}`), nil
	}); err != nil {
		t.Fatalf("RegisterCommand() error = %v", err)
	}

	response := executeCommand(t, registry, request)

	if string(gotRequest) != string(request) {
		t.Fatalf("handler request = %q, want %q", gotRequest, request)
	}
	wantResponse := "{\"type\":\"response\",\"request_id\":\"req-1\",\"ok\":true,\"data\":{\"healthy\":true}}\n"
	if string(response) != wantResponse {
		t.Fatalf("response = %q, want %q", response, wantResponse)
	}
	if bytes.Count(response, []byte{'\n'}) != 1 || !bytes.HasSuffix(response, []byte{'\n'}) {
		t.Fatalf("response framing = %q, want exactly one terminating newline", response)
	}
}

func TestCommandRegistryHandleCommandDispatchesRealAgentHealthHandler(t *testing.T) {
	registry := NewCommandRegistry()
	wantHealth := command.AgentHealth{
		UptimeSeconds:  42,
		GoroutineCount: 7,
		DBHealthy:      true,
		CoreType:       "xray",
		CoreHealthy:    true,
	}
	providerCalls := 0
	if err := registry.RegisterCommand("agent.health", NewAgentHealthHandler(func(context.Context) (command.AgentHealth, error) {
		providerCalls++
		return wantHealth, nil
	})); err != nil {
		t.Fatalf("RegisterCommand() error = %v", err)
	}

	response := executeCommand(t, registry, []byte(`{"schema_version":"command.xui/v1","request_id":"req-health","command":"agent.health","payload":{}}`))
	var got command.CommandResponse
	decodeResponse(t, response, &got)
	if got.Type != command.ResponseType {
		t.Fatalf("response type = %q, want %q", got.Type, command.ResponseType)
	}
	if got.RequestID != "req-health" {
		t.Fatalf("request_id = %q, want req-health", got.RequestID)
	}
	if !got.OK || got.Error != nil {
		t.Fatalf("response = %+v, want unary success", got)
	}
	var gotHealth command.AgentHealth
	if err := json.Unmarshal(got.Data, &gotHealth); err != nil {
		t.Fatalf("json.Unmarshal(data) error = %v; data = %q", err, got.Data)
	}
	if gotHealth != wantHealth {
		t.Fatalf("health = %+v, want %+v", gotHealth, wantHealth)
	}
	if providerCalls != 1 {
		t.Fatalf("provider calls = %d, want 1", providerCalls)
	}
}

func TestCommandRegistryHandleCommandMapsNilSuccessToJSONNull(t *testing.T) {
	registry := NewCommandRegistry()
	if err := registry.RegisterCommand("snapshot", func(context.Context, []byte) ([]byte, error) {
		return nil, nil
	}); err != nil {
		t.Fatalf("RegisterCommand() error = %v", err)
	}

	response := executeCommand(t, registry, []byte(`{"schema_version":"command.xui/v1","request_id":"req-null","command":"snapshot","payload":{}}`))
	if got, want := string(response), "{\"type\":\"response\",\"request_id\":\"req-null\",\"ok\":true,\"data\":null}\n"; got != want {
		t.Fatalf("response = %q, want %q", got, want)
	}
}

func TestCommandRegistryHandleCommandRedactsDomainError(t *testing.T) {
	registry := NewCommandRegistry()
	if err := registry.RegisterCommand("deploy.apply", func(context.Context, []byte) ([]byte, error) {
		return []byte(`{"partial":"safe receipt"}`), derrors.New("node.test_failure", "safe message").
			WithOp("secret.internal.operation").
			WithContext("reason", "safe context").
			WithWrap(errors.New("secret cause"))
	}); err != nil {
		t.Fatalf("RegisterCommand() error = %v", err)
	}

	response := executeCommand(t, registry, []byte(`{"schema_version":"command.xui/v1","request_id":"req-domain","command":"deploy.apply","payload":{}}`))
	var got command.CommandResponse
	decodeResponse(t, response, &got)
	if got.OK {
		t.Fatal("response ok = true, want false")
	}
	if got.Error == nil {
		t.Fatal("response error = nil")
	}
	if got.Error.Code != "node.test_failure" || got.Error.Message != "safe message" {
		t.Fatalf("response error = %+v, want code/message only from DomainError", got.Error)
	}
	if len(got.Error.Context) != 1 || got.Error.Context[0] != (derrors.KeyValue{Key: "reason", Value: "safe context"}) {
		t.Fatalf("response context = %+v, want safe context", got.Error.Context)
	}
	if string(got.Data) != `{"partial":"safe receipt"}` {
		t.Fatalf("partial data lost: %s", got.Data)
	}
	for _, secret := range []string{"secret.internal.operation", "secret cause"} {
		if strings.Contains(string(response), secret) {
			t.Fatalf("response leaked %q: %s", secret, response)
		}
	}
}

func TestCommandRegistryHandleCommandRedactsOrdinaryError(t *testing.T) {
	registry := NewCommandRegistry()
	if err := registry.RegisterCommand("slot.list", func(context.Context, []byte) ([]byte, error) {
		return nil, errors.New("ordinary-secret")
	}); err != nil {
		t.Fatalf("RegisterCommand() error = %v", err)
	}

	response := executeCommand(t, registry, []byte(`{"schema_version":"command.xui/v1","request_id":"req-ordinary","command":"slot.list","payload":{}}`))
	var got command.CommandResponse
	decodeResponse(t, response, &got)
	if got.Error == nil || got.Error.Code != "internal" || got.Error.Message != "internal error" {
		t.Fatalf("response error = %+v, want generic internal error", got.Error)
	}
	if strings.Contains(string(response), "ordinary-secret") {
		t.Fatalf("response leaked ordinary error: %s", response)
	}
	if got.Data != nil {
		t.Fatalf("nil failure response gained data: %s", got.Data)
	}
}

func TestCommandRegistryHandleCommandRejectsInvalidRequests(t *testing.T) {
	cases := []struct {
		name      string
		request   string
		wantID    string
		wantField string
	}{
		{
			name:      "malformed JSON has no recoverable ID",
			request:   `{"request_id":"req-hidden"`,
			wantField: "",
		},
		{
			name:      "missing schema version",
			request:   `{"request_id":"req-version","command":"snapshot","payload":{}}`,
			wantID:    "req-version",
			wantField: "schema_version",
		},
		{
			name:      "missing request ID",
			request:   `{"schema_version":"command.xui/v1","command":"snapshot","payload":{}}`,
			wantField: "request_id",
		},
		{
			name:      "empty request ID",
			request:   `{"schema_version":"command.xui/v1","request_id":"","command":"snapshot","payload":{}}`,
			wantField: "request_id",
		},
		{
			name:      "missing command",
			request:   `{"schema_version":"command.xui/v1","request_id":"req-command","payload":{}}`,
			wantID:    "req-command",
			wantField: "command",
		},
		{
			name:      "missing payload",
			request:   `{"schema_version":"command.xui/v1","request_id":"req-payload","command":"snapshot"}`,
			wantID:    "req-payload",
			wantField: "payload",
		},
		{
			name:    "invalid field type preserves recoverable ID",
			request: `{"schema_version":1,"request_id":"req-type","command":"snapshot","payload":{}}`,
			wantID:  "req-type",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			registry := NewCommandRegistry()
			called := false
			if err := registry.RegisterCommand("snapshot", func(context.Context, []byte) ([]byte, error) {
				called = true
				return []byte(`{"should":"not run"}`), nil
			}); err != nil {
				t.Fatalf("RegisterCommand() error = %v", err)
			}

			response := executeCommand(t, registry, []byte(tc.request))
			var got command.CommandResponse
			decodeResponse(t, response, &got)
			if got.OK || got.Error == nil {
				t.Fatalf("response = %+v, want invalid-request failure", got)
			}
			if got.RequestID != tc.wantID {
				t.Fatalf("request_id = %q, want %q", got.RequestID, tc.wantID)
			}
			if got.Error.Code != CodeCommandRequestInvalid {
				t.Fatalf("error code = %q, want %q", got.Error.Code, CodeCommandRequestInvalid)
			}
			if tc.wantField != "" && !hasContext(got.Error.Context, "field", tc.wantField) {
				t.Fatalf("error context = %+v, want field %q", got.Error.Context, tc.wantField)
			}
			if bytes.Contains(response, []byte(`"data"`)) {
				t.Fatalf("failure response contains data: %s", response)
			}
			if called {
				t.Fatal("handler called for invalid request")
			}
		})
	}
}

func TestCommandRegistryHandleCommandPreservesVersionErrorIdentity(t *testing.T) {
	registry := NewCommandRegistry()
	response := executeCommand(t, registry, []byte(`{"schema_version":"command.xui/v0","request_id":"req-version","command":"snapshot","payload":{}}`))
	var got command.CommandResponse
	decodeResponse(t, response, &got)
	if got.OK || got.Error == nil {
		t.Fatalf("response = %+v, want version failure", got)
	}
	if got.RequestID != "req-version" {
		t.Fatalf("request_id = %q, want req-version", got.RequestID)
	}
	if got.Error.Code != CodeCommandVersionUnsupported {
		t.Fatalf("error code = %q, want %q", got.Error.Code, CodeCommandVersionUnsupported)
	}
	if !hasContext(got.Error.Context, "schema_version", "command.xui/v0") {
		t.Fatalf("error context = %+v, want rejected schema version", got.Error.Context)
	}
}

func TestCommandRegistryHandleCommandReportsExactRegistryMiss(t *testing.T) {
	registry := NewCommandRegistry()
	if err := registry.RegisterCommand("agent.health", func(context.Context, []byte) ([]byte, error) {
		return []byte(`null`), nil
	}); err != nil {
		t.Fatalf("RegisterCommand() error = %v", err)
	}

	response := executeCommand(t, registry, []byte(`{"schema_version":"command.xui/v1","request_id":"req-miss","command":"Agent.Health","payload":{}}`))
	var got command.CommandResponse
	decodeResponse(t, response, &got)
	if got.OK || got.Error == nil {
		t.Fatalf("response = %+v, want command-not-found failure", got)
	}
	if got.Error.Code != CodeCommandNotFound {
		t.Fatalf("error code = %q, want %q", got.Error.Code, CodeCommandNotFound)
	}
	if !hasContext(got.Error.Context, "command", "Agent.Health") {
		t.Fatalf("error context = %+v, want exact command name", got.Error.Context)
	}
}

func TestCommandRegistryHandleCommandRecoversHandlerPanic(t *testing.T) {
	registry := NewCommandRegistry()
	if err := registry.RegisterCommand("slot.activate", func(context.Context, []byte) ([]byte, error) {
		panic("panic-secret")
	}); err != nil {
		t.Fatalf("RegisterCommand() error = %v", err)
	}

	response := executeCommand(t, registry, []byte(`{"schema_version":"command.xui/v1","request_id":"req-panic","command":"slot.activate","payload":{}}`))
	var got command.CommandResponse
	decodeResponse(t, response, &got)
	if got.OK || got.Error == nil {
		t.Fatalf("response = %+v, want panic failure", got)
	}
	if got.Error.Code != CodeCommandPanic {
		t.Fatalf("error code = %q, want %q", got.Error.Code, CodeCommandPanic)
	}
	if got.Error.Message != "command handler panicked" {
		t.Fatalf("error message = %q, want stable panic message", got.Error.Message)
	}
	if strings.Contains(string(response), "panic-secret") {
		t.Fatalf("response leaked panic value: %s", response)
	}
}

func TestCommandRegistryHandleCommandRejectsInvalidHandlerJSON(t *testing.T) {
	registry := NewCommandRegistry()
	if err := registry.RegisterCommand("state.export", func(context.Context, []byte) ([]byte, error) {
		return []byte(`{"secret":"invalid-handler-json`), nil
	}); err != nil {
		t.Fatalf("RegisterCommand() error = %v", err)
	}

	response := executeCommand(t, registry, []byte(`{"schema_version":"command.xui/v1","request_id":"req-json","command":"state.export","payload":{}}`))
	var got command.CommandResponse
	decodeResponse(t, response, &got)
	if got.OK || got.Error == nil {
		t.Fatalf("response = %+v, want invalid-handler-json failure", got)
	}
	if got.Error.Code != "internal" || got.Error.Message != "internal error" {
		t.Fatalf("error = %+v, want generic internal error", got.Error)
	}
	if strings.Contains(string(response), "invalid-handler-json") || strings.Contains(string(response), "secret") {
		t.Fatalf("response leaked handler output: %s", response)
	}
}

func hasContext(context []derrors.KeyValue, wantKey, wantValue string) bool {
	for _, pair := range context {
		if pair.Key == wantKey && pair.Value == wantValue {
			return true
		}
	}
	return false
}

func executeCommand(t *testing.T, registry *CommandRegistry, request []byte) []byte {
	t.Helper()
	server, client := net.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- registry.HandleCommand(server)
	}()

	if _, err := client.Write(append(request, '\n')); err != nil {
		t.Fatalf("client.Write() error = %v", err)
	}
	response, err := io.ReadAll(client)
	if err != nil {
		t.Fatalf("io.ReadAll() error = %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("client.Close() error = %v", err)
	}
	if err := <-done; err != nil {
		t.Fatalf("HandleCommand() error = %v", err)
	}
	return response
}

func decodeResponse(t *testing.T, raw []byte, response *command.CommandResponse) {
	t.Helper()
	if err := json.Unmarshal(bytes.TrimSuffix(raw, []byte{'\n'}), response); err != nil {
		t.Fatalf("json.Unmarshal(response) error = %v; raw = %q", err, raw)
	}
}
