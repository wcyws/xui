package install

import (
	"errors"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// newTestBootstrapper wires a Bootstrapper to the temp-rooted memFS and a fake
// runner that reports a Linux/amd64 environment with systemd available.
func newTestBootstrapper(t *testing.T) (Bootstrapper, *memFS, *fakeRunner) {
	t.Helper()
	fs := newMemFS(t)
	// Provide a Debian-style os-release for realistic detection.
	writeDebianOSRelease(t, fs, "debian", "12")
	// Make the systemd socket exist so detection marks systemd available.
	mkdir(t, fs, "/run/systemd/system")
	runner := newFakeRunner()
	runner.outputs["uname -r"] = "6.1.0\n"
	runner.outputs["uname -m"] = "x86_64\n"
	b := Bootstrapper{
		fs:       fs,
		runner:   runner,
		version:  &fakeVersionReader{version: "9.9.9"},
		clock:    fixedClock{},
		isRoot:   func() int { return 0 },
		lookPath: func(string) (string, error) { return "/usr/bin/systemctl", nil },
		Layout:   Layout{},
	}
	return b, fs, runner
}

func TestBootstrapper_InitNode_FullAndIdempotent(t *testing.T) {
	b, fs, runner := newTestBootstrapper(t)
	src := "/tmp/agent-src"
	writeBinary(t, fs, src, "agent-bytes")

	cfg := InitNodeConfig{AgentBinary: src}

	// First run: all four steps complete.
	res := b.InitNode(cfg)
	if res.IsErr() {
		t.Fatalf("first InitNode error: %v", res.Err())
	}
	first := res.Value()
	if len(first.Steps) != 4 {
		t.Fatalf("Steps = %v, want 4", first.Steps)
	}
	wantSteps := []string{"detect", "dirs", "agent", "units"}
	for i, s := range wantSteps {
		if first.Steps[i] != s {
			t.Errorf("Steps[%d] = %q, want %q", i, first.Steps[i], s)
		}
	}
	if first.Environment.OS != "debian" {
		t.Errorf("Environment.OS = %q", first.Environment.OS)
	}
	if len(first.Layout.Created) != len(layoutSpecs) {
		t.Errorf("Layout.Created = %d, want %d", len(first.Layout.Created), len(layoutSpecs))
	}
	if first.Agent.Version != "9.9.9" {
		t.Errorf("Agent.Version = %q", first.Agent.Version)
	}
	if first.Agent.Replaced {
		t.Errorf("first run Replaced = true, want false (fresh install)")
	}
	// unit written + daemon-reload called.
	if !fs.Exists("/etc/systemd/system/xnode-agent.service") {
		t.Errorf("agent unit not written")
	}
	if !runner.callsContaining("daemon-reload") {
		t.Errorf("daemon-reload not called")
	}

	// Second run: idempotent. No new dirs created, agent replaced (same path),
	// daemon-reload called again (units are always reloaded on install).
	res2 := b.InitNode(cfg)
	if res2.IsErr() {
		t.Fatalf("second InitNode error: %v", res2.Err())
	}
	second := res2.Value()
	if len(second.Layout.Created) != 0 {
		t.Errorf("second run Created = %v, want empty (idempotent)", second.Layout.Created)
	}
	if !second.Agent.Replaced {
		t.Errorf("second run Replaced = true, want true (binary already present)")
	}
	if len(second.Steps) != 4 {
		t.Errorf("second run Steps = %v, want 4", second.Steps)
	}
}

func TestBootstrapper_InitNode_StopsOnDirectoryFailure(t *testing.T) {
	b, fs, _ := newTestBootstrapper(t)
	// Inject a directory creation failure; detection still succeeds.
	fs.failMkdir = "/var/lib/xui"
	src := "/tmp/agent-src"
	writeBinary(t, fs, src, "agent-bytes")

	res := b.InitNode(InitNodeConfig{AgentBinary: src})
	if res.IsOk() {
		t.Fatalf("InitNode succeeded, want error")
	}
	err := res.Err()
	var de *derrors.DomainError
	if !errors.As(err, &de) {
		t.Fatalf("error not *DomainError: %T", err)
	}
	// Outer code is bootstrap_failed, Op names the dirs step.
	if de.Code != "node.bootstrap_failed" {
		t.Errorf("Code = %q, want node.bootstrap_failed", de.Code)
	}
	if de.Op != "InitNode.dirs" {
		t.Errorf("Op = %q, want InitNode.dirs", de.Op)
	}
	// The wrapped cause keeps the precise code, reachable via errors.Is.
	if !errors.Is(err, derrors.New(codeDirectoryCreateFailed, "")) {
		t.Errorf("underlying code not directory_create_failed: %v", err)
	}
	// The wrapped DomainError cause should carry the path in Context.
	var cause *derrors.DomainError
	errors.As(err, &cause)
	// errors.As finds the first DomainError (the bootstrap one); drill into Err.
	if inner, ok := de.Err.(*derrors.DomainError); ok {
		cause = inner
	}
	if cause == nil {
		t.Fatalf("could not extract inner cause")
	}
	var hasPath bool
	for _, kv := range cause.Context {
		if kv.Key == "path" {
			hasPath = true
		}
	}
	if !hasPath {
		t.Errorf("inner cause missing path context: %+v", cause.Context)
	}
}

func TestBootstrapper_InitNode_StopsOnDaemonReloadFailure(t *testing.T) {
	b, fs, runner := newTestBootstrapper(t)
	src := "/tmp/agent-src"
	writeBinary(t, fs, src, "agent-bytes")
	// Units step fails on daemon-reload.
	runner.errs["systemctl daemon-reload"] = errors.New("systemd busy")

	res := b.InitNode(InitNodeConfig{AgentBinary: src})
	if res.IsOk() {
		t.Fatalf("InitNode succeeded, want units error")
	}
	err := res.Err()
	var de *derrors.DomainError
	if !errors.As(err, &de) {
		t.Fatalf("error not *DomainError: %T", err)
	}
	if de.Op != "InitNode.units" {
		t.Errorf("Op = %q, want InitNode.units", de.Op)
	}
	if !errors.Is(err, derrors.New(codeDaemonReloadFailed, "")) {
		t.Errorf("underlying code not daemon_reload_failed: %v", err)
	}
}

func TestBootstrapper_InitNode_AgentMissingStopsAtAgent(t *testing.T) {
	b, fs, _ := newTestBootstrapper(t)
	// directories must still be created so we reach the agent step.
	_ = fs
	res := b.InitNode(InitNodeConfig{AgentBinary: "/tmp/no-such-binary"})
	if res.IsOk() {
		t.Fatalf("InitNode succeeded, want agent error")
	}
	var de *derrors.DomainError
	if !errors.As(res.Err(), &de) {
		t.Fatalf("error not *DomainError")
	}
	if de.Op != "InitNode.agent" {
		t.Errorf("Op = %q, want InitNode.agent", de.Op)
	}
	if !errors.Is(res.Err(), derrors.New(codeBinaryMissing, "")) {
		t.Errorf("underlying code not binary_missing")
	}
}
