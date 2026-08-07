package install

import (
	"bytes"
	"os/exec"
	"strings"
	"time"
)

// CommandRunner abstracts execution of external processes. The default
// implementation [ExecRunner] shells out via os/exec; tests inject a fake to
// record calls and simulate failures (e.g. daemon-reload) deterministically.
type CommandRunner interface {
	// Run executes name with args and returns nil on a successful exit. The
	// combined output is discarded; use Output when stdout is needed.
	Run(name string, args ...string) error
	// Output executes name with args and returns its stdout on success.
	Output(name string, args ...string) ([]byte, error)
}

// ExecRunner is the CommandRunner implementation backed by os/exec.
type ExecRunner struct{}

// Run implements CommandRunner.
func (ExecRunner) Run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return &execError{cmd: append([]string{name}, args...), out: out, err: err}
	}
	return nil
}

// Output implements CommandRunner.
func (ExecRunner) Output(name string, args ...string) ([]byte, error) {
	cmd := exec.Command(name, args...)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &bytes.Buffer{}
	if err := cmd.Run(); err != nil {
		return nil, &execError{cmd: append([]string{name}, args...), err: err}
	}
	return stdout.Bytes(), nil
}

// execError wraps an os/exec failure with the command line for diagnostics
// while preserving the underlying error via Unwrap.
type execError struct {
	cmd []string
	out []byte
	err error
}

func (e *execError) Error() string {
	s := "exec failed: " + strings.Join(e.cmd, " ")
	if len(e.out) > 0 {
		s += ": " + strings.TrimSpace(string(e.out))
	}
	if e.err != nil {
		s += " (" + e.err.Error() + ")"
	}
	return s
}

func (e *execError) Unwrap() error { return e.err }

// VersionReader reads the version string of an installed binary. The default
// implementation [ExecVersionReader] runs "<binary> --version" and returns the
// first whitespace-delimited token after the command name on the first line, a
// shape common to Go CLIs built with a "version" style subcommand. Tests inject
// a fake to avoid executing real binaries.
type VersionReader interface {
	Read(binaryPath string) (string, error)
}

// ExecVersionReader is the VersionReader implementation that runs the binary.
type ExecVersionReader struct {
	Runner CommandRunner
}

// Read implements VersionReader by running "<binary> --version" and returning
// the version token from the first output line.
func (v ExecVersionReader) Read(binaryPath string) (string, error) {
	runner := v.Runner
	if runner == nil {
		runner = ExecRunner{}
	}
	out, err := runner.Output(binaryPath, "--version")
	if err != nil {
		return "", err
	}
	return parseVersionToken(string(out)), nil
}

// parseVersionToken extracts the version from the first non-empty line of a
// "--version" style report. It tolerates the common shapes:
//
//	"xnode-agent 1.2.3"          -> "1.2.3"
//	"xnode-agent version 1.2.3"  -> "1.2.3"
//	"1.2.3"                       -> "1.2.3"
//
// by taking the last whitespace-delimited token of the first line. Empty or
// whitespace-only output yields "".
func parseVersionToken(out string) string {
	lines := strings.Split(out, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		return fields[len(fields)-1]
	}
	return ""
}

// Clock abstracts reading the current time so result timestamps are
// deterministic in tests.
type Clock interface {
	Now() time.Time
}

// RealClock is the Clock implementation backed by time.Now.
type RealClock struct{}

// Now implements Clock.
func (RealClock) Now() time.Time { return time.Now() }
