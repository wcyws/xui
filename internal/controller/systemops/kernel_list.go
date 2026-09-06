package systemops

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/sshtransport"
)

const (
	// CodeKernelListFailed identifies a failed available-kernel read.
	CodeKernelListFailed derrors.Code = "systemops.kernel_list_failed"
	// EventKernelList identifies the available-kernel read operation.
	EventKernelList = "KERNEL_LIST"

	operationKernelList         = "systemops.KernelListReader.ListAvailableKernels"
	aptAvailablePackagesCommand = "apt-cache dumpavail"
	phaseAptPackages            = "apt_packages"
)

// KernelPackage is one available Debian kernel image package.
type KernelPackage struct {
	Name         string
	Version      string
	Architecture string
}

// KernelListReader reads available kernel packages through the caller-owned
// C05-F04 runner. It owns no connection, persistence, cache, or Snapshot
// lifecycle.
type KernelListReader struct {
	runner CommandRunner
}

// NewKernelListReader binds the caller-owned C05-F04 runner.
func NewKernelListReader(runner CommandRunner) *KernelListReader {
	return &KernelListReader{runner: runner}
}

// ListAvailableKernels executes the fixed read-only kernel-list commands in
// order and returns a deterministic result. Any command or parsing failure
// stops the sequence and returns a zero result.
func (r *KernelListReader) ListAvailableKernels(ctx context.Context, nodeID string) ([]KernelPackage, error) {
	if nodeID == "" {
		return nil, kernelListError(
			derrors.CodeInvalid,
			"kernel list node ID is invalid",
			phaseNodeID,
			nodeID,
			errors.New("node ID is empty"),
		)
	}

	osRelease, err := r.run(ctx, nodeID, osReleaseCommand, phaseOSRelease)
	if err != nil {
		return nil, err
	}
	osID, osVersion, err := parseOSRelease(osRelease.Stdout)
	if err != nil {
		return nil, kernelListError(CodeKernelListFailed, "kernel list read failed", phaseOSRelease, nodeID, err)
	}
	if osID != "debian" || (osVersion != "12" && osVersion != "13") {
		return nil, kernelListError(
			CodeKernelListFailed,
			"kernel list read failed",
			phaseOSRelease,
			nodeID,
			errors.New("unsupported operating system"),
		)
	}

	availablePackages, err := r.run(ctx, nodeID, aptAvailablePackagesCommand, phaseAptPackages)
	if err != nil {
		return nil, err
	}
	packages, err := parseAvailableKernels(availablePackages.Stdout)
	if err != nil {
		return nil, kernelListError(CodeKernelListFailed, "kernel list read failed", phaseAptPackages, nodeID, err)
	}
	return packages, nil
}

func (r *KernelListReader) run(ctx context.Context, nodeID, command, phase string) (sshtransport.CommandResult, error) {
	if err := ctx.Err(); err != nil {
		return sshtransport.CommandResult{}, kernelListError(
			CodeKernelListFailed,
			"kernel list read failed",
			phase,
			nodeID,
			context.Cause(ctx),
		)
	}
	result, err := r.runner.Run(ctx, nodeID, command, nil)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return sshtransport.CommandResult{}, kernelListError(
			CodeKernelListFailed,
			"kernel list read failed",
			phase,
			nodeID,
			context.Cause(ctx),
		)
	}
	if err != nil {
		return sshtransport.CommandResult{}, kernelListError(
			CodeKernelListFailed,
			"kernel list read failed",
			phase,
			nodeID,
			err,
		)
	}
	if result.ExitCode != 0 {
		return sshtransport.CommandResult{}, kernelListError(
			CodeKernelListFailed,
			"kernel list read failed",
			phase,
			nodeID,
			kernelListCommandExitError{code: result.ExitCode},
		)
	}
	return result, nil
}

func parseAvailableKernels(output []byte) ([]KernelPackage, error) {
	packages := make([]KernelPackage, 0)
	fields := make(map[string]string)
	hasField := false
	flush := func() {
		name := strings.TrimSpace(fields["Package"])
		version := strings.TrimSpace(fields["Version"])
		architecture := strings.TrimSpace(fields["Architecture"])
		if name != "" && version != "" && architecture != "" && isKernelImagePackage(name) {
			packages = append(packages, KernelPackage{
				Name:         name,
				Version:      version,
				Architecture: architecture,
			})
		}
		fields = make(map[string]string)
		hasField = false
	}

	for _, rawLine := range strings.Split(string(output), "\n") {
		line := strings.TrimSuffix(rawLine, "\r")
		if strings.TrimSpace(line) == "" {
			if hasField {
				flush()
			}
			continue
		}
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			if !hasField {
				return nil, errors.New("apt package output is malformed")
			}
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(key) == "" {
			return nil, errors.New("apt package output is malformed")
		}
		key = strings.TrimSpace(key)
		if _, exists := fields[key]; exists {
			return nil, errors.New("apt package output is malformed")
		}
		fields[key] = strings.TrimSpace(value)
		hasField = true
	}
	if hasField {
		flush()
	}

	unique := make(map[KernelPackage]struct{}, len(packages))
	result := make([]KernelPackage, 0, len(packages))
	for _, pkg := range packages {
		if _, ok := unique[pkg]; ok {
			continue
		}
		unique[pkg] = struct{}{}
		result = append(result, pkg)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Name != result[j].Name {
			return result[i].Name < result[j].Name
		}
		if result[i].Version != result[j].Version {
			return result[i].Version < result[j].Version
		}
		return result[i].Architecture < result[j].Architecture
	})
	return result, nil
}

func isKernelImagePackage(name string) bool {
	const prefix = "linux-image-"
	if !strings.HasPrefix(name, prefix) {
		return false
	}
	name = strings.TrimPrefix(name, prefix)
	for _, architecture := range []string{"amd64", "arm64"} {
		suffix := "-" + architecture
		if strings.HasSuffix(name, suffix) {
			version := strings.TrimSuffix(name, suffix)
			return version != "" && !strings.ContainsAny(version, " \t\r\n")
		}
	}
	return false
}

func kernelListError(code derrors.Code, message, phase, nodeID string, cause error) error {
	err := derrors.New(code, message).
		WithOp(operationKernelList).
		WithContext(
			"event", EventKernelList,
			"phase", phase,
			"node_id", nodeID,
		)
	if cause == nil {
		return err
	}
	return err.WithWrap(kernelListCause{cause: cause})
}

type kernelListCause struct {
	cause error
}

func (c kernelListCause) Error() string { return "kernel list operation failed" }

func (c kernelListCause) Unwrap() error { return c.cause }

type kernelListCommandExitError struct {
	code int
}

func (e kernelListCommandExitError) Error() string {
	return "remote kernel list command exited unsuccessfully (status " + strconv.Itoa(e.code) + ")"
}
