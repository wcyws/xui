//go:build linux

package metrics

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/wcyws/xui/internal/node/xray"
)

const xrayMetricsUnit = "xray.service"

// XrayMetrics is one read-only observation of the local Xray service. Each
// section is nil when its source cannot be observed; Unavailable retains the
// section-specific cause as text for the next snapshot layer.
type XrayMetrics struct {
	Runtime               *XrayRuntimeMetrics `json:"runtime,omitempty"`
	Version               *string             `json:"version,omitempty"`
	AutomaticRestartCount *uint64             `json:"automatic_restart_count,omitempty"`
	Listeners             *[]XrayListener     `json:"listeners,omitempty"`
	Unavailable           map[string]string   `json:"unavailable,omitempty"`
}

// XrayRuntimeMetrics preserves the raw facts returned by N04-F05.
type XrayRuntimeMetrics struct {
	PID        int       `json:"pid"`
	RSSBytes   uint64    `json:"rss_bytes"`
	StartedAt  time.Time `json:"started_at"`
	ExitStatus int       `json:"exit_status"`
}

// XrayListener is one local socket observed as owned by the Xray process.
// Protocol distinguishes IPv4 and IPv6 proc tables.
type XrayListener struct {
	Protocol string `json:"protocol"`
	Address  string `json:"address"`
	Port     uint16 `json:"port"`
}

type xrayRuntimeStatusProvider interface {
	GetRuntimeStatus(context.Context) (xray.RuntimeStatus, error)
}

type xrayMetricsCommandRunner interface {
	Output(context.Context, string, ...string) ([]byte, error)
}

// XrayMetricsCollector collects local Xray process facts and systemd's
// automatic restart counter without changing service or process state.
type XrayMetricsCollector struct {
	runtimeProvider xrayRuntimeStatusProvider
	commandRunner   xrayMetricsCommandRunner
	listDir         func(string) ([]string, error)
	readLink        func(string) (string, error)
	readFile        func(string) ([]byte, error)
}

type execXrayMetricsCommandRunner struct{}

func (execXrayMetricsCommandRunner) Output(ctx context.Context, name string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, name, args...).Output()
}

// NewXrayMetricsCollector binds production collection to the existing N04-F05
// RuntimeStatusProvider and local Linux proc readers.
func NewXrayMetricsCollector() *XrayMetricsCollector {
	return &XrayMetricsCollector{
		runtimeProvider: xray.NewRuntimeStatusProvider(),
		commandRunner:   execXrayMetricsCommandRunner{},
		listDir:         readDirectoryNames,
		readLink:        os.Readlink,
		readFile:        os.ReadFile,
	}
}

// CollectXrayMetrics performs one near-neighbor observation. The runtime,
// version, restart-count, and listener sections are independent where their
// sources permit; a failed section does not erase successful sections.
func (c *XrayMetricsCollector) CollectXrayMetrics(ctx context.Context) XrayMetrics {
	metrics := XrayMetrics{Unavailable: make(map[string]string)}

	runtimeStatus, err := c.runtimeProvider.GetRuntimeStatus(ctx)
	if err != nil {
		markXrayUnavailable(&metrics, "runtime", err)
		markXrayUnavailable(&metrics, "version", fmt.Errorf("runtime unavailable: %w", err))
		markXrayUnavailable(&metrics, "listeners", fmt.Errorf("runtime unavailable: %w", err))
	} else {
		metrics.Runtime = &XrayRuntimeMetrics{
			PID:        runtimeStatus.PID,
			RSSBytes:   runtimeStatus.RSSBytes,
			StartedAt:  runtimeStatus.StartedAt,
			ExitStatus: runtimeStatus.ExitStatus,
		}
		if runtimeStatus.PID == 0 {
			inactive := errors.New("xray service is inactive: MainPID=0")
			markXrayUnavailable(&metrics, "version", inactive)
			markXrayUnavailable(&metrics, "listeners", inactive)
		} else {
			version, err := c.collectVersion(ctx, runtimeStatus.PID)
			if err != nil {
				markXrayUnavailable(&metrics, "version", err)
			} else {
				metrics.Version = &version
			}

			listeners, err := c.collectListeners(runtimeStatus.PID)
			if err != nil {
				markXrayUnavailable(&metrics, "listeners", err)
			} else {
				metrics.Listeners = &listeners
			}
		}
	}

	restarts, err := c.collectAutomaticRestartCount(ctx)
	if err != nil {
		markXrayUnavailable(&metrics, "automatic_restart_count", err)
	} else {
		metrics.AutomaticRestartCount = &restarts
	}

	return metrics
}

func (c *XrayMetricsCollector) collectVersion(ctx context.Context, pid int) (string, error) {
	executable := fmt.Sprintf("/proc/%d/exe", pid)
	output, err := c.commandRunner.Output(ctx, executable, "version")
	if err != nil {
		return "", fmt.Errorf("run %s version: %w", executable, err)
	}
	version, err := parseXrayVersion(string(output))
	if err != nil {
		return "", fmt.Errorf("parse %s version output: %w", executable, err)
	}
	return version, nil
}

func parseXrayVersion(output string) (string, error) {
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != "Xray" {
			continue
		}
		if strings.EqualFold(fields[1], "unknown") {
			return "", fmt.Errorf("invalid Xray version token %q", fields[1])
		}
		return fields[1], nil
	}
	return "", errors.New("Xray version token not found")
}

func (c *XrayMetricsCollector) collectAutomaticRestartCount(ctx context.Context) (uint64, error) {
	output, err := c.commandRunner.Output(ctx, "systemctl", "show", xrayMetricsUnit, "--property=NRestarts")
	if err != nil {
		return 0, fmt.Errorf("read %s NRestarts: %w", xrayMetricsUnit, err)
	}

	for _, line := range strings.Split(string(output), "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || key != "NRestarts" {
			continue
		}
		count, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
		if err != nil {
			return 0, fmt.Errorf("parse NRestarts %q: %w", value, err)
		}
		return count, nil
	}
	return 0, errors.New("NRestarts property not found")
}

func (c *XrayMetricsCollector) collectListeners(pid int) ([]XrayListener, error) {
	inodes, err := c.collectProcessSocketInodes(pid)
	if err != nil {
		return nil, err
	}

	files := []struct {
		protocol string
		path     string
		ipv6     bool
		tcp      bool
	}{
		{protocol: "tcp", path: fmt.Sprintf("/proc/%d/net/tcp", pid), tcp: true},
		{protocol: "tcp6", path: fmt.Sprintf("/proc/%d/net/tcp6", pid), ipv6: true, tcp: true},
		{protocol: "udp", path: fmt.Sprintf("/proc/%d/net/udp", pid)},
		{protocol: "udp6", path: fmt.Sprintf("/proc/%d/net/udp6", pid), ipv6: true},
	}

	listeners := make([]XrayListener, 0)
	for _, file := range files {
		data, err := c.readFile(file.path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", file.path, err)
		}
		observed, err := parseProcNetListeners(file.protocol, file.path, data, inodes, file.ipv6, file.tcp)
		if err != nil {
			return nil, err
		}
		listeners = append(listeners, observed...)
	}

	sort.Slice(listeners, func(i, j int) bool {
		if listeners[i].Protocol != listeners[j].Protocol {
			return listeners[i].Protocol < listeners[j].Protocol
		}
		if listeners[i].Address != listeners[j].Address {
			return listeners[i].Address < listeners[j].Address
		}
		return listeners[i].Port < listeners[j].Port
	})
	return listeners, nil
}

func (c *XrayMetricsCollector) collectProcessSocketInodes(pid int) (map[string]struct{}, error) {
	path := fmt.Sprintf("/proc/%d/fd", pid)
	names, err := c.listDir(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	inodes := make(map[string]struct{})
	for _, name := range names {
		target, err := c.readLink(filepath.Join(path, name))
		if err != nil {
			return nil, fmt.Errorf("readlink %s: %w", filepath.Join(path, name), err)
		}
		inode, ok, err := parseSocketLink(target)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", filepath.Join(path, name), err)
		}
		if ok {
			inodes[inode] = struct{}{}
		}
	}
	return inodes, nil
}

func parseSocketLink(target string) (string, bool, error) {
	const prefix = "socket:["
	if !strings.HasPrefix(target, prefix) {
		return "", false, nil
	}
	if !strings.HasSuffix(target, "]") {
		return "", false, errors.New("malformed socket link")
	}
	inode := strings.TrimSuffix(strings.TrimPrefix(target, prefix), "]")
	if inode == "" {
		return "", false, errors.New("socket link has empty inode")
	}
	if _, err := strconv.ParseUint(inode, 10, 64); err != nil {
		return "", false, fmt.Errorf("parse socket inode %q: %w", inode, err)
	}
	return inode, true, nil
}

func parseProcNetListeners(protocol, path string, data []byte, inodes map[string]struct{}, ipv6, tcp bool) ([]XrayListener, error) {
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) == 1 && strings.TrimSpace(lines[0]) == "" {
		return []XrayListener{}, nil
	}
	if len(lines) > 0 {
		lines = lines[1:]
	}

	listeners := make([]XrayListener, 0)
	for lineNumber, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 10 {
			return nil, fmt.Errorf("parse %s line %d: expected proc socket fields", path, lineNumber+2)
		}
		if _, ok := inodes[fields[9]]; !ok {
			continue
		}

		if tcp {
			if strings.ToUpper(fields[3]) != "0A" {
				continue
			}
		}

		address, port, err := parseProcEndpoint(fields[1], ipv6)
		if err != nil {
			return nil, fmt.Errorf("parse %s line %d local address: %w", path, lineNumber+2, err)
		}
		if !tcp && (!isUnconnectedProcRemote(fields[2]) || port == 0) {
			continue
		}
		listeners = append(listeners, XrayListener{Protocol: protocol, Address: address, Port: port})
	}
	return listeners, nil
}

func isUnconnectedProcRemote(value string) bool {
	parts := strings.Split(value, ":")
	if len(parts) != 2 || parts[1] != "0000" {
		return false
	}
	address, err := hex.DecodeString(parts[0])
	if err != nil {
		return false
	}
	for _, b := range address {
		if b != 0 {
			return false
		}
	}
	return true
}

func parseProcEndpoint(value string, ipv6 bool) (string, uint16, error) {
	parts := strings.Split(value, ":")
	if len(parts) != 2 {
		return "", 0, fmt.Errorf("invalid endpoint %q", value)
	}
	port, err := strconv.ParseUint(parts[1], 16, 16)
	if err != nil {
		return "", 0, fmt.Errorf("parse port %q: %w", parts[1], err)
	}
	addressBytes, err := hex.DecodeString(parts[0])
	if err != nil {
		return "", 0, fmt.Errorf("decode address %q: %w", parts[0], err)
	}
	expectedBytes := 4
	if ipv6 {
		expectedBytes = net.IPv6len
	}
	if len(addressBytes) != expectedBytes {
		return "", 0, fmt.Errorf("address %q has %d bytes, want %d", parts[0], len(addressBytes), expectedBytes)
	}
	for i := 0; i < len(addressBytes); i += 4 {
		addressBytes[i], addressBytes[i+3] = addressBytes[i+3], addressBytes[i]
		addressBytes[i+1], addressBytes[i+2] = addressBytes[i+2], addressBytes[i+1]
	}
	return net.IP(addressBytes).String(), uint16(port), nil
}

func readDirectoryNames(path string) ([]string, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names, nil
}

func markXrayUnavailable(metrics *XrayMetrics, segment string, cause error) {
	metrics.Unavailable[segment] = fmt.Sprintf("xray metrics: segment=%s: %v", segment, cause)
}
