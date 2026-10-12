// Package systemops contains read-only Controller operations for node system
// information.
package systemops

import (
	"context"
	"errors"
	"strconv"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/sshtransport"
)

const (
	// CodeSystemInfoFailed identifies a failed system information read.
	CodeSystemInfoFailed derrors.Code = "systemops.system_info_failed"
	// EventSystemInfo identifies the system information read operation.
	EventSystemInfo = "SYSTEM_INFO"

	operationSystemInfo = "systemops.SystemInfoReader.GetSystemInfo"

	phaseNodeID       = "node_id"
	phaseOSRelease    = "os_release"
	phaseKernel       = "kernel"
	phaseArchitecture = "architecture"
	phasePackages     = "packages"
	phaseServices     = "services"

	osReleaseCommand    = "cat /etc/os-release"
	kernelCommand       = "uname -r"
	architectureCommand = "uname -m"
	packagesCommand     = "dpkg-query -W -f='${Package}\\t${Version}\\n'"
	servicesCommand     = "systemctl list-units --type=service --all"
)

// CommandRunner is the narrow C05-F04 command boundary consumed by
// SystemInfoReader. Implementations execute one authenticated remote command
// per call.
type CommandRunner interface {
	Run(context.Context, string, string, []byte) (sshtransport.CommandResult, error)
}

// SystemInfo is the read-only system information collected from one node.
// OS and OSVersion are the ID and VERSION_ID values from /etc/os-release;
// Arch is the raw value returned by uname -m.
type SystemInfo struct {
	OS        string
	OSVersion string
	Kernel    string
	Arch      string
	Packages  []PackageInfo
	Services  []ServiceInfo
}

// PackageInfo is one installed Debian package and its version.
type PackageInfo struct {
	Name    string
	Version string
}

// ServiceInfo is one systemd service row.
type ServiceInfo struct {
	Unit   string
	Load   string
	Active string
	Sub    string
}

// SystemInfoReader reads one node through the caller-owned C05-F04 runner.
// It owns no connection, persistence, cache, or Snapshot lifecycle.
type SystemInfoReader struct {
	runner CommandRunner
}

// NewSystemInfoReader binds the caller-owned C05-F04 runner.
func NewSystemInfoReader(runner CommandRunner) *SystemInfoReader {
	return &SystemInfoReader{runner: runner}
}

// GetSystemInfo executes the fixed read-only system information commands in
// order and returns a complete result. Any command or parsing failure stops
// the sequence and returns a zero SystemInfo.
func (r *SystemInfoReader) GetSystemInfo(ctx context.Context, nodeID string) (SystemInfo, error) {
	if nodeID == "" {
		return SystemInfo{}, systemInfoError(
			derrors.CodeInvalid,
			"system information node ID is invalid",
			phaseNodeID,
			nodeID,
			nil,
		)
	}

	osRelease, err := r.run(ctx, nodeID, osReleaseCommand, phaseOSRelease)
	if err != nil {
		return SystemInfo{}, err
	}
	osID, osVersion, err := parseOSRelease(osRelease.Stdout)
	if err != nil {
		return SystemInfo{}, systemInfoError(CodeSystemInfoFailed, "system information read failed", phaseOSRelease, nodeID, err)
	}

	kernel, err := r.run(ctx, nodeID, kernelCommand, phaseKernel)
	if err != nil {
		return SystemInfo{}, err
	}
	kernelValue, err := oneToken(kernel.Stdout)
	if err != nil {
		return SystemInfo{}, systemInfoError(CodeSystemInfoFailed, "system information read failed", phaseKernel, nodeID, err)
	}

	architecture, err := r.run(ctx, nodeID, architectureCommand, phaseArchitecture)
	if err != nil {
		return SystemInfo{}, err
	}
	architectureValue, err := oneToken(architecture.Stdout)
	if err != nil {
		return SystemInfo{}, systemInfoError(CodeSystemInfoFailed, "system information read failed", phaseArchitecture, nodeID, err)
	}

	packages, err := r.run(ctx, nodeID, packagesCommand, phasePackages)
	if err != nil {
		return SystemInfo{}, err
	}
	packageList, err := parsePackages(packages.Stdout)
	if err != nil {
		return SystemInfo{}, systemInfoError(CodeSystemInfoFailed, "system information read failed", phasePackages, nodeID, err)
	}

	services, err := r.run(ctx, nodeID, servicesCommand, phaseServices)
	if err != nil {
		return SystemInfo{}, err
	}
	serviceList, err := parseServices(services.Stdout)
	if err != nil {
		return SystemInfo{}, systemInfoError(CodeSystemInfoFailed, "system information read failed", phaseServices, nodeID, err)
	}

	return SystemInfo{
		OS:        osID,
		OSVersion: osVersion,
		Kernel:    kernelValue,
		Arch:      architectureValue,
		Packages:  packageList,
		Services:  serviceList,
	}, nil
}

func (r *SystemInfoReader) run(ctx context.Context, nodeID, command, phase string) (sshtransport.CommandResult, error) {
	if err := ctx.Err(); err != nil {
		return sshtransport.CommandResult{}, systemInfoError(
			CodeSystemInfoFailed,
			"system information read failed",
			phase,
			nodeID,
			context.Cause(ctx),
		)
	}
	result, err := r.runner.Run(ctx, nodeID, command, nil)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return sshtransport.CommandResult{}, systemInfoError(
			CodeSystemInfoFailed,
			"system information read failed",
			phase,
			nodeID,
			context.Cause(ctx),
		)
	}
	if err != nil {
		return sshtransport.CommandResult{}, systemInfoError(
			CodeSystemInfoFailed,
			"system information read failed",
			phase,
			nodeID,
			err,
		)
	}
	if result.ExitCode != 0 {
		return sshtransport.CommandResult{}, systemInfoError(
			CodeSystemInfoFailed,
			"system information read failed",
			phase,
			nodeID,
			commandExitError{code: result.ExitCode},
		)
	}
	return result, nil
}

func parseOSRelease(output []byte) (id, version string, err error) {
	for _, rawLine := range strings.Split(string(output), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(key) == "" {
			return "", "", errors.New("os-release output is malformed")
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if len(value) >= 2 {
			first, last := value[0], value[len(value)-1]
			if (first == '"' && last == '"') || (first == '\'' && last == '\'') {
				value = value[1 : len(value)-1]
			}
		}
		switch key {
		case "ID":
			if id == "" {
				id = value
			}
		case "VERSION_ID":
			if version == "" {
				version = value
			}
		}
	}
	if id == "" || version == "" {
		return "", "", errors.New("os-release output is incomplete")
	}
	return id, version, nil
}

func oneToken(output []byte) (string, error) {
	fields := strings.Fields(string(output))
	if len(fields) != 1 {
		return "", errors.New("command output is malformed")
	}
	return fields[0], nil
}

func parsePackages(output []byte) ([]PackageInfo, error) {
	packages := make([]PackageInfo, 0)
	for _, rawLine := range strings.Split(string(output), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) != 2 || strings.TrimSpace(fields[0]) == "" || strings.TrimSpace(fields[1]) == "" {
			return nil, errors.New("package output is malformed")
		}
		packages = append(packages, PackageInfo{
			Name:    strings.TrimSpace(fields[0]),
			Version: strings.TrimSpace(fields[1]),
		})
	}
	return packages, nil
}

func parseServices(output []byte) ([]ServiceInfo, error) {
	services := make([]ServiceInfo, 0)
	for _, rawLine := range strings.Split(string(output), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		if line == "To show all installed unit files use 'systemctl list-unit-files'." {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if fields[0] == "●" {
			fields = fields[1:]
			if len(fields) == 0 {
				return nil, errors.New("service output is malformed")
			}
		}
		if isServiceHeaderOrLegend(fields) || isServiceSummary(fields) {
			continue
		}
		if !strings.HasSuffix(fields[0], ".service") || len(fields) < 4 {
			return nil, errors.New("service output is malformed")
		}
		services = append(services, ServiceInfo{
			Unit:   fields[0],
			Load:   fields[1],
			Active: fields[2],
			Sub:    fields[3],
		})
	}
	return services, nil
}

func isServiceHeaderOrLegend(fields []string) bool {
	switch fields[0] {
	case "UNIT", "Legend:":
		return true
	case "LOAD", "ACTIVE", "SUB", "JOB":
		return len(fields) == 1 || (len(fields) > 1 && (fields[1] == "=" || fields[1] == "→" || fields[1] == "->"))
	default:
		return false
	}
}

func isServiceSummary(fields []string) bool {
	if len(fields) != 4 || fields[1] != "loaded" || fields[2] != "units" || fields[3] != "listed." {
		return false
	}
	_, err := strconv.Atoi(fields[0])
	return err == nil
}

func systemInfoError(code derrors.Code, message, phase, nodeID string, cause error) error {
	err := derrors.New(code, message).
		WithOp(operationSystemInfo).
		WithContext(
			"event", EventSystemInfo,
			"phase", phase,
			"node_id", nodeID,
		)
	if cause == nil {
		return err
	}
	return err.WithWrap(systemInfoCause{cause: cause})
}

type systemInfoCause struct {
	cause error
}

func (c systemInfoCause) Error() string { return "system information operation failed" }

func (c systemInfoCause) Unwrap() error { return c.cause }

type commandExitError struct {
	code int
}

func (e commandExitError) Error() string {
	return "remote system information command exited unsuccessfully (status " + strconv.Itoa(e.code) + ")"
}
