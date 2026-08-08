package xray

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestTestConfigUsesOfficialArgumentsAndPreservesSuccessOutput(t *testing.T) {
	const stdout = "fake stdout\n"
	const stderr = "fake stderr\n"

	argsFile := filepath.Join(t.TempDir(), "argv")
	binary := writeFakeXray(t, fakeXrayOptions{
		ArgsFile: argsFile,
		Stdout:   stdout,
		Stderr:   stderr,
		Exit:     0,
	})
	configPath := filepath.Join(t.TempDir(), "config with spaces;not-a-command.json")

	got, err := TestConfig(binary, configPath)
	if err != nil {
		t.Fatalf("TestConfig() error = %v, want nil", err)
	}

	want := TestResult{
		Started:  true,
		ExitCode: 0,
		Stdout:   stdout,
		Stderr:   stderr,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("TestConfig() result = %#v, want %#v", got, want)
	}

	wantArgs := []string{"run", "-test", "-c", configPath}
	if gotArgs := readArgsFile(t, argsFile); !reflect.DeepEqual(gotArgs, wantArgs) {
		t.Fatalf("fake executable argv = %#v, want %#v", gotArgs, wantArgs)
	}
}

func TestTestConfigReturnsTypedErrorForConfigurationExit(t *testing.T) {
	const stdout = "config stdout\n"
	const stderr = "config stderr\n"

	binary := writeFakeXray(t, fakeXrayOptions{
		Stdout: stdout,
		Stderr: stderr,
		Exit:   23,
	})

	got, err := TestConfig(binary, filepath.Join(t.TempDir(), "config.json"))
	if err == nil {
		t.Fatal("TestConfig() error = nil, want configuration failure")
	}
	if !errors.Is(err, ErrConfigTestFailed) {
		t.Fatalf("errors.Is(err, ErrConfigTestFailed) = false, error = %v", err)
	}
	if !errors.Is(err, ErrConfigInvalid) {
		t.Fatalf("errors.Is(err, ErrConfigInvalid) = false, error = %v", err)
	}

	var testErr *TestConfigError
	if !errors.As(err, &testErr) {
		t.Fatalf("errors.As(err, *TestConfigError) = false, error = %v", err)
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("errors.As(err, *exec.ExitError) = false, error = %v", err)
	}

	if !reflect.DeepEqual(got, TestResult{
		Started:  true,
		ExitCode: 23,
		Stdout:   stdout,
		Stderr:   stderr,
	}) {
		t.Fatalf("TestConfig() result = %#v, want preserved exit-23 result", got)
	}
	if !reflect.DeepEqual(testErr.Result, got) {
		t.Fatalf("typed error result = %#v, want %#v", testErr.Result, got)
	}
}

func TestTestConfigReturnsTypedErrorForOtherNonzeroExit(t *testing.T) {
	const stdout = "other stdout\n"
	const stderr = "other stderr\n"

	binary := writeFakeXray(t, fakeXrayOptions{
		Stdout: stdout,
		Stderr: stderr,
		Exit:   17,
	})

	got, err := TestConfig(binary, filepath.Join(t.TempDir(), "config.json"))
	if err == nil {
		t.Fatal("TestConfig() error = nil, want nonzero-exit failure")
	}
	if !errors.Is(err, ErrConfigTestFailed) {
		t.Fatalf("errors.Is(err, ErrConfigTestFailed) = false, error = %v", err)
	}
	if errors.Is(err, ErrConfigInvalid) {
		t.Fatalf("errors.Is(err, ErrConfigInvalid) = true for exit 17, error = %v", err)
	}

	var testErr *TestConfigError
	if !errors.As(err, &testErr) {
		t.Fatalf("errors.As(err, *TestConfigError) = false, error = %v", err)
	}
	if !reflect.DeepEqual(got, TestResult{
		Started:  true,
		ExitCode: 17,
		Stdout:   stdout,
		Stderr:   stderr,
	}) {
		t.Fatalf("TestConfig() result = %#v, want preserved exit-17 result", got)
	}
}

func TestTestConfigClassifiesMissingBinary(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "missing-xray")

	got, err := TestConfig(binary, filepath.Join(t.TempDir(), "config.json"))
	if err == nil {
		t.Fatal("TestConfig() error = nil, want missing-binary failure")
	}
	if !errors.Is(err, ErrBinaryNotFound) {
		t.Fatalf("errors.Is(err, ErrBinaryNotFound) = false, error = %v", err)
	}
	var pathErr *os.PathError
	if !errors.As(err, &pathErr) || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing-binary cause is not locatable as a path-not-found error: %v", err)
	}

	var testErr *TestConfigError
	if !errors.As(err, &testErr) {
		t.Fatalf("errors.As(err, *TestConfigError) = false, error = %v", err)
	}
	if got != (TestResult{}) {
		t.Fatalf("TestConfig() result = %#v, want not-started zero result", got)
	}
	if testErr.Binary != binary {
		t.Fatalf("typed error binary = %q, want %q", testErr.Binary, binary)
	}
}

type fakeXrayOptions struct {
	ArgsFile string
	Stdout   string
	Stderr   string
	Exit     int
}

func writeFakeXray(t *testing.T, options fakeXrayOptions) string {
	t.Helper()

	binary := filepath.Join(t.TempDir(), "fake xray")
	if options.ArgsFile == "" {
		options.ArgsFile = filepath.Join(t.TempDir(), "unused-argv")
	}
	script := fmt.Sprintf(`#!/bin/sh
set -eu
printf '%%s\n' "$@" > '%s'
printf '%%s' '%s'
printf '%%s' '%s' >&2
exit %d
`, shellSingleQuoteValue(options.ArgsFile), shellSingleQuoteValue(options.Stdout), shellSingleQuoteValue(options.Stderr), options.Exit)
	if err := os.WriteFile(binary, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake xray: %v", err)
	}
	return binary
}

func shellSingleQuoteValue(value string) string {
	return strings.ReplaceAll(value, "'", "'\\''")
}

func readArgsFile(t *testing.T, path string) []string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fake argv: %v", err)
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}
