package compiler

import (
	"fmt"
	"net"
	"strconv"
	"strings"
)

const localAPITag = "xui-api"

// CompiledLocalAPI is the routed Xray API fragment for one explicit local
// Core endpoint.
type CompiledLocalAPI struct {
	API     map[string]any
	Inbound map[string]any
	Rule    map[string]any
}

// CompileLocalAPI compiles the routed StatsService and HandlerService API for
// an explicit loopback host:port. The caller owns final configuration
// assembly, including reserving the internal tag and placing the rule before
// business rules.
func CompileLocalAPI(address string) (CompiledLocalAPI, error) {
	host, port, err := parseLocalAPIAddress(address)
	if err != nil {
		return CompiledLocalAPI{}, err
	}

	return CompiledLocalAPI{
		API: map[string]any{
			"tag":      localAPITag,
			"services": []string{"StatsService", "HandlerService"},
		},
		Inbound: map[string]any{
			"tag":      localAPITag,
			"listen":   host,
			"port":     port,
			"protocol": "dokodemo-door",
			"settings": map[string]any{
				"address": host,
				"network": "tcp",
			},
		},
		Rule: map[string]any{
			"type":        "field",
			"inboundTag":  []string{localAPITag},
			"outboundTag": localAPITag,
		},
	}, nil
}

func parseLocalAPIAddress(address string) (string, int, error) {
	if address == "" || strings.TrimSpace(address) != address {
		return "", 0, fmt.Errorf("compile local API: address must be an explicit loopback host:port")
	}

	host, portText, err := net.SplitHostPort(address)
	if err != nil || host == "" || portText == "" {
		return "", 0, fmt.Errorf("compile local API: address must be an explicit loopback host:port")
	}

	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return "", 0, fmt.Errorf("compile local API: port must be between 1 and 65535")
	}

	if strings.EqualFold(host, "localhost") {
		return "localhost", port, nil
	}

	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return "", 0, fmt.Errorf("compile local API: host must be loopback")
	}
	return host, port, nil
}
