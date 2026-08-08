package main

import (
	"bytes"
	"os"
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
