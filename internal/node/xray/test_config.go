// Package xray contains the node-local boundary for the Xray runtime.
package xray

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

var (
	// ErrBinaryNotFound identifies a TestConfig failure where the requested
	// executable could not be found or started because it does not exist.
	ErrBinaryNotFound = errors.New("xray test binary not found")

	// ErrConfigTestFailed identifies a TestConfig failure reported by a
	// started Xray process with a nonzero exit status.
	ErrConfigTestFailed = errors.New("xray configuration test failed")

	// ErrConfigInvalid identifies the Xray configuration-test exit status 23.
	// It also matches ErrConfigTestFailed because exit 23 is one kind of
	// nonzero configuration-test failure.
	ErrConfigInvalid = errors.New("xray configuration rejected")
)

// TestResult is the observable result of an Xray configuration-test process.
// Stdout and Stderr are preserved exactly as emitted by the process. Started
// is false when the executable could not be started; in that case ExitCode has
// no process exit status and remains at its zero value.
type TestResult struct {
	Started  bool
	ExitCode int
	Stdout   string
	Stderr   string
}

// TestConfigError describes a failed TestConfig invocation. Its Result keeps
// the process output and exit status available alongside the returned error.
// The underlying os/exec error is retained through Unwrap, so callers can use
// errors.As for *exec.ExitError and errors.Is for exec.ErrNotFound or
// os.ErrNotExist.
type TestConfigError struct {
	Binary     string
	ConfigPath string
	Result     TestResult

	kind  error
	cause error
}

// Error implements error.
func (e *TestConfigError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if !e.Result.Started {
		return fmt.Sprintf("xray config test: binary=%q config=%q: %v", e.Binary, e.ConfigPath, e.kind)
	}
	return fmt.Sprintf(
		"xray config test: binary=%q config=%q exit_code=%d: %v",
		e.Binary,
		e.ConfigPath,
		e.Result.ExitCode,
		e.kind,
	)
}

// Is makes the failure category stable for errors.Is callers. Exit 23
// matches both ErrConfigInvalid and the broader ErrConfigTestFailed category.
func (e *TestConfigError) Is(target error) bool {
	if e == nil {
		return false
	}
	return target == e.kind || (e.kind == ErrConfigInvalid && target == ErrConfigTestFailed)
}

// Unwrap preserves the underlying os/exec error for errors.Is/errors.As.
func (e *TestConfigError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

// TestConfig executes the official Xray configuration test:
//
//	xray run -test -c <configPath>
//
// The command is passed as an argument array, without shell interpolation.
// A successful Xray process returns its captured output and a nil error. A
// nonzero process exit returns both the captured result and a typed error.
func TestConfig(binary, configPath string) (TestResult, error) {
	args := []string{"run", "-test", "-c", configPath}
	cmd := exec.CommandContext(context.Background(), binary, args...)
	// Match the managed single-config service: inherited confdir variables
	// otherwise make Xray append extra files even with an explicit -c.
	environ := os.Environ()
	cmd.Env = make([]string, 0, len(environ))
	for _, entry := range environ {
		name, _, _ := strings.Cut(entry, "=")
		if name != "xray.location.confdir" && name != "XRAY_LOCATION_CONFDIR" {
			cmd.Env = append(cmd.Env, entry)
		}
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	runErr := cmd.Run()
	result := TestResult{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}
	if cmd.ProcessState != nil {
		result.Started = true
		result.ExitCode = cmd.ProcessState.ExitCode()
	}
	if runErr == nil {
		return result, nil
	}

	kind := ErrConfigTestFailed
	if errors.Is(runErr, exec.ErrNotFound) || errors.Is(runErr, os.ErrNotExist) {
		kind = ErrBinaryNotFound
	} else if result.Started && result.ExitCode == 23 {
		kind = ErrConfigInvalid
	}

	return result, &TestConfigError{
		Binary:     binary,
		ConfigPath: configPath,
		Result:     result,
		kind:       kind,
		cause:      runErr,
	}
}
