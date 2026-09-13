package deploy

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

	"github.com/wcyws/xui/internal/node/xray"
)

func TestCheckCandidateConfigUsesExistingTestConfig(t *testing.T) {
	const (
		revisionID = "revision-candidate-7"
		stdout     = "candidate stdout\n"
		stderr     = "candidate stderr\n"
	)

	argsFile := filepath.Join(t.TempDir(), "argv")
	binary := writeCheckCandidateFakeXray(t, checkCandidateFakeXrayOptions{
		ArgsFile: argsFile,
		Stdout:   stdout,
		Stderr:   stderr,
		Exit:     0,
	})
	dir := t.TempDir()
	configPath := filepath.Join(dir, "candidate config;not-a-command.json")
	sentinels := map[string][]byte{
		configPath: []byte(`{"candidate":"temporary"}
`),
		filepath.Join(dir, "effective-config.json"): []byte(`{"effective":"keep"}
`),
		filepath.Join(dir, "traffic-policy.json"): []byte(`{"policy":"keep"}
`),
	}
	writeCheckCandidateSentinels(t, sentinels)

	got, err := CheckCandidateConfig(revisionID, binary, configPath)
	if err != nil {
		t.Fatalf("CheckCandidateConfig() error = %v, want nil", err)
	}
	assertCheckCandidateSentinelsUnchanged(t, sentinels)

	want := ConfigCheckResult{
		RevisionID: revisionID,
		TestResult: xray.TestResult{
			Started:  true,
			ExitCode: 0,
			Stdout:   stdout,
			Stderr:   stderr,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CheckCandidateConfig() = %#v, want %#v", got, want)
	}

	wantArgs := []string{"run", "-test", "-c", configPath}
	if gotArgs := readCheckCandidateArgs(t, argsFile); !reflect.DeepEqual(gotArgs, wantArgs) {
		t.Fatalf("fake executable argv = %#v, want %#v", gotArgs, wantArgs)
	}
}

func TestCheckCandidateConfigPreservesProviderFailure(t *testing.T) {
	const (
		revisionID = "revision-rejected-8"
		stdout     = "rejected stdout\n"
		stderr     = "rejected stderr\n"
	)

	binary := writeCheckCandidateFakeXray(t, checkCandidateFakeXrayOptions{
		Stdout: stdout,
		Stderr: stderr,
		Exit:   23,
	})
	dir := t.TempDir()
	configPath := filepath.Join(dir, "rejected candidate.json")
	sentinels := map[string][]byte{
		configPath: []byte(`{"candidate":"rejected"}
`),
		filepath.Join(dir, "effective-config.json"): []byte(`{"effective":"keep"}
`),
		filepath.Join(dir, "traffic-policy.json"): []byte(`{"policy":"keep"}
`),
	}
	writeCheckCandidateSentinels(t, sentinels)

	got, err := CheckCandidateConfig(revisionID, binary, configPath)
	if err == nil {
		t.Fatal("CheckCandidateConfig() error = nil, want provider failure")
	}
	assertCheckCandidateSentinelsUnchanged(t, sentinels)
	if !errors.Is(err, xray.ErrConfigInvalid) || !errors.Is(err, xray.ErrConfigTestFailed) {
		t.Fatalf("provider error categories were not preserved: %v", err)
	}
	testErr, ok := err.(*xray.TestConfigError)
	if !ok {
		t.Fatalf("CheckCandidateConfig() error type = %T, want *xray.TestConfigError", err)
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("provider exit cause was not preserved: %v", err)
	}

	wantResult := xray.TestResult{
		Started:  true,
		ExitCode: 23,
		Stdout:   stdout,
		Stderr:   stderr,
	}
	if got != (ConfigCheckResult{RevisionID: revisionID, TestResult: wantResult}) {
		t.Fatalf("CheckCandidateConfig() = %#v, want revision and rejected result", got)
	}
	if testErr.Result != wantResult || testErr.Binary != binary || testErr.ConfigPath != configPath {
		t.Fatalf("provider error details = %#v, want exact provider details", testErr)
	}
}

func TestCheckCandidateConfigPreservesMissingBinaryFailure(t *testing.T) {
	revisionID := "revision-missing-binary-9"
	binary := filepath.Join(t.TempDir(), "missing xray")
	configPath := filepath.Join(t.TempDir(), "candidate.json")

	got, err := CheckCandidateConfig(revisionID, binary, configPath)
	if err == nil {
		t.Fatal("CheckCandidateConfig() error = nil, want missing-binary failure")
	}
	if !errors.Is(err, xray.ErrBinaryNotFound) || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("provider missing-binary cause was not preserved: %v", err)
	}
	var pathErr *os.PathError
	if !errors.As(err, &pathErr) {
		t.Fatalf("provider path cause was not preserved: %v", err)
	}

	if got != (ConfigCheckResult{RevisionID: revisionID}) {
		t.Fatalf("CheckCandidateConfig() = %#v, want revision and zero result", got)
	}
}

type checkCandidateFakeXrayOptions struct {
	ArgsFile string
	Stdout   string
	Stderr   string
	Exit     int
}

func writeCheckCandidateFakeXray(t *testing.T, options checkCandidateFakeXrayOptions) string {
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
`, checkCandidateShellQuote(options.ArgsFile), checkCandidateShellQuote(options.Stdout), checkCandidateShellQuote(options.Stderr), options.Exit)
	if err := os.WriteFile(binary, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake xray: %v", err)
	}
	return binary
}

func checkCandidateShellQuote(value string) string {
	return strings.ReplaceAll(value, "'", "'\\''")
}

func readCheckCandidateArgs(t *testing.T, path string) []string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fake argv: %v", err)
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

func writeCheckCandidateSentinels(t *testing.T, sentinels map[string][]byte) {
	t.Helper()

	for path, contents := range sentinels {
		if err := os.WriteFile(path, contents, 0o600); err != nil {
			t.Fatalf("write sentinel %q: %v", path, err)
		}
	}
}

func assertCheckCandidateSentinelsUnchanged(t *testing.T, want map[string][]byte) {
	t.Helper()

	for path, wantContents := range want {
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read sentinel %q: %v", path, err)
		}
		if !reflect.DeepEqual(got, wantContents) {
			t.Fatalf("sentinel %q changed from %q to %q", path, wantContents, got)
		}
	}
}
