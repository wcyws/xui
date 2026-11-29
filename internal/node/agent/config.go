package agent

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/singbox"
)

const (
	// AgentConfigPath is the one configuration file read by xnode-agent.
	AgentConfigPath = "/etc/xui/agent/config.json"

	// EventAgentConfigLoaded identifies a successfully loaded Agent config.
	EventAgentConfigLoaded = "NODE_AGENT_CONFIG_LOADED"
	// EventAgentConfigFailed identifies an Agent config load or validation failure.
	EventAgentConfigFailed = "NODE_AGENT_CONFIG_FAILED"
	// CodeAgentConfigLoadFailed identifies an Agent config load failure.
	CodeAgentConfigLoadFailed derrors.Code = "node.agent_config_load_failed"
	// AgentConfigLoadOperation is the stable operation name for config failures.
	AgentConfigLoadOperation = "agent.LoadAgentConfig"

	defaultAgentTrafficInterval = 5 * time.Second
	defaultAgentStateDBPath     = "/var/lib/xui/state.db"
	defaultAgentIPCSocketPath   = "/run/xui/agent.sock"

	// CoreTypeXray identifies the original Xray runtime.
	CoreTypeXray = "xray"
)

// AgentConfig is the resolved, read-only configuration consumed by the Node
// agent lifecycle. The public loader always reads AgentConfigPath.
type AgentConfig struct {
	TrafficInterval time.Duration
	StateDBPath     string
	IPCSocketPath   string
	Core            AgentCoreConfig
}

// AgentCoreConfig identifies the active Core and its explicit local API
// endpoint. It is intentionally limited to the shared Core-neutral fields.
type AgentCoreConfig struct {
	Type       string
	APIAddress string
}

// LoadAgentConfig reads and validates the required Agent configuration file.
// It has no environment, CLI, alternate-file, or value fallback.
func LoadAgentConfig() (AgentConfig, error) {
	return loadAgentConfigFile(AgentConfigPath)
}

func loadAgentConfigFile(path string) (AgentConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return AgentConfig{}, agentConfigFailure(path, "file", "", err)
	}
	return parseAgentConfig(path, data)
}

func parseAgentConfig(path string, data []byte) (AgentConfig, error) {
	value, err := decodeSingleJSON(data)
	if err != nil {
		return AgentConfig{}, agentConfigFailure(path, "file", "", err)
	}
	root, err := decodeJSONObject(value)
	if err != nil {
		return AgentConfig{}, agentConfigFailure(path, "file", "", err)
	}
	if field := firstUnknownField(root, isAgentConfigField); field != "" {
		return AgentConfig{}, agentConfigFailure(path, "validation", field, errors.New("unknown configuration field"))
	}

	cfg := AgentConfig{
		TrafficInterval: defaultAgentTrafficInterval,
		StateDBPath:     defaultAgentStateDBPath,
		IPCSocketPath:   defaultAgentIPCSocketPath,
	}

	if raw, ok := root["traffic_interval"]; ok {
		intervalText, err := decodeJSONString(raw)
		if err != nil {
			return AgentConfig{}, agentConfigFailure(path, "validation", "traffic_interval", err)
		}
		interval, err := time.ParseDuration(intervalText)
		if err != nil {
			return AgentConfig{}, agentConfigFailure(path, "validation", "traffic_interval", safeConfigCause(err, "traffic_interval must be a valid duration"))
		}
		if interval <= 0 {
			return AgentConfig{}, agentConfigFailure(path, "validation", "traffic_interval", errors.New("traffic_interval must be positive"))
		}
		cfg.TrafficInterval = interval
	}

	if raw, ok := root["state_db_path"]; ok {
		statePath, err := decodeJSONString(raw)
		if err != nil {
			return AgentConfig{}, agentConfigFailure(path, "validation", "state_db_path", err)
		}
		if err := validateConfigPath(statePath); err != nil {
			return AgentConfig{}, agentConfigFailure(path, "validation", "state_db_path", err)
		}
		cfg.StateDBPath = statePath
	}

	if raw, ok := root["ipc_socket_path"]; ok {
		ipcPath, err := decodeJSONString(raw)
		if err != nil {
			return AgentConfig{}, agentConfigFailure(path, "validation", "ipc_socket_path", err)
		}
		if err := validateConfigPath(ipcPath); err != nil {
			return AgentConfig{}, agentConfigFailure(path, "validation", "ipc_socket_path", err)
		}
		cfg.IPCSocketPath = ipcPath
	}

	coreValue, ok := root["core"]
	if !ok {
		return AgentConfig{}, agentConfigFailure(path, "validation", "core", errors.New("core is required"))
	}
	coreFields, err := decodeJSONObject(coreValue)
	if err != nil {
		return AgentConfig{}, agentConfigFailure(path, "validation", "core", err)
	}
	if field := firstUnknownField(coreFields, isAgentCoreConfigField); field != "" {
		return AgentConfig{}, agentConfigFailure(path, "validation", "core."+field, errors.New("unknown Core configuration field"))
	}

	coreTypeValue, ok := coreFields["type"]
	if !ok {
		return AgentConfig{}, agentConfigFailure(path, "validation", "core.type", errors.New("core.type is required"))
	}
	coreType, err := decodeJSONString(coreTypeValue)
	if err != nil {
		return AgentConfig{}, agentConfigFailure(path, "validation", "core.type", err)
	}
	if coreType != CoreTypeXray && coreType != singbox.Type {
		return AgentConfig{}, agentConfigFailure(path, "validation", "core.type", errors.New("unsupported Core type"))
	}

	apiAddressValue, ok := coreFields["api_address"]
	if !ok {
		return AgentConfig{}, agentConfigFailure(path, "validation", "core.api_address", errors.New("core.api_address is required"))
	}
	apiAddress, err := decodeJSONString(apiAddressValue)
	if err != nil {
		return AgentConfig{}, agentConfigFailure(path, "validation", "core.api_address", err)
	}
	if err := validateLoopbackAPIAddress(apiAddress); err != nil {
		return AgentConfig{}, agentConfigFailure(path, "validation", "core.api_address", err)
	}

	cfg.Core = AgentCoreConfig{Type: coreType, APIAddress: apiAddress}
	slog.Info(EventAgentConfigLoaded, "path", path)
	return cfg, nil
}

func decodeSingleJSON(data []byte) (json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	var value json.RawMessage
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}

	var extra json.RawMessage
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, errors.New("configuration file must contain one JSON value")
		}
		return nil, err
	}
	return value, nil
}

func decodeJSONObject(value json.RawMessage) (map[string]json.RawMessage, error) {
	trimmed := bytes.TrimSpace(value)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, errors.New("configuration value must be a JSON object")
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &object); err != nil {
		return nil, err
	}
	if object == nil {
		return nil, errors.New("configuration value must be a JSON object")
	}
	return object, nil
}

func decodeJSONString(value json.RawMessage) (string, error) {
	trimmed := bytes.TrimSpace(value)
	if len(trimmed) == 0 || trimmed[0] != '"' {
		return "", errors.New("configuration value must be a JSON string")
	}
	var decoded string
	if err := json.Unmarshal(trimmed, &decoded); err != nil {
		return "", err
	}
	return decoded, nil
}

func firstUnknownField(fields map[string]json.RawMessage, allowed func(string) bool) string {
	unknown := make([]string, 0)
	for field := range fields {
		if !allowed(field) {
			unknown = append(unknown, field)
		}
	}
	if len(unknown) == 0 {
		return ""
	}
	sort.Strings(unknown)
	return unknown[0]
}

func isAgentConfigField(field string) bool {
	switch field {
	case "traffic_interval", "state_db_path", "ipc_socket_path", "core":
		return true
	default:
		return false
	}
}

func isAgentCoreConfigField(field string) bool {
	switch field {
	case "type", "api_address":
		return true
	default:
		return false
	}
}

func validateConfigPath(path string) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("configuration path must not be empty")
	}
	return nil
}

func validateLoopbackAPIAddress(address string) error {
	if address == "" || strings.TrimSpace(address) != address {
		return errors.New("Core API address must be an explicit loopback host:port")
	}
	host, portText, err := net.SplitHostPort(address)
	if err != nil || host == "" || portText == "" {
		return errors.New("Core API address must be an explicit loopback host:port")
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return errors.New("Core API address port must be between 1 and 65535")
	}
	if strings.EqualFold(host, "localhost") {
		return nil
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return errors.New("Core API address host must be loopback")
	}
	return nil
}

type configValueCause struct {
	cause   error
	message string
}

func (e *configValueCause) Error() string {
	return e.message
}

func (e *configValueCause) Unwrap() error {
	return e.cause
}

func safeConfigCause(cause error, message string) error {
	return &configValueCause{cause: cause, message: message}
}

func agentConfigFailure(path, phase, field string, cause error) error {
	if cause == nil {
		cause = errors.New("unknown Agent configuration failure")
	}
	attrs := []any{"phase", phase, "path", path, "error", cause}
	if field != "" {
		attrs = append(attrs, "field", field)
	}
	slog.Error(EventAgentConfigFailed, attrs...)

	err := derrors.New(CodeAgentConfigLoadFailed, "Agent configuration load failed").
		WithOp(AgentConfigLoadOperation).
		WithContext("event", EventAgentConfigFailed, "phase", phase, "path", path)
	if field != "" {
		err = err.WithContext("field", field)
	}
	return err.WithWrap(cause)
}
