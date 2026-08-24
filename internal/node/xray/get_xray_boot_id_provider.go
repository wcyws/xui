package xray

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// GetXrayBootID reads the fixed P0 Xray service's process identity and returns
// the stable boot ID produced by the existing formatter.
func (p *RuntimeStatusProvider) GetXrayBootID(ctx context.Context) (string, error) {
	output, err := p.runner.Output(ctx, "systemctl", "show", runtimeStatusUnit, "--property=MainPID")
	if err != nil {
		return "", getXrayBootIDError("systemd", err)
	}

	pid, err := parseXrayMainPID(string(output))
	if err != nil {
		return "", getXrayBootIDError("systemd-parse", err)
	}

	statPath := fmt.Sprintf("/proc/%d/stat", pid)
	stat, err := p.readFile(statPath)
	if err != nil {
		return "", getXrayBootIDError("process", err)
	}

	starttime, err := parseXrayProcessStarttime(string(stat))
	if err != nil {
		return "", getXrayBootIDError("process-parse", err)
	}

	return GetXrayBootID(pid, starttime), nil
}

func parseXrayMainPID(output string) (int, error) {
	for _, line := range strings.Split(output, "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok || key != "MainPID" {
			continue
		}
		pid, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return 0, fmt.Errorf("parse MainPID: %w", err)
		}
		if pid <= 0 {
			return 0, fmt.Errorf("MainPID must be greater than zero: %d", pid)
		}
		return pid, nil
	}
	return 0, fmt.Errorf("MainPID property not found")
}

func parseXrayProcessStarttime(stat string) (uint64, error) {
	closingParen := strings.LastIndex(stat, ")")
	if closingParen < 0 {
		return 0, fmt.Errorf("parse /proc stat: missing command name")
	}

	fields := strings.Fields(stat[closingParen+1:])
	if len(fields) <= 19 {
		return 0, fmt.Errorf("parse /proc stat: starttime field missing")
	}

	starttime, err := strconv.ParseUint(fields[19], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse /proc stat starttime: %w", err)
	}
	return starttime, nil
}

func getXrayBootIDError(phase string, cause error) error {
	return fmt.Errorf(
		"xray boot id: module=xray function=GetXrayBootID unit=%s phase=%s: %w",
		runtimeStatusUnit,
		phase,
		cause,
	)
}
