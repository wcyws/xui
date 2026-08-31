package install

import (
	"errors"
	"os"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

func TestUnitInstaller_Install_WritesAndReloads(t *testing.T) {
	fs := newMemFS(t)
	mkdir(t, fs, "/etc/systemd/system")
	runner := newFakeRunner()
	writeFS := &recordingWriteFS{Filesystem: fs}
	u := UnitInstaller{fs: writeFS, runner: runner, Layout: Layout{}, UnitDir: "/etc/systemd/system"}

	tmpl := RenderAgentUnit(AgentUnitSpec{})
	if err := u.Install([]UnitTemplate{tmpl}); err != nil {
		t.Fatalf("Install error: %v", err)
	}
	// unit written
	path := "/etc/systemd/system/xnode-agent.service"
	if !fs.Exists(path) {
		t.Fatalf("unit file not written at %s", path)
	}
	got, _ := fs.ReadFile(path)
	if got2 := string(got); got2 != tmpl.Content {
		t.Errorf("unit content mismatch:\nwant:\n%s\ngot:\n%s", tmpl.Content, got2)
	}
	if writeFS.lastPerm != 0o644 {
		t.Errorf("unit write mode = %o, want 0644", writeFS.lastPerm)
	}
	// daemon-reload invoked exactly once
	if !runner.callsContaining("daemon-reload") {
		t.Errorf("daemon-reload not called; calls=%v", runner.calls)
	}
	count := 0
	for _, c := range runner.calls {
		if c == "systemctl daemon-reload" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("daemon-reload called %d times, want 1", count)
	}
}

func TestUnitInstaller_Install_DryRunSkipsReload(t *testing.T) {
	fs := newMemFS(t)
	mkdir(t, fs, "/etc/systemd/system")
	runner := newFakeRunner()
	u := UnitInstaller{fs: fs, runner: runner, Layout: Layout{}, UnitDir: "/etc/systemd/system", DryRun: true}

	if err := u.Install([]UnitTemplate{RenderAgentUnit(AgentUnitSpec{})}); err != nil {
		t.Fatalf("Install error: %v", err)
	}
	if runner.callsContaining("daemon-reload") {
		t.Errorf("daemon-reload called in dry-run; calls=%v", runner.calls)
	}
	// unit still written (dry-run only skips reload)
	if !fs.Exists("/etc/systemd/system/xnode-agent.service") {
		t.Errorf("dry-run should still write unit file")
	}
}

func TestUnitInstaller_Install_DaemonReloadFails(t *testing.T) {
	fs := newMemFS(t)
	mkdir(t, fs, "/etc/systemd/system")
	runner := newFakeRunner()
	reloadErr := errors.New("boom")
	runner.errs["systemctl daemon-reload"] = reloadErr
	u := UnitInstaller{fs: fs, runner: runner, Layout: Layout{}, UnitDir: "/etc/systemd/system"}

	err := u.Install([]UnitTemplate{RenderAgentUnit(AgentUnitSpec{})})
	if err == nil {
		t.Fatalf("Install succeeded, want daemon-reload error")
	}
	var de *derrors.DomainError
	if !errors.As(err, &de) {
		t.Fatalf("error not *DomainError: %T", err)
	}
	if de.Code != "node.daemon_reload_failed" {
		t.Errorf("Code = %q, want node.daemon_reload_failed", de.Code)
	}
	if !errors.Is(err, reloadErr) {
		t.Errorf("error = %v, want original reload cause", err)
	}
}

func TestUnitInstaller_Install_WriteFailsIncludesPath(t *testing.T) {
	baseFS := newMemFS(t)
	mkdir(t, baseFS, "/etc/systemd/system")
	writeErr := errors.New("unit write boom")
	fs := failingWriteFS{Filesystem: baseFS, err: writeErr}
	runner := newFakeRunner()
	u := UnitInstaller{fs: fs, runner: runner, Layout: Layout{}, UnitDir: "/etc/systemd/system"}

	err := u.Install([]UnitTemplate{RenderAgentUnit(AgentUnitSpec{})})
	if err == nil {
		t.Fatalf("Install succeeded, want write error")
	}
	var de *derrors.DomainError
	if !errors.As(err, &de) {
		t.Fatalf("error not *DomainError: %T", err)
	}
	if de.Code != "node.unit_write_failed" {
		t.Errorf("Code = %q, want node.unit_write_failed", de.Code)
	}
	var pathVal string
	for _, kv := range de.Context {
		if kv.Key == "path" {
			pathVal = kv.Value
		}
	}
	if pathVal == "" {
		t.Errorf("Context missing path")
	}
	if !errors.Is(err, writeErr) {
		t.Errorf("error = %v, want original write cause", err)
	}
}

func TestUnitInstaller_Install_InvalidUnitName(t *testing.T) {
	fs := newMemFS(t)
	u := UnitInstaller{fs: fs, runner: newFakeRunner(), Layout: Layout{}, UnitDir: "/etc/systemd/system"}
	err := u.Install([]UnitTemplate{{Name: "../escape.service", Content: "x"}})
	if err == nil {
		t.Fatalf("Install succeeded, want render error")
	}
	var de *derrors.DomainError
	if !errors.As(err, &de) {
		t.Fatalf("error not *DomainError: %T", err)
	}
	if de.Code != "node.unit_render_failed" {
		t.Errorf("Code = %q, want node.unit_render_failed", de.Code)
	}
}

func TestRenderAgentUnit_Defaults(t *testing.T) {
	u := RenderAgentUnit(AgentUnitSpec{})
	if u.Name != "xnode-agent.service" {
		t.Errorf("Name = %q", u.Name)
	}
	if !strings.Contains(u.Content, "User=xui") {
		t.Errorf("default User missing in:\n%s", u.Content)
	}
	if !strings.Contains(u.Content, "ExecStart=/usr/local/bin/xnode-agent\n") {
		t.Errorf("exact no-argument ExecStart not rendered in:\n%s", u.Content)
	}
	for _, forbidden := range []string{"--socket", "--config", "Environment="} {
		if strings.Contains(u.Content, forbidden) {
			t.Errorf("unit contains forbidden %q:\n%s", forbidden, u.Content)
		}
	}
	if !strings.Contains(u.Content, "WantedBy=multi-user.target") {
		t.Errorf("Install section missing")
	}
	if !strings.Contains(u.Content, "RuntimeDirectory=xui") {
		t.Errorf("RuntimeDirectory missing")
	}
}

func TestRenderAgentUnit_Overrides(t *testing.T) {
	u := RenderAgentUnit(AgentUnitSpec{User: "nobody", AgentBinary: "/custom/agent", Description: "Custom"})
	if !strings.Contains(u.Content, "User=nobody") {
		t.Errorf("User override missing")
	}
	if !strings.Contains(u.Content, "ExecStart=/custom/agent\n") {
		t.Errorf("ExecStart override missing")
	}
	if !strings.Contains(u.Content, "Description=Custom") {
		t.Errorf("Description override missing")
	}
}

type failingWriteFS struct {
	Filesystem
	err error
}

func (f failingWriteFS) WriteFile(path string, data []byte, perm os.FileMode) error {
	return f.err
}

type recordingWriteFS struct {
	Filesystem
	lastPerm os.FileMode
}

func (f *recordingWriteFS) WriteFile(path string, data []byte, perm os.FileMode) error {
	f.lastPerm = perm
	return f.Filesystem.WriteFile(path, data, perm)
}
