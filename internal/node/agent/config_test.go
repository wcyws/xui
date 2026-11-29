package agent

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

func TestLoadAgentConfigReadsRealFileWithDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	before := []byte(`{"core":{"type":"xray","api_address":"127.0.0.1:10085"}}`)
	if err := os.WriteFile(path, before, 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	beforeInfo, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat config before load: %v", err)
	}

	got, err := loadAgentConfigFile(path)
	if err != nil {
		t.Fatalf("loadAgentConfigFile() error = %v", err)
	}

	want := AgentConfig{
		TrafficInterval: 5 * time.Second,
		StateDBPath:     "/var/lib/xui/state.db",
		IPCSocketPath:   "/run/xui/agent.sock",
		Core: AgentCoreConfig{
			Type:       "xray",
			APIAddress: "127.0.0.1:10085",
		},
	}
	if got != want {
		t.Fatalf("loaded config = %#v, want %#v", got, want)
	}

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read config after load: %v", err)
	}
	if string(after) != string(before) {
		t.Fatalf("config contents changed from %q to %q", before, after)
	}
	afterInfo, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat config after load: %v", err)
	}
	if afterInfo.Mode().Perm() != beforeInfo.Mode().Perm() {
		t.Fatalf("config mode changed from %o to %o", beforeInfo.Mode().Perm(), afterInfo.Mode().Perm())
	}
}

func TestLoadAgentConfigAcceptsExplicitValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	contents := []byte(`{
		"traffic_interval":"250ms",
		"state_db_path":"/srv/xui/state.db",
		"ipc_socket_path":"/srv/xui/agent.sock",
		"core":{"type":"xray","api_address":"[::1]:10085"}
	}`)
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	got, err := loadAgentConfigFile(path)
	if err != nil {
		t.Fatalf("loadAgentConfigFile() error = %v", err)
	}
	want := AgentConfig{
		TrafficInterval: 250 * time.Millisecond,
		StateDBPath:     "/srv/xui/state.db",
		IPCSocketPath:   "/srv/xui/agent.sock",
		Core: AgentCoreConfig{
			Type:       "xray",
			APIAddress: "[::1]:10085",
		},
	}
	if got != want {
		t.Fatalf("loaded config = %#v, want %#v", got, want)
	}
}

func TestLoadAgentConfigRejectsInvalidFilesWithStableContext(t *testing.T) {
	validCore := `"core":{"type":"xray","api_address":"127.0.0.1:10085"}`
	cases := []struct {
		name      string
		contents  string
		wantField string
		secret    string
	}{
		{name: "unknown root field", contents: `{"unknown_secret":"do-not-log",` + validCore + `}`, wantField: "unknown_secret", secret: "do-not-log"},
		{name: "unknown core field", contents: `{"core":{"type":"xray","api_address":"127.0.0.1:10085","future_secret":"do-not-log"}}`, wantField: "core.future_secret", secret: "do-not-log"},
		{name: "missing core", contents: `{}`, wantField: "core"},
		{name: "missing core type", contents: `{"core":{"api_address":"127.0.0.1:10085"}}`, wantField: "core.type"},
		{name: "missing API address", contents: `{"core":{"type":"xray"}}`, wantField: "core.api_address"},
		{name: "invalid duration", contents: `{"traffic_interval":"super-secret-duration",` + validCore + `}`, wantField: "traffic_interval", secret: "super-secret-duration"},
		{name: "non-positive duration", contents: `{"traffic_interval":"0s",` + validCore + `}`, wantField: "traffic_interval"},
		{name: "empty state path", contents: `{"state_db_path":"",` + validCore + `}`, wantField: "state_db_path"},
		{name: "empty IPC path", contents: `{"ipc_socket_path":" ",` + validCore + `}`, wantField: "ipc_socket_path"},
		{name: "unsupported core", contents: `{"core":{"type":"unsupported","api_address":"127.0.0.1:10085"}}`, wantField: "core.type"},
		{name: "non-loopback API", contents: `{"core":{"type":"xray","api_address":"0.0.0.0:10085"}}`, wantField: "core.api_address"},
		{name: "missing API port", contents: `{"core":{"type":"xray","api_address":"127.0.0.1"}}`, wantField: "core.api_address"},
		{name: "invalid API port", contents: `{"core":{"type":"xray","api_address":"127.0.0.1:0"}}`, wantField: "core.api_address"},
		{name: "null duration", contents: `{"traffic_interval":null,` + validCore + `}`, wantField: "traffic_interval"},
		{name: "null core", contents: `{"core":null}`, wantField: "core"},
		{name: "trailing JSON", contents: `{` + validCore + `}{}`, wantField: ""},
		{name: "malformed JSON", contents: `{` + validCore, wantField: ""},
		{name: "non-object root", contents: `[]`, wantField: ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(tc.contents), 0o600); err != nil {
				t.Fatalf("write config: %v", err)
			}

			_, err := loadAgentConfigFile(path)
			assertAgentConfigFailure(t, err, path, tc.wantField, tc.secret)
		})
	}
}

func TestLoadAgentConfigRejectsMissingAndUnreadableFiles(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.json")
	_, err := loadAgentConfigFile(missing)
	assertAgentConfigFailure(t, err, missing, "", "")
	var pathErr *os.PathError
	if !errors.As(err, &pathErr) {
		t.Fatalf("missing file cause = %T, want *os.PathError", err)
	}

	directory := filepath.Join(t.TempDir(), "config.json")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatalf("create unreadable-file directory: %v", err)
	}
	_, err = loadAgentConfigFile(directory)
	assertAgentConfigFailure(t, err, directory, "", "")
	if !errors.As(err, &pathErr) {
		t.Fatalf("directory read cause = %T, want *os.PathError", err)
	}
}

func TestLoadAgentConfigEventsDoNotIncludeConfigurationValues(t *testing.T) {
	var output strings.Builder
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	path := filepath.Join(t.TempDir(), "config.json")
	secret := "super-secret-duration"
	contents := fmt.Sprintf(`{"traffic_interval":%q,"core":{"type":"xray","api_address":"127.0.0.1:10085"}}`, secret)
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	_, err := loadAgentConfigFile(path)
	assertAgentConfigFailure(t, err, path, "traffic_interval", secret)
	if strings.Contains(err.Error(), secret) || strings.Contains(output.String(), secret) {
		t.Fatalf("configuration value leaked in error/log: error=%q log=%q", err, output.String())
	}

	output.Reset()
	valid := fmt.Sprintf(`{"traffic_interval":"5s","core":{"type":"xray","api_address":%q}}`, "127.0.0.1:10085")
	if err := os.WriteFile(path, []byte(valid), 0o600); err != nil {
		t.Fatalf("rewrite valid config: %v", err)
	}
	if _, err := loadAgentConfigFile(path); err != nil {
		t.Fatalf("valid load error = %v", err)
	}
	if !strings.Contains(output.String(), EventAgentConfigLoaded) {
		t.Fatalf("success event missing from %q", output.String())
	}
	if strings.Contains(output.String(), "127.0.0.1:10085") {
		t.Fatalf("success event leaked API address: %q", output.String())
	}
}

func assertAgentConfigFailure(t *testing.T, err error, path, wantField, secret string) *derrors.DomainError {
	t.Helper()
	if err == nil {
		t.Fatal("loadAgentConfigFile() error = nil")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error type = %T, want *errors.DomainError: %v", err, err)
	}
	if domainErr.Code != CodeAgentConfigLoadFailed {
		t.Fatalf("error code = %q, want %q", domainErr.Code, CodeAgentConfigLoadFailed)
	}
	if domainErr.Op != AgentConfigLoadOperation {
		t.Fatalf("error op = %q, want %q", domainErr.Op, AgentConfigLoadOperation)
	}
	if got := agentConfigContext(domainErr, "event"); got != EventAgentConfigFailed {
		t.Fatalf("error event = %q, want %q", got, EventAgentConfigFailed)
	}
	if got := agentConfigContext(domainErr, "path"); got != path {
		t.Fatalf("error path = %q, want %q", got, path)
	}
	if got := agentConfigContext(domainErr, "field"); got != wantField {
		t.Fatalf("error field = %q, want %q", got, wantField)
	}
	if domainErr.Err == nil {
		t.Fatal("error cause = nil, want underlying cause")
	}
	if secret != "" && strings.Contains(err.Error(), secret) {
		t.Fatalf("error leaked configuration value %q: %v", secret, err)
	}
	return domainErr
}

func agentConfigContext(err *derrors.DomainError, key string) string {
	for _, pair := range err.Context {
		if pair.Key == key {
			return pair.Value
		}
	}
	return ""
}
