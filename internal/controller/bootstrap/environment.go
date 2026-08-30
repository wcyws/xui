// Package bootstrap contains the Controller side of the Node bootstrap
// orchestration.
package bootstrap

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"time"

	domainerrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/node/install"
)

const (
	// CodeEnvironmentUnsupported identifies a host that was probed
	// successfully but is outside the supported bootstrap environment.
	CodeEnvironmentUnsupported domainerrors.Code = "bootstrap.environment_unsupported"
	// CodeEnvironmentProbeFailed identifies a failed remote environment probe
	// or an unusable probe result.
	CodeEnvironmentProbeFailed domainerrors.Code = "bootstrap.environment_probe_failed"

	eventEnvironmentProbe = "BOOTSTRAP_ENVIRONMENT_PROBE"
	operationEnvironment  = "bootstrap.ProbeBootstrapEnvironment"

	phaseInput      = "input"
	phaseDependency = "dependencies"
	phaseOSRelease  = "os_release"
	phaseKernel     = "kernel"
	phaseArch       = "architecture"
	phaseSystemd    = "systemd"
	phaseUID        = "uid"
	phaseSupport    = "support"

	osReleaseCommand = "cat /etc/os-release"
	kernelCommand    = "uname -r"
	archCommand      = "uname -m"
	systemdCommand   = "if [ -d /run/systemd/system ]; then printf '%s\\n' run; elif command -v systemctl >/dev/null 2>&1; then printf '%s\\n' path; else printf '%s\\n' none; fi"
	uidCommand       = "id -u"
)

// CommandRunner is the C05-F04 command boundary consumed by the environment
// probe. Implementations must execute one command per call.
type CommandRunner interface {
	Run(context.Context, string, string, []byte) (sshtransport.CommandResult, error)
}

// EnvironmentProber runs the fixed read-only environment probes through a
// caller-owned C05-F04 runner. It owns no connection, persistence, or remote
// filesystem lifecycle.
type EnvironmentProber struct {
	runner CommandRunner
}

// NewEnvironmentProber binds the caller-owned C05-F04 runner.
func NewEnvironmentProber(runner CommandRunner) *EnvironmentProber {
	return &EnvironmentProber{runner: runner}
}

// ProbeBootstrapEnvironment probes one persisted Node's remote environment
// and returns the stable PM01 EnvironmentReport.
func (p *EnvironmentProber) ProbeBootstrapEnvironment(ctx context.Context, nodeID string) (install.EnvironmentReport, error) {
	if ctx == nil {
		return install.EnvironmentReport{}, environmentError(
			CodeEnvironmentProbeFailed,
			"environment probe failed",
			phaseInput,
			nodeID,
			errors.New("context is required"),
		)
	}
	if err := ctx.Err(); err != nil {
		return install.EnvironmentReport{}, err
	}
	if p == nil || isNilRunner(p.runner) {
		return install.EnvironmentReport{}, environmentError(
			domainerrors.CodeUnavailable,
			"environment probe is unavailable",
			phaseDependency,
			nodeID,
			nil,
		)
	}

	report := install.EnvironmentReport{
		Paths:      install.Layout{}.Paths(),
		DetectedAt: time.Now().UTC(),
	}

	osRelease, err := p.run(ctx, nodeID, osReleaseCommand, phaseOSRelease)
	if err != nil {
		return install.EnvironmentReport{}, err
	}
	report.OS, report.OSVersion, report.OSFamily, err = parseOSRelease(osRelease.Stdout)
	if err != nil {
		return install.EnvironmentReport{}, environmentError(
			CodeEnvironmentProbeFailed,
			"environment probe failed",
			phaseOSRelease,
			nodeID,
			err,
		)
	}

	kernel, err := p.run(ctx, nodeID, kernelCommand, phaseKernel)
	if err != nil {
		return install.EnvironmentReport{}, err
	}
	report.Kernel, err = oneToken(kernel.Stdout)
	if err != nil {
		return install.EnvironmentReport{}, environmentError(
			CodeEnvironmentProbeFailed,
			"environment probe failed",
			phaseKernel,
			nodeID,
			err,
		)
	}

	arch, err := p.run(ctx, nodeID, archCommand, phaseArch)
	if err != nil {
		return install.EnvironmentReport{}, err
	}
	rawArch, err := oneToken(arch.Stdout)
	if err != nil {
		return install.EnvironmentReport{}, environmentError(
			CodeEnvironmentProbeFailed,
			"environment probe failed",
			phaseArch,
			nodeID,
			err,
		)
	}
	report.Arch = normalizeArch(rawArch)

	systemd, err := p.run(ctx, nodeID, systemdCommand, phaseSystemd)
	if err != nil {
		return install.EnvironmentReport{}, err
	}
	report.Systemd, err = parseSystemd(systemd.Stdout)
	if err != nil {
		return install.EnvironmentReport{}, environmentError(
			CodeEnvironmentProbeFailed,
			"environment probe failed",
			phaseSystemd,
			nodeID,
			err,
		)
	}

	uid, err := p.run(ctx, nodeID, uidCommand, phaseUID)
	if err != nil {
		return install.EnvironmentReport{}, err
	}
	report.IsRoot, err = parseRoot(uid.Stdout)
	if err != nil {
		return install.EnvironmentReport{}, environmentError(
			CodeEnvironmentProbeFailed,
			"environment probe failed",
			phaseUID,
			nodeID,
			err,
		)
	}

	if err := ctx.Err(); err != nil {
		return install.EnvironmentReport{}, err
	}
	if report.OS != "debian" || (report.OSVersion != "12" && report.OSVersion != "13") || report.Arch == "unknown" {
		return report, environmentError(
			CodeEnvironmentUnsupported,
			"bootstrap environment is unsupported",
			phaseSupport,
			nodeID,
			nil,
		)
	}
	return report, nil
}

func (p *EnvironmentProber) run(ctx context.Context, nodeID, command, phase string) (sshtransport.CommandResult, error) {
	if err := ctx.Err(); err != nil {
		return sshtransport.CommandResult{}, err
	}
	result, err := p.runner.Run(ctx, nodeID, command, nil)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return sshtransport.CommandResult{}, ctxErr
	}
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return sshtransport.CommandResult{}, err
		}
		return sshtransport.CommandResult{}, environmentError(
			CodeEnvironmentProbeFailed,
			"environment probe failed",
			phase,
			nodeID,
			err,
		)
	}
	if result.ExitCode != 0 {
		return sshtransport.CommandResult{}, environmentError(
			CodeEnvironmentProbeFailed,
			"environment probe failed",
			phase,
			nodeID,
			commandExitError{code: result.ExitCode},
		)
	}
	return result, nil
}

func parseOSRelease(output []byte) (id, version, family string, err error) {
	content := string(output)
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(key) == "" {
			return "", "", "", errors.New("os-release output is malformed")
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"`)
		switch key {
		case "ID":
			if id == "" {
				id = value
			}
		case "VERSION_ID":
			version = value
		}
	}
	if id == "" || version == "" {
		return "", "", "", errors.New("os-release output is incomplete")
	}
	return id, version, classifyOSFamily(content, id), nil
}

func classifyOSFamily(content, id string) string {
	lower := strings.ToLower(content)
	for _, debianID := range []string{"debian", "ubuntu", "raspbian"} {
		if id == debianID {
			return "debian"
		}
		if strings.Contains(lower, "id_like=") && strings.Contains(lower, debianID) {
			return "debian"
		}
		if strings.Contains(lower, "id="+debianID) || strings.Contains(lower, debianID) {
			return "debian"
		}
	}
	return "linux-other"
}

func oneToken(output []byte) (string, error) {
	fields := strings.Fields(string(output))
	if len(fields) != 1 {
		return "", errors.New("probe output is malformed")
	}
	return fields[0], nil
}

func normalizeArch(raw string) string {
	switch strings.ToLower(raw) {
	case "x86_64", "amd64":
		return "amd64"
	case "aarch64", "arm64":
		return "arm64"
	case "i386", "i486", "i586", "i686", "x86":
		return "386"
	}
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "arm") {
		return "arm"
	}
	return "unknown"
}

func parseSystemd(output []byte) (install.SystemdInfo, error) {
	value, err := oneToken(output)
	if err != nil {
		return install.SystemdInfo{}, err
	}
	switch value {
	case "run":
		return install.SystemdInfo{
			Available: true,
			Reason:    "/run/systemd/system exists",
			UnitDir:   "/etc/systemd/system",
		}, nil
	case "path":
		return install.SystemdInfo{
			Available: true,
			Reason:    "systemctl on PATH",
			UnitDir:   "/etc/systemd/system",
		}, nil
	case "none":
		return install.SystemdInfo{
			Available: false,
			Reason:    "no /run/systemd/system and systemctl not on PATH",
			UnitDir:   "/etc/systemd/system",
		}, nil
	default:
		return install.SystemdInfo{}, errors.New("systemd probe output is malformed")
	}
}

func parseRoot(output []byte) (bool, error) {
	value, err := oneToken(output)
	if err != nil {
		return false, err
	}
	uid, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return false, errors.New("uid probe output is malformed")
	}
	return uid == 0, nil
}

func environmentError(code domainerrors.Code, message, phase, nodeID string, cause error) error {
	domainErr := domainerrors.New(code, message).
		WithOp(operationEnvironment).
		WithContext(
			"event", eventEnvironmentProbe,
			"phase", phase,
			"node_id", nodeID,
		)
	if cause == nil {
		return domainErr
	}
	return domainErr.WithWrap(safeCause{cause: cause})
}

type safeCause struct {
	cause error
}

func (c safeCause) Error() string { return "environment probe operation failed" }

func (c safeCause) Unwrap() error { return c.cause }

type commandExitError struct {
	code int
}

func (e commandExitError) Error() string {
	return "remote environment command exited unsuccessfully (status " + strconv.Itoa(e.code) + ")"
}

func isNilRunner(runner CommandRunner) bool {
	if runner == nil {
		return true
	}
	value := reflect.ValueOf(runner)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}
