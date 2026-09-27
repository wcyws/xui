package xray

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestReplaceHysteriaUsersRejectedCheckKeepsActiveFile(t *testing.T) {
	core, checks, commands := controlledHysteriaCommands(t, "")
	old := []byte(`{"old":"effective"}`)
	if err := os.WriteFile(core.ConfigPath, old, 0o640); err != nil {
		t.Fatal(err)
	}
	result, err := NewRuntimeStatusProvider().ReplaceHysteriaUsers(context.Background(), core, []byte(`{"invalid":true}`))
	if !errors.Is(err, ErrConfigInvalid) || !strings.Contains(err.Error(), "phase=check") {
		t.Fatalf("check error = %v, want preserved official check category and phase", err)
	}
	var checkErr *TestConfigError
	if !errors.As(err, &checkErr) || !checkErr.Result.Started || checkErr.Result.ExitCode != 23 {
		t.Fatalf("typed check result/error = %#v, %v", checkErr, err)
	}
	if result.ConfigReplaced || result.RuntimeStatus != (RuntimeStatus{}) {
		t.Fatalf("rejected check changed result flags: %#v", result)
	}
	assertControlledHysteriaFiles(t, core.ConfigPath, old, 0o640, checks, commands, 1, 0)
}

func TestReplaceHysteriaUsersPreservesRestartCause(t *testing.T) {
	core, checks, commands := controlledHysteriaCommands(t, "restart-fail")
	if err := os.WriteFile(core.ConfigPath, []byte(`{"old":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	filtered := []byte(`{"new":true}`)
	result, err := NewRuntimeStatusProvider().ReplaceHysteriaUsers(context.Background(), core, filtered)
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 7 || !strings.Contains(err.Error(), "phase=restart") {
		t.Fatalf("restart error = %v, want original command exit 7", err)
	}
	if !result.ConfigReplaced || result.RuntimeStatus != (RuntimeStatus{}) {
		t.Fatalf("restart result = %#v", result)
	}
	assertControlledHysteriaFiles(t, core.ConfigPath, filtered, 0o600, checks, commands, 1, 1)
}

func controlledHysteriaCommands(t *testing.T, mode string) (ConfiguredCore, string, string) {
	t.Helper()
	root := t.TempDir()
	checks := filepath.Join(root, "checks")
	commands := filepath.Join(root, "commands")
	binary := filepath.Join(root, "xray-check")
	service := filepath.Join(root, "systemctl")
	checkScript := "#!/bin/sh\nprintf 'check\\n' >> \"$XUI_CHECK_LOG\"\nif [ \"$1\" != run ] || [ \"$2\" != -test ] || [ \"$3\" != -c ]; then exit 19; fi\nif grep -q invalid \"$4\"; then exit 23; fi\n"
	serviceScript := "#!/bin/sh\nprintf '%s\\n' \"$1\" >> \"$XUI_COMMAND_LOG\"\nif [ \"$XUI_SERVICE_MODE\" = restart-fail ] && [ \"$1\" = restart ]; then exit 7; fi\nexit 0\n"
	if err := os.WriteFile(binary, []byte(checkScript), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(service, []byte(serviceScript), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("XUI_CHECK_LOG", checks)
	t.Setenv("XUI_COMMAND_LOG", commands)
	t.Setenv("XUI_SERVICE_MODE", mode)
	return ConfiguredCore{Binary: binary, ConfigPath: filepath.Join(root, "active.json")}, checks, commands
}

func assertControlledHysteriaFiles(t *testing.T, active string, want []byte, mode os.FileMode, checks, commands string, wantChecks, wantCommands int) {
	t.Helper()
	got, err := os.ReadFile(active)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("active file changed unexpectedly: read error = %v", err)
	}
	info, err := os.Stat(active)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != mode {
		t.Fatalf("active mode = %v, want %v", info.Mode().Perm(), mode)
	}
	if countLines(t, checks) != wantChecks || countLines(t, commands) != wantCommands {
		t.Fatalf("command counts = check:%d service:%d, want %d/%d", countLines(t, checks), countLines(t, commands), wantChecks, wantCommands)
	}
	candidates, err := filepath.Glob(filepath.Join(filepath.Dir(active), ".xui-hysteria-*.json"))
	if err != nil || len(candidates) != 0 {
		t.Fatalf("candidate files remain: count=%d error=%v", len(candidates), err)
	}
}

func countLines(t *testing.T, path string) int {
	t.Helper()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	return bytes.Count(data, []byte{'\n'})
}
