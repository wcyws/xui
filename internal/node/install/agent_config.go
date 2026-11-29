package install

import (
	"encoding/json"
	"errors"
	"net"
	"path/filepath"
	"strconv"

	"github.com/wcyws/xui/internal/node/singbox"
)

// AgentConfigInput is the explicit installation input, not a runtime fallback.
// The installer intentionally does not import the Agent runtime.
type AgentConfigInput struct {
	CoreType      string
	APIAddress    string
	StateDBPath   string
	IPCSocketPath string
}

// MarshalAgentConfig produces the existing canonical reader schema.
func MarshalAgentConfig(input AgentConfigInput) ([]byte, error) {
	if input.CoreType != "xray" && input.CoreType != singbox.Type {
		return nil, errors.New("unsupported Core type")
	}
	host, port, err := net.SplitHostPort(input.APIAddress)
	if err != nil {
		return nil, errors.New("Core API requires explicit loopback host:port")
	}
	ip := net.ParseIP(host)
	n, err := strconv.Atoi(port)
	if (host != "localhost" && (ip == nil || !ip.IsLoopback())) || err != nil || n < 1 || n > 65535 {
		return nil, errors.New("Core API requires explicit loopback host:port")
	}
	if input.StateDBPath == "" {
		input.StateDBPath = "/var/lib/xui/state.db"
	}
	if input.IPCSocketPath == "" {
		input.IPCSocketPath = DefaultAgentUDSSocket
	}
	if !filepath.IsAbs(input.StateDBPath) || !filepath.IsAbs(input.IPCSocketPath) {
		return nil, errors.New("Agent paths must be absolute")
	}
	return json.Marshal(struct {
		TrafficInterval string `json:"traffic_interval"`
		StateDBPath     string `json:"state_db_path"`
		IPCSocketPath   string `json:"ipc_socket_path"`
		Core            struct {
			Type       string `json:"type"`
			APIAddress string `json:"api_address"`
		} `json:"core"`
	}{TrafficInterval: "5s", StateDBPath: input.StateDBPath, IPCSocketPath: input.IPCSocketPath, Core: struct {
		Type       string `json:"type"`
		APIAddress string `json:"api_address"`
	}{input.CoreType, input.APIAddress}})
}
