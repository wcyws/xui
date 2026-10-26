package xray

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestRuntimeStatusProviderStartConfiguredCoreWaitsForWrapperExecBeforeVerification(t *testing.T) {
	root := t.TempDir()
	binary := filepath.Join(root, "xray")
	shell, err := os.ReadFile("/bin/sh")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binary, shell, 0o755); err != nil {
		t.Fatal(err)
	}
	// A real ELF process with the required argv waits on stdin after exec.
	if err := os.WriteFile(filepath.Join(root, "run"), []byte("read -r hold\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	config := ConfiguredCore{Binary: binary, ConfigPath: filepath.Join(root, "config.json")}
	input, release, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	defer release.Close()
	// Model Type=simple returning with a real wrapper that has not exec'd yet.
	// The gate makes the pre-exec identity deterministic, without remote starts.
	process := exec.Command("/usr/bin/env", "-u", "xray.location.confdir", "-u", "XRAY_LOCATION_CONFDIR", "--",
		"/bin/sh", "-c", `read -r gate; exec "$@"`, "wrapper", config.Binary, "run", "-config", config.ConfigPath)
	process.Dir = root
	process.Stdin = input
	process.Env = append(os.Environ(), "xray.location.confdir=/unwanted", "XRAY_LOCATION_CONFDIR=/unwanted")
	provider := NewRuntimeStatusProvider()
	provider.serviceBinder = &startConfiguredCoreBinderFake{}
	provider.runner = startConfiguredCoreRunnerFunc(func(ctx context.Context, name string, args ...string) ([]byte, error) {
		switch {
		case name == "systemctl" && reflect.DeepEqual(args, []string{"is-active", runtimeStatusUnit}):
			return []byte("inactive\n"), startConfiguredCoreExitError{code: 3}
		case name == "systemctl" && reflect.DeepEqual(args, []string{"start", runtimeStatusUnit}):
			if err := process.Start(); err != nil {
				return nil, err
			}
			t.Cleanup(func() { _ = process.Process.Kill(); _ = process.Wait() })
			return nil, nil
		case name == "sleep":
			// Allow the wrapper's pending exec during the upstream confirmation delay.
			if _, err := release.Write([]byte("exec\n")); err != nil {
				return nil, err
			}
			return exec.CommandContext(ctx, name, args...).Output()
		case name == "systemctl" && reflect.DeepEqual(args, []string{"-q", "is-active", runtimeStatusUnit}):
			return nil, nil
		case name == "systemctl" && len(args) > 0 && args[0] == "show":
			return []byte(fmt.Sprintf("MainPID=%d\nExecMainStartTimestamp=Mon 2026-10-26 01:20:58 UTC\nExecMainStatus=0\n", process.Process.Pid)), nil
		default:
			return nil, fmt.Errorf("unexpected command %s %q", name, args)
		}
	})
	status, err := provider.StartConfiguredCore(context.Background(), config)
	if err != nil {
		t.Fatalf("StartConfiguredCore rejected the pending wrapper exec: %v", err)
	}
	if status.PID != process.Process.Pid || status.RSSBytes == 0 {
		t.Fatalf("StartConfiguredCore did not return the real process snapshot: %+v", status)
	}
}

type startConfiguredCoreRunnerFunc func(context.Context, string, ...string) ([]byte, error)

func (f startConfiguredCoreRunnerFunc) Output(ctx context.Context, name string, args ...string) ([]byte, error) {
	return f(ctx, name, args...)
}

func TestRuntimeStatusProviderStartConfiguredCoreBindsStartsAndVerifiesProcess(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "xray real")
	binary := filepath.Join(root, "xray link")
	if err := os.WriteFile(target, []byte("xray"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Base(target), binary); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(root, "config active.json")
	config := ConfiguredCore{Binary: binary, ConfigPath: configPath}

	const pid = 4242
	startedAt := time.Date(2026, time.August, 23, 12, 34, 56, 0, time.UTC)
	runner := &startConfiguredCoreCommandFake{
		responses: []startConfiguredCoreCommandResponse{
			{output: []byte("inactive\n"), err: startConfiguredCoreExitError{code: 3}},
			{},
			{},
			{},
			{output: []byte("MainPID=4242\nExecMainStartTimestamp=Sun 2026-08-23 12:34:56 UTC\nExecMainStatus=0\n")},
		},
	}
	binder := &startConfiguredCoreBinderFake{}
	provider := NewRuntimeStatusProvider()
	provider.runner = runner
	provider.serviceBinder = binder
	var readPaths []string
	provider.readFile = func(path string) ([]byte, error) {
		readPaths = append(readPaths, path)
		switch path {
		case "/proc/4242/status":
			return []byte("VmRSS:\t120000 kB\n"), nil
		case "/proc/4242/cmdline":
			return []byte(binary + "\x00run\x00-config\x00" + configPath + "\x00"), nil
		case "/proc/4242/environ":
			return []byte("xray.location.confdir=\x00XRAY_LOCATION_CONFDIR=\x00PATH=/usr/bin\x00"), nil
		default:
			return nil, fmt.Errorf("unexpected read path %q", path)
		}
	}
	fileInfo, err := os.Stat(binary)
	if err != nil {
		t.Fatal(err)
	}
	var statPaths []string
	provider.stat = func(path string) (os.FileInfo, error) {
		statPaths = append(statPaths, path)
		switch path {
		case binary, "/proc/4242/exe":
			return fileInfo, nil
		default:
			return nil, fmt.Errorf("unexpected stat path %q", path)
		}
	}

	got, err := provider.StartConfiguredCore(context.Background(), config)
	if err != nil {
		t.Fatalf("StartConfiguredCore() error = %v, want nil", err)
	}
	want := RuntimeStatus{
		PID:        pid,
		RSSBytes:   120000 * 1024,
		StartedAt:  startedAt,
		ExitStatus: 0,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("StartConfiguredCore() = %#v, want %#v", got, want)
	}
	if binder.binary != binary || binder.configPath != configPath {
		t.Fatalf("BindXrayService() received (%q, %q), want (%q, %q)", binder.binary, binder.configPath, binary, configPath)
	}
	wantCalls := []startConfiguredCoreCommandCall{
		{name: "systemctl", args: []string{"is-active", "xray.service"}},
		{name: "systemctl", args: []string{"start", "xray.service"}},
		{name: "sleep", args: []string{"1s"}},
		{name: "systemctl", args: []string{"-q", "is-active", "xray.service"}},
		{name: "systemctl", args: []string{
			"show",
			"xray.service",
			"--property=MainPID",
			"--property=ExecMainStartTimestamp",
			"--property=ExecMainStatus",
		}},
	}
	if !reflect.DeepEqual(runner.calls, wantCalls) {
		t.Fatalf("system commands = %#v, want %#v", runner.calls, wantCalls)
	}
	if !reflect.DeepEqual(statPaths, []string{binary, "/proc/4242/exe"}) {
		t.Fatalf("stat paths = %#v, want binary and /proc executable", statPaths)
	}
	if !reflect.DeepEqual(readPaths, []string{"/proc/4242/status", "/proc/4242/cmdline", "/proc/4242/environ"}) {
		t.Fatalf("read paths = %#v, want status, cmdline, environ", readPaths)
	}
}

func TestRuntimeStatusProviderStartConfiguredCoreAllowsStoppedStateBeforeBinding(t *testing.T) {
	for _, tt := range []struct {
		name     string
		state    string
		exitCode int
	}{
		{name: "inactive exit 4 for missing unit", state: "inactive", exitCode: 4},
		{name: "failed exit 3", state: "failed", exitCode: 3},
	} {
		t.Run(tt.name, func(t *testing.T) {
			provider, runner, binder, config, _ := newStartConfiguredCoreVerificationFixture(t, nil, nil, true)
			cause := errors.New("unit bind failed")
			binder.err = cause
			runner.responses = []startConfiguredCoreCommandResponse{{
				output: []byte(tt.state + "\n"),
				err:    startConfiguredCoreExitError{code: tt.exitCode},
			}}

			got, err := provider.StartConfiguredCore(context.Background(), config)
			if !errors.Is(err, cause) {
				t.Fatalf("StartConfiguredCore() error = %v, want binding cause %v", err, cause)
			}
			if got != (RuntimeStatus{}) {
				t.Fatalf("StartConfiguredCore() result = %#v, want zero result", got)
			}
			if !reflect.DeepEqual(runner.calls, []startConfiguredCoreCommandCall{{
				name: "systemctl",
				args: []string{"is-active", "xray.service"},
			}}) {
				t.Fatalf("system commands = %#v, want stopped-state probe only", runner.calls)
			}
			if binder.binary != config.Binary || binder.configPath != config.ConfigPath {
				t.Fatalf("BindXrayService() received (%q, %q), want configured paths", binder.binary, binder.configPath)
			}
		})
	}
}

func TestRuntimeStatusProviderStartConfiguredCoreRejectsInactiveRuntimeAfterStart(t *testing.T) {
	provider, runner, _, config, _ := newStartConfiguredCoreVerificationFixture(t, nil, nil, true)
	runner.responses[4] = startConfiguredCoreCommandResponse{
		output: []byte("MainPID=0\nExecMainStartTimestamp=Sun 2026-08-23 12:34:56 UTC\nExecMainStatus=23\n"),
	}
	provider.readFile = func(path string) ([]byte, error) {
		t.Fatalf("readFile(%q) called for an inactive runtime", path)
		return nil, nil
	}
	provider.stat = func(path string) (os.FileInfo, error) {
		t.Fatalf("stat(%q) called for an inactive runtime", path)
		return nil, nil
	}

	got, err := provider.StartConfiguredCore(context.Background(), config)
	if err == nil {
		t.Fatal("StartConfiguredCore() error = nil, want inactive runtime error")
	}
	want := RuntimeStatus{
		StartedAt:  time.Date(2026, time.August, 23, 12, 34, 56, 0, time.UTC),
		ExitStatus: 23,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("StartConfiguredCore() = %#v, want observed inactive status %#v", got, want)
	}
	if !reflect.DeepEqual(runner.calls, []startConfiguredCoreCommandCall{
		{name: "systemctl", args: []string{"is-active", "xray.service"}},
		{name: "systemctl", args: []string{"start", "xray.service"}},
		{name: "sleep", args: []string{"1s"}},
		{name: "systemctl", args: []string{"-q", "is-active", "xray.service"}},
		{name: "systemctl", args: []string{
			"show",
			"xray.service",
			"--property=MainPID",
			"--property=ExecMainStartTimestamp",
			"--property=ExecMainStatus",
		}},
	}) {
		t.Fatalf("system commands = %#v, want precondition, start, confirmation, and status only", runner.calls)
	}
}

func TestRuntimeStatusProviderStartConfiguredCoreRejectsActivatingState(t *testing.T) {
	provider, runner, binder, config, _ := newStartConfiguredCoreVerificationFixture(t, nil, nil, true)
	cause := startConfiguredCoreExitError{code: 3}
	runner.responses = []startConfiguredCoreCommandResponse{{
		output: []byte("activating\n"),
		err:    cause,
	}}

	got, err := provider.StartConfiguredCore(context.Background(), config)
	if !errors.Is(err, cause) {
		t.Fatalf("StartConfiguredCore() error = %v, want precondition cause %v", err, cause)
	}
	if got != (RuntimeStatus{}) {
		t.Fatalf("StartConfiguredCore() result = %#v, want zero result", got)
	}
	if binder.binary != "" || binder.configPath != "" {
		t.Fatal("BindXrayService was called for an activating service")
	}
}

func TestRuntimeStatusProviderStartConfiguredCorePreservesFailureCauses(t *testing.T) {
	tests := []struct {
		name       string
		phase      string
		cause      error
		setFailure func(*startConfiguredCoreCommandFake, *startConfiguredCoreBinderFake, error)
	}{
		{
			name:  "bind",
			phase: "bind",
			cause: errors.New("bind cause"),
			setFailure: func(_ *startConfiguredCoreCommandFake, binder *startConfiguredCoreBinderFake, cause error) {
				binder.err = cause
			},
		},
		{
			name:  "start",
			phase: "start",
			cause: errors.New("start cause"),
			setFailure: func(runner *startConfiguredCoreCommandFake, _ *startConfiguredCoreBinderFake, cause error) {
				runner.responses[1].err = cause
			},
		},
		{
			name:  "confirmation wait",
			phase: "start-confirm",
			cause: errors.New("wait cause"),
			setFailure: func(runner *startConfiguredCoreCommandFake, _ *startConfiguredCoreBinderFake, cause error) {
				runner.responses[2].err = cause
			},
		},
		{
			name:  "not active after confirmation",
			phase: "start-confirm",
			cause: startConfiguredCoreExitError{code: 3},
			setFailure: func(runner *startConfiguredCoreCommandFake, _ *startConfiguredCoreBinderFake, cause error) {
				runner.responses[3].err = cause
			},
		},
		{
			name:  "status",
			phase: "status",
			cause: errors.New("status cause"),
			setFailure: func(runner *startConfiguredCoreCommandFake, _ *startConfiguredCoreBinderFake, cause error) {
				runner.responses[4].err = cause
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, runner, binder, config, _ := newStartConfiguredCoreVerificationFixture(t, nil, nil, true)
			tt.setFailure(runner, binder, tt.cause)

			got, err := provider.StartConfiguredCore(context.Background(), config)
			if !errors.Is(err, tt.cause) {
				t.Fatalf("StartConfiguredCore() error = %v, want %s cause %v", err, tt.phase, tt.cause)
			}
			if got != (RuntimeStatus{}) {
				t.Fatalf("StartConfiguredCore() result = %#v, want zero result before status verification", got)
			}
			for _, call := range runner.calls {
				if call.name == "systemctl" && len(call.args) > 0 && call.args[0] == "stop" {
					t.Fatalf("unexpected automatic stop after %s failure: %#v", tt.phase, runner.calls)
				}
			}
		})
	}
}

func TestRuntimeStatusProviderStartConfiguredCoreRetainsObservedStatusOnBindingMismatch(t *testing.T) {
	tests := []struct {
		name          string
		cmdline       string
		environ       string
		processSame   bool
		wantErrorText string
	}{
		{
			name:          "executable identity",
			processSame:   false,
			wantErrorText: "executable identity",
		},
		{
			name:          "exact argv",
			cmdline:       "wrong-binary\x00run\x00-config\x00wrong-config\x00",
			processSame:   true,
			wantErrorText: "argv",
		},
		{
			name:          "confdir environment",
			environ:       "xray.location.confdir=/tmp/confdir\x00",
			processSame:   true,
			wantErrorText: "xray.location.confdir",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, runner, _, config, wantStatus := newStartConfiguredCoreVerificationFixture(t, []byte(tt.cmdline), []byte(tt.environ), tt.processSame)
			got, err := provider.StartConfiguredCore(context.Background(), config)
			if err == nil || !strings.Contains(err.Error(), tt.wantErrorText) {
				t.Fatalf("StartConfiguredCore() error = %v, want %q mismatch", err, tt.wantErrorText)
			}
			if !reflect.DeepEqual(got, wantStatus) {
				t.Fatalf("StartConfiguredCore() result = %#v, want observed %#v", got, wantStatus)
			}
			if len(runner.calls) != 5 {
				t.Fatalf("system commands = %#v, want precondition, start, confirmation, and status only", runner.calls)
			}
			for _, call := range runner.calls {
				if call.name == "systemctl" && len(call.args) > 0 && call.args[0] == "stop" {
					t.Fatalf("unexpected automatic stop after binding mismatch: %#v", runner.calls)
				}
			}
		})
	}
}

func newStartConfiguredCoreVerificationFixture(t *testing.T, cmdline, environ []byte, processSame bool) (*RuntimeStatusProvider, *startConfiguredCoreCommandFake, *startConfiguredCoreBinderFake, ConfiguredCore, RuntimeStatus) {
	t.Helper()
	root := t.TempDir()
	binary := filepath.Join(root, "xray")
	if err := os.WriteFile(binary, []byte("xray"), 0o755); err != nil {
		t.Fatal(err)
	}
	config := ConfiguredCore{
		Binary:     binary,
		ConfigPath: filepath.Join(root, "config active.json"),
	}
	const pid = 4242
	wantStatus := RuntimeStatus{
		PID:        pid,
		RSSBytes:   120000 * 1024,
		StartedAt:  time.Date(2026, time.August, 23, 12, 34, 56, 0, time.UTC),
		ExitStatus: 0,
	}
	if len(cmdline) == 0 {
		cmdline = []byte(config.Binary + "\x00run\x00-config\x00" + config.ConfigPath + "\x00")
	}
	if len(environ) == 0 {
		environ = []byte("PATH=/usr/bin\x00")
	}
	runner := &startConfiguredCoreCommandFake{
		responses: []startConfiguredCoreCommandResponse{
			{output: []byte("inactive\n"), err: startConfiguredCoreExitError{code: 3}},
			{},
			{},
			{},
			{output: []byte("MainPID=4242\nExecMainStartTimestamp=Sun 2026-08-23 12:34:56 UTC\nExecMainStatus=0\n")},
		},
	}
	binder := &startConfiguredCoreBinderFake{}
	provider := NewRuntimeStatusProvider()
	provider.runner = runner
	provider.serviceBinder = binder
	provider.readFile = func(path string) ([]byte, error) {
		switch path {
		case "/proc/4242/status":
			return []byte("VmRSS:\t120000 kB\n"), nil
		case "/proc/4242/cmdline":
			return cmdline, nil
		case "/proc/4242/environ":
			return environ, nil
		default:
			return nil, fmt.Errorf("unexpected read path %q", path)
		}
	}
	wantFile, err := os.Stat(binary)
	if err != nil {
		t.Fatal(err)
	}
	processFile := wantFile
	if !processSame {
		other := filepath.Join(root, "other")
		if err := os.WriteFile(other, []byte("other"), 0o755); err != nil {
			t.Fatal(err)
		}
		processFile, err = os.Stat(other)
		if err != nil {
			t.Fatal(err)
		}
	}
	provider.stat = func(path string) (os.FileInfo, error) {
		switch path {
		case config.Binary:
			return wantFile, nil
		case "/proc/4242/exe":
			return processFile, nil
		default:
			return nil, fmt.Errorf("unexpected stat path %q", path)
		}
	}
	return provider, runner, binder, config, wantStatus
}

type startConfiguredCoreCommandResponse struct {
	output []byte
	err    error
}

type startConfiguredCoreCommandCall struct {
	name string
	args []string
}

type startConfiguredCoreCommandFake struct {
	responses []startConfiguredCoreCommandResponse
	calls     []startConfiguredCoreCommandCall
}

func (f *startConfiguredCoreCommandFake) Output(_ context.Context, name string, args ...string) ([]byte, error) {
	f.calls = append(f.calls, startConfiguredCoreCommandCall{
		name: name,
		args: append([]string(nil), args...),
	})
	if len(f.calls) > len(f.responses) {
		return nil, fmt.Errorf("unexpected command %q %v", name, args)
	}
	response := f.responses[len(f.calls)-1]
	return response.output, response.err
}

type startConfiguredCoreBinderFake struct {
	binary     string
	configPath string
	err        error
}

func (f *startConfiguredCoreBinderFake) BindXrayService(binary, configPath string) error {
	f.binary = binary
	f.configPath = configPath
	return f.err
}

type startConfiguredCoreExitError struct{ code int }

func (e startConfiguredCoreExitError) Error() string { return fmt.Sprintf("exit status %d", e.code) }

func (e startConfiguredCoreExitError) ExitCode() int { return e.code }

var _ error = startConfiguredCoreExitError{}
