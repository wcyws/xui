package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/state/core"
)

// TestRun_VersionAndHelp exercises the no-mutation CLI commands.
func TestRun_VersionAndHelp(t *testing.T) {
	var buf bytes.Buffer
	stdout = &buf
	defer func() { stdout = os.Stdout }()

	cases := []struct {
		args     []string
		contains string
	}{
		{[]string{"version"}, "xnode"},
		{[]string{"help"}, "commands:"},
		{[]string{}, "commands:"},
	}
	for _, tc := range cases {
		buf.Reset()
		if err := run(tc.args); err != nil {
			t.Errorf("run(%v) error: %v", tc.args, err)
		}
		if !strings.Contains(buf.String(), tc.contains) {
			t.Errorf("run(%v) output = %q, want to contain %q", tc.args, buf.String(), tc.contains)
		}
	}
}

// TestRun_UnknownCommand errors without touching the host.
func TestRun_UnknownCommand(t *testing.T) {
	if err := run([]string{"frobnicate"}); err == nil {
		t.Errorf("unknown command returned nil error")
	}
}

// TestRun_DetectSmoke runs the production detector against this Linux host and
// prints the report. It is read-only (detection never mutates the host) and so
// is the CLI smoke required by the task.
func TestRun_DetectSmoke(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping detect smoke in -short")
	}
	var buf bytes.Buffer
	stdout = &buf
	defer func() { stdout = os.Stdout }()

	if err := run([]string{"detect"}); err != nil {
		t.Fatalf("detect error: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"environment:", "arch:", "systemd:", "paths:", "    opt        /opt/xui"} {
		if !strings.Contains(out, want) {
			t.Errorf("detect output missing %q:\n%s", want, out)
		}
	}
}

func TestOrderedKeys_UsesAuthoritativeLayoutOrder(t *testing.T) {
	want := []string{"bin", "etc", "etc/agent", "var", "opt", "run", "log", "units"}
	got := orderedKeys(install.Layout{}.Paths())
	if !reflect.DeepEqual(got, want) {
		t.Errorf("orderedKeys() = %v, want %v", got, want)
	}
}

func TestRun_InitAndBootstrapJSONShareOneInitResultPrinter(t *testing.T) {
	for _, command := range []string{"init", "bootstrap"} {
		t.Run(command, func(t *testing.T) {
			var buf bytes.Buffer
			stdout = &buf
			defer func() { stdout = os.Stdout }()

			root := t.TempDir()
			err := run([]string{
				command,
				"--node-id", "cli-node-1",
				"--agent-binary", "/bin/true",
				"--root", root,
				"--dry-run",
				"--json",
			})
			if err != nil {
				t.Fatalf("run(%s) error = %v", command, err)
			}
			if !json.Valid(buf.Bytes()) {
				t.Fatalf("run(%s) stdout is not JSON: %q", command, buf.String())
			}
			if strings.Contains(buf.String(), "bootstrap complete") {
				t.Fatalf("run(%s) mixed human output into JSON stdout: %q", command, buf.String())
			}
			var got install.InitResult
			if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
				t.Fatalf("decode %s JSON: %v", command, err)
			}
			if got.NodeID != "cli-node-1" {
				t.Errorf("%s JSON NodeID = %q, want cli-node-1", command, got.NodeID)
			}
			if got.StateDBPath != filepath.Join(root, "var/lib/xui/state.db") {
				t.Errorf("%s JSON StateDBPath = %q", command, got.StateDBPath)
			}
			if !reflect.DeepEqual(got.Steps, []string{"detect", "dirs", "state", "agent", "units"}) {
				t.Errorf("%s JSON Steps = %#v", command, got.Steps)
			}
		})
	}
}

func TestRun_InitJSONValidationErrorLeavesStdoutEmpty(t *testing.T) {
	var buf bytes.Buffer
	stdout = &buf
	defer func() { stdout = os.Stdout }()

	err := run([]string{"init", "--node-id", " node", "--agent-binary", "/bin/true", "--root", t.TempDir(), "--dry-run", "--json"})
	if err == nil {
		t.Fatal("run(init) error = nil, want validation error")
	}
	if !strings.Contains(err.Error(), "node.config_invalid") {
		t.Fatalf("run(init) error = %v, want node.config_invalid", err)
	}
	if buf.Len() != 0 {
		t.Fatalf("validation error wrote stdout: %q", buf.String())
	}
}

func TestRun_BootstrapDiagnosticsUseBootstrapInvocationLabel(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{name: "help", args: []string{"bootstrap", "-h"}, want: "Usage of bootstrap:"},
		{name: "parse error", args: []string{"bootstrap", "-not-a-flag"}, want: "flag provided but not defined: -not-a-flag"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, diagnostics bytes.Buffer
			oldStdout, oldStderr := stdout, stderr
			stdout, stderr = &out, &diagnostics
			defer func() { stdout, stderr = oldStdout, oldStderr }()

			err := run(tc.args)
			if tc.name == "help" {
				if err != flag.ErrHelp {
					t.Fatalf("run(%v) error = %v, want flag.ErrHelp", tc.args, err)
				}
			} else if err == nil {
				t.Fatalf("run(%v) error = nil, want parse error", tc.args)
			}
			if out.Len() != 0 {
				t.Fatalf("run(%v) wrote stdout: %q", tc.args, out.String())
			}
			if !strings.Contains(diagnostics.String(), tc.want) {
				t.Fatalf("run(%v) diagnostics = %q, want %q", tc.args, diagnostics.String(), tc.want)
			}
			if !strings.Contains(diagnostics.String(), "Usage of bootstrap:") {
				t.Fatalf("run(%v) diagnostics = %q, want bootstrap usage", tc.args, diagnostics.String())
			}
			if strings.Contains(diagnostics.String(), "Usage of init:") {
				t.Fatalf("run(%v) diagnostics used init label: %q", tc.args, diagnostics.String())
			}
		})
	}
}

func TestRun_InitRejectsRemovedUDSSocketBeforeSideEffects(t *testing.T) {
	root := t.TempDir()
	var out, diagnostics bytes.Buffer
	oldStdout, oldStderr := stdout, stderr
	stdout, stderr = &out, &diagnostics
	defer func() { stdout, stderr = oldStdout, oldStderr }()

	err := run([]string{
		"init",
		"--uds-socket", "/tmp/custom-agent.sock",
		"--node-id", "removed-uds-socket",
		"--agent-binary", "/bin/true",
		"--root", root,
		"--dry-run",
	})
	if err == nil {
		t.Fatal("run(init --uds-socket) error = nil, want unknown flag")
	}
	if !strings.Contains(err.Error(), "flag provided but not defined: -uds-socket") {
		t.Fatalf("run(init --uds-socket) error = %v, want unknown flag", err)
	}
	if out.Len() != 0 {
		t.Fatalf("removed flag wrote stdout: %q", out.String())
	}
	if !strings.Contains(diagnostics.String(), "flag provided but not defined: -uds-socket") {
		t.Fatalf("diagnostics = %q, want unknown flag", diagnostics.String())
	}
	entries, readErr := os.ReadDir(root)
	if readErr != nil {
		t.Fatalf("read temp root after removed flag: %v", readErr)
	}
	if len(entries) != 0 {
		t.Fatalf("removed flag caused filesystem side effects: %v", entries)
	}
}

func TestRealCLI_InitJSONPersistsIdentityAndRejectsDifferentID(t *testing.T) {
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller() failed")
	}
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(sourceFile), "../.."))
	temp := t.TempDir()
	xnodePath := filepath.Join(temp, "xnode")
	build := exec.Command("go", "build", "-o", xnodePath, "./cmd/xnode")
	build.Dir = repoRoot
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build real xnode: %v\n%s", err, output)
	}
	agentSource := filepath.Join(temp, "real-agent-source")
	agentBytes, err := os.ReadFile(xnodePath)
	if err != nil {
		t.Fatalf("read built xnode for executable agent source: %v", err)
	}
	if err := os.WriteFile(agentSource, agentBytes, 0o755); err != nil {
		t.Fatalf("write real executable agent source: %v", err)
	}

	layoutRoot := filepath.Join(temp, "node-root")
	args := []string{
		"init",
		"--node-id", "real-cli-node-1",
		"--agent-binary", agentSource,
		"--root", layoutRoot,
		"--dry-run",
		"--json",
	}
	stdout, stderr, err := runRealCLI(t, xnodePath, args...)
	if err != nil {
		t.Fatalf("first real xnode init: %v\nstderr=%s", err, stderr)
	}
	assertCLIInitJSON(t, stdout, "real-cli-node-1", filepath.Join(layoutRoot, "var/lib/xui/state.db"))
	statePath := filepath.Join(layoutRoot, "var/lib/xui/state.db")
	assertCLIStateAndValidator(t, statePath, "real-cli-node-1")

	stdout, stderr, err = runRealCLI(t, xnodePath, args...)
	if err != nil {
		t.Fatalf("same-ID real xnode init: %v\nstderr=%s", err, stderr)
	}
	assertCLIInitJSON(t, stdout, "real-cli-node-1", statePath)
	assertCLIStateAndValidator(t, statePath, "real-cli-node-1")

	conflictArgs := append([]string(nil), args...)
	conflictArgs[2] = "real-cli-node-2"
	stdout, stderr, err = runRealCLI(t, xnodePath, conflictArgs...)
	if err == nil {
		t.Fatal("different-ID real xnode init succeeded")
	}
	if len(stdout) != 0 {
		t.Fatalf("different-ID JSON error wrote stdout: %q", stdout)
	}
	if !strings.Contains(stderr, "node.identity_conflict") {
		t.Fatalf("different-ID stderr = %q, want identity conflict", stderr)
	}
	assertCLIStateAndValidator(t, statePath, "real-cli-node-1")
}

func runRealCLI(t *testing.T, binary string, args ...string) (string, string, error) {
	t.Helper()
	cmd := exec.Command(binary, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

func assertCLIInitJSON(t *testing.T, output, wantNodeID, wantStatePath string) {
	t.Helper()
	if !json.Valid([]byte(output)) {
		t.Fatalf("real CLI stdout is not JSON: %q", output)
	}
	var result install.InitResult
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("decode real CLI JSON: %v", err)
	}
	if result.NodeID != wantNodeID || result.StateDBPath != wantStatePath {
		t.Fatalf("real CLI result identity/path = (%q,%q), want (%q,%q)", result.NodeID, result.StateDBPath, wantNodeID, wantStatePath)
	}
	if !reflect.DeepEqual(result.Steps, []string{"detect", "dirs", "state", "agent", "units"}) {
		t.Fatalf("real CLI result steps = %#v", result.Steps)
	}
}

func assertCLIStateAndValidator(t *testing.T, statePath, wantNodeID string) {
	t.Helper()
	db, err := core.OpenStateDB(statePath)
	if err != nil {
		t.Fatalf("reopen CLI state database: %v", err)
	}
	repo := core.NewMetaRepository(db)
	value, err := repo.GetMeta(core.NodeIDMetaKey)
	if err != nil {
		_ = db.Close()
		t.Fatalf("read CLI node.id: %v", err)
	}
	if value != wantNodeID {
		_ = db.Close()
		t.Fatalf("CLI node.id = %q, want %q", value, wantNodeID)
	}
	var rows int
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_meta`).Scan(&rows); err != nil {
		_ = db.Close()
		t.Fatalf("count CLI node_meta rows: %v", err)
	}
	if rows != 1 {
		_ = db.Close()
		t.Fatalf("CLI node_meta rows = %d, want one", rows)
	}
	if err := deploy.NewBundleTargetValidator(repo).ValidateBundleTarget(bundle.Manifest{
		SchemaVersion: bundle.SchemaVersionV2,
		NodeID:        wantNodeID,
		RevisionID:    "revision-cli",
	}); err != nil {
		_ = db.Close()
		t.Fatalf("PM08 validator on CLI state: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close CLI inspection DB: %v", err)
	}
}
