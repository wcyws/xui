package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/node/install"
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
