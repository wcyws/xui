package xray

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/wcyws/xui/internal/node/install"
)

const runtimeStatusUnit = "xray.service"

// RuntimeStatus is a read-only snapshot of the Xray service's main process.
// Zero PID and RSS are valid when the service is inactive or exited.
type RuntimeStatus struct {
	PID        int
	RSSBytes   uint64
	StartedAt  time.Time
	ExitStatus int
}

type runtimeStatusCommandRunner interface {
	Output(context.Context, string, ...string) ([]byte, error)
}

type xrayServiceBinder interface {
	BindXrayService(string, string) error
}

type execRuntimeStatusCommandRunner struct{}

func (execRuntimeStatusCommandRunner) Output(ctx context.Context, name string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, name, args...).Output()
}

// RuntimeStatusProvider reads the production systemd and Linux process facts
// needed for a RuntimeStatus snapshot. Use NewRuntimeStatusProvider for the
// production implementation; its narrow unexported seams are replaced only by
// package tests.
type RuntimeStatusProvider struct {
	runner        runtimeStatusCommandRunner
	readFile      func(string) ([]byte, error)
	stat          func(string) (os.FileInfo, error)
	serviceBinder xrayServiceBinder
}

// NewRuntimeStatusProvider returns a provider backed by systemctl and /proc.
func NewRuntimeStatusProvider() *RuntimeStatusProvider {
	return &RuntimeStatusProvider{
		runner:        execRuntimeStatusCommandRunner{},
		readFile:      os.ReadFile,
		stat:          os.Stat,
		serviceBinder: install.NewUnitInstaller(),
	}
}

// GetRuntimeStatus returns a read-only snapshot of xray.service. An inactive
// or exited service is represented by its observable systemd values; a
// command, file, or parsing failure returns contextual error with its cause.
func (p *RuntimeStatusProvider) GetRuntimeStatus(ctx context.Context) (RuntimeStatus, error) {
	output, err := p.runner.Output(
		ctx,
		"systemctl",
		"show",
		runtimeStatusUnit,
		"--property=MainPID",
		"--property=ExecMainStartTimestamp",
		"--property=ExecMainStatus",
	)
	if err != nil {
		return RuntimeStatus{}, runtimeStatusError("systemd", err)
	}

	status, err := parseSystemdRuntimeStatus(string(output))
	if err != nil {
		return RuntimeStatus{}, runtimeStatusError("systemd-parse", err)
	}
	if status.PID == 0 {
		return status, nil
	}

	status.RSSBytes, err = readRuntimeRSS(p.readFile, status.PID)
	if err != nil {
		return RuntimeStatus{}, runtimeStatusError("process", err)
	}
	return status, nil
}

func parseSystemdRuntimeStatus(output string) (RuntimeStatus, error) {
	properties := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		if line == "" {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return RuntimeStatus{}, fmt.Errorf("invalid systemd property line %q", line)
		}
		properties[key] = value
	}

	pid, err := strconv.Atoi(properties["MainPID"])
	if err != nil {
		return RuntimeStatus{}, fmt.Errorf("parse MainPID: %w", err)
	}
	exitStatus, err := strconv.Atoi(properties["ExecMainStatus"])
	if err != nil {
		return RuntimeStatus{}, fmt.Errorf("parse ExecMainStatus: %w", err)
	}
	startedAt, err := parseRuntimeStartTime(properties["ExecMainStartTimestamp"])
	if err != nil {
		return RuntimeStatus{}, err
	}

	return RuntimeStatus{
		PID:        pid,
		StartedAt:  startedAt,
		ExitStatus: exitStatus,
	}, nil
}

func parseRuntimeStartTime(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" || value == "n/a" {
		return time.Time{}, nil
	}

	parsed, err := time.ParseInLocation("Mon 2006-01-02 15:04:05 MST", value, time.Local)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse ExecMainStartTimestamp %q: %w", value, err)
	}
	return parsed, nil
}

func readRuntimeRSS(readFile func(string) ([]byte, error), pid int) (uint64, error) {
	path := fmt.Sprintf("/proc/%d/status", pid)
	data, err := readFile(path)
	if err != nil {
		return 0, fmt.Errorf("read %s: %w", path, err)
	}

	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(key) != "VmRSS" {
			continue
		}
		fields := strings.Fields(value)
		if len(fields) != 2 || fields[1] != "kB" {
			return 0, fmt.Errorf("parse VmRSS value %q", strings.TrimSpace(value))
		}
		kilobytes, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			return 0, fmt.Errorf("parse VmRSS bytes: %w", err)
		}
		return kilobytes * 1024, nil
	}
	return 0, fmt.Errorf("VmRSS not found in %s", path)
}

func runtimeStatusError(phase string, cause error) error {
	return fmt.Errorf(
		"xray runtime status: module=xray function=GetRuntimeStatus unit=%q phase=%s: %w",
		runtimeStatusUnit,
		phase,
		cause,
	)
}
