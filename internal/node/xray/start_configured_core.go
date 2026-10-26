package xray

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
)

// ConfiguredCore identifies the already-existing Xray binary and configuration
// file that the caller wants the managed service to run.
type ConfiguredCore struct {
	Binary     string
	ConfigPath string
}

// StartConfiguredCore binds and starts the supplied Xray configuration, then
// returns a verified snapshot of the process systemd started. It does not
// stop, retry, or recover a service after a start or verification failure.
func (p *RuntimeStatusProvider) StartConfiguredCore(ctx context.Context, config ConfiguredCore) (RuntimeStatus, error) {
	if err := p.confirmStopped(ctx); err != nil {
		return RuntimeStatus{}, startConfiguredCoreError("precondition", err)
	}
	if err := p.serviceBinder.BindXrayService(config.Binary, config.ConfigPath); err != nil {
		return RuntimeStatus{}, startConfiguredCoreError("bind", err)
	}
	if _, err := p.runner.Output(ctx, "systemctl", "start", runtimeStatusUnit); err != nil {
		return RuntimeStatus{}, startConfiguredCoreError("start", err)
	}
	// Adapted from XTLS/Xray-install e741a4f, install-release.sh:start_xray
	// (GPL-3.0): start -> sleep 1s -> is-active, then verify our exact binding.
	// Type=simple may return before the env wrapper has exec'd Xray.
	if _, err := p.runner.Output(ctx, "sleep", "1s"); err != nil {
		return RuntimeStatus{}, startConfiguredCoreError("start-confirm", err)
	}
	if _, err := p.runner.Output(ctx, "systemctl", "-q", "is-active", runtimeStatusUnit); err != nil {
		return RuntimeStatus{}, startConfiguredCoreError("start-confirm", err)
	}

	status, err := p.GetRuntimeStatus(ctx)
	if err != nil {
		return status, startConfiguredCoreError("status", err)
	}
	if status.PID <= 0 {
		return status, startConfiguredCoreError("verify", fmt.Errorf("systemd reported non-positive MainPID %d after start", status.PID))
	}
	if err := p.verifyStartedProcess(status.PID, config); err != nil {
		return status, startConfiguredCoreError("verify", err)
	}
	return status, nil
}

func (p *RuntimeStatusProvider) confirmStopped(ctx context.Context) error {
	output, cause := p.runner.Output(ctx, "systemctl", "is-active", runtimeStatusUnit)
	state := strings.TrimSpace(string(output))

	var exitCode int
	var ok bool
	if cause != nil {
		exitCode, ok = commandExitCode(cause)
	}
	switch state {
	case "inactive":
		if !ok || (exitCode != 3 && exitCode != 4) {
			return fmt.Errorf("systemctl is-active reported state %q with unexpected exit: %w", state, cause)
		}
	case "failed":
		if !ok || exitCode != 3 {
			return fmt.Errorf("systemctl is-active reported state %q with unexpected exit: %w", state, cause)
		}
	default:
		if cause != nil {
			return fmt.Errorf("systemctl is-active reported state %q: %w", state, cause)
		}
		return fmt.Errorf("systemctl is-active reported non-stopped state %q", state)
	}

	return nil
}

func (p *RuntimeStatusProvider) verifyStartedProcess(pid int, config ConfiguredCore) error {
	wantFile, err := p.stat(config.Binary)
	if err != nil {
		return fmt.Errorf("stat configured binary: %w", err)
	}
	gotFile, err := p.stat(fmt.Sprintf("/proc/%d/exe", pid))
	if err != nil {
		return fmt.Errorf("stat process executable: %w", err)
	}
	if !os.SameFile(wantFile, gotFile) {
		return errors.New("process executable identity does not match configured binary")
	}

	cmdline, err := p.readProcessFile(pid, "cmdline")
	if err != nil {
		return err
	}
	wantCmdline := []byte(config.Binary + "\x00run\x00-config\x00" + config.ConfigPath + "\x00")
	if !bytes.Equal(cmdline, wantCmdline) {
		return errors.New("process argv does not exactly match configured binary, run, -config, and config path")
	}

	environ, err := p.readProcessFile(pid, "environ")
	if err != nil {
		return err
	}
	if name, ok := nonEmptyConfdirVariable(environ); ok {
		return fmt.Errorf("process environment contains non-empty %s", name)
	}
	return nil
}

func (p *RuntimeStatusProvider) readProcessFile(pid int, name string) ([]byte, error) {
	path := fmt.Sprintf("/proc/%d/%s", pid, name)
	data, err := p.readFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return data, nil
}

func nonEmptyConfdirVariable(data []byte) (string, bool) {
	for _, entry := range bytes.Split(data, []byte{0}) {
		name, value, ok := strings.Cut(string(entry), "=")
		if !ok || value == "" {
			continue
		}
		if name == "xray.location.confdir" || name == "XRAY_LOCATION_CONFDIR" {
			return name, true
		}
	}
	return "", false
}

func commandExitCode(cause error) (int, bool) {
	var exitCoder interface{ ExitCode() int }
	if !errors.As(cause, &exitCoder) {
		return 0, false
	}
	return exitCoder.ExitCode(), true
}

func startConfiguredCoreError(phase string, cause error) error {
	return fmt.Errorf(
		"xray runtime control: module=xray function=StartConfiguredCore unit=%q phase=%s: %w",
		runtimeStatusUnit,
		phase,
		cause,
	)
}
