package install

import (
	"errors"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// fakeVersionReader is a VersionReader that returns canned output per binary.
type fakeVersionReader struct {
	version string
	err     error
	calls   int
}

func (f *fakeVersionReader) Read(string) (string, error) {
	f.calls++
	if f.err != nil {
		return "", f.err
	}
	return f.version, nil
}

func TestAgentInstaller_Install_Fresh(t *testing.T) {
	fs := newMemFS(t)
	// lay down the bin dir so the target is creatable
	if err := fs.MkdirAll("/usr/local/bin", 0o755); err != nil {
		t.Fatal(err)
	}
	src := "/tmp/xnode-agent"
	writeBinary(t, fs, src, "fake-binary-bytes")

	vr := &fakeVersionReader{version: "1.2.3"}
	clock := fixedClock{t: time.Unix(1_700_000_000, 0)}
	inst := AgentInstaller{fs: fs, version: vr, clock: clock, Layout: Layout{}}

	res, err := inst.Install(src)
	if err != nil {
		t.Fatalf("Install error: %v", err)
	}
	if res.Binary != "/usr/local/bin/xnode-agent" {
		t.Errorf("Binary = %q, want /usr/local/bin/xnode-agent", res.Binary)
	}
	if res.Version != "1.2.3" {
		t.Errorf("Version = %q, want 1.2.3", res.Version)
	}
	if res.Replaced {
		t.Errorf("Replaced = true, want false (fresh install)")
	}
	if res.SourceHash == "" {
		t.Errorf("SourceHash empty")
	}
	if res.InstalledAt != clock.t {
		t.Errorf("InstalledAt = %v", res.InstalledAt)
	}
	if vr.calls != 1 {
		t.Errorf("version reader calls = %d, want 1", vr.calls)
	}
	// Target is executable.
	if !fs.Exists(res.Binary) {
		t.Errorf("target binary not on disk")
	}
}

func TestAgentInstaller_Install_ReplaceExisting(t *testing.T) {
	fs := newMemFS(t)
	if err := fs.MkdirAll("/usr/local/bin", 0o755); err != nil {
		t.Fatal(err)
	}
	// existing target
	writeBinary(t, fs, "/usr/local/bin/xnode-agent", "old")
	src := "/tmp/xnode-agent-new"
	writeBinary(t, fs, src, "new-bytes")

	inst := AgentInstaller{
		fs:      fs,
		version: &fakeVersionReader{version: "2.0.0"},
		clock:   fixedClock{},
		Layout:  Layout{},
	}
	res, err := inst.Install(src)
	if err != nil {
		t.Fatalf("Install error: %v", err)
	}
	if !res.Replaced {
		t.Errorf("Replaced = false, want true")
	}
	// content replaced
	got, _ := fs.ReadFile(res.Binary)
	if string(got) != "new-bytes" {
		t.Errorf("binary content = %q, want new-bytes", string(got))
	}
}

func TestAgentInstaller_Install_SameSourceAndTargetDoesNotTruncate(t *testing.T) {
	fs := newMemFS(t)
	if err := fs.MkdirAll("/usr/local/bin", 0o755); err != nil {
		t.Fatal(err)
	}
	target := "/usr/local/bin/xnode-agent"
	writeBinary(t, fs, target, "existing-agent")

	inst := AgentInstaller{
		fs:      fs,
		version: &fakeVersionReader{version: "1.0.0"},
		clock:   fixedClock{},
		Layout:  Layout{},
	}
	res, err := inst.Install(target)
	if err != nil {
		t.Fatalf("Install(src==dst) error: %v", err)
	}
	if !res.Replaced {
		t.Errorf("Replaced = false, want true")
	}
	got, err := fs.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "existing-agent" {
		t.Errorf("same-path install content = %q, want existing-agent", string(got))
	}
	if fs.Exists(target + ".install-new") {
		t.Errorf("staging file remains after same-path install")
	}
}

func TestAgentInstaller_Install_InputMissing(t *testing.T) {
	fs := newMemFS(t)
	inst := AgentInstaller{fs: fs, version: &fakeVersionReader{}, clock: fixedClock{}, Layout: Layout{}}
	_, err := inst.Install("/tmp/does-not-exist")
	if err == nil {
		t.Fatalf("Install succeeded, want error")
	}
	var de *derrors.DomainError
	if !errors.As(err, &de) {
		t.Fatalf("error not *DomainError: %T", err)
	}
	if de.Code != "node.binary_missing" {
		t.Errorf("Code = %q, want node.binary_missing", de.Code)
	}
	// path present in context
	var hasPath bool
	for _, kv := range de.Context {
		if kv.Key == "path" {
			hasPath = true
		}
	}
	if !hasPath {
		t.Errorf("Context missing path")
	}
}

func TestAgentInstaller_Install_CopyFails(t *testing.T) {
	fs := newMemFS(t)
	if err := fs.MkdirAll("/usr/local/bin", 0o755); err != nil {
		t.Fatal(err)
	}
	target := "/usr/local/bin/xnode-agent"
	writeBinary(t, fs, target, "old-agent")
	src := "/tmp/xnode-agent"
	writeBinary(t, fs, src, "x")
	// Inject copy failure targeting the staging destination.
	fs.failCopy = ".install-new"

	inst := AgentInstaller{fs: fs, version: &fakeVersionReader{}, clock: fixedClock{}, Layout: Layout{}}
	_, err := inst.Install(src)
	if err == nil {
		t.Fatalf("Install succeeded, want copy error")
	}
	var de *derrors.DomainError
	if !errors.As(err, &de) {
		t.Fatalf("error not *DomainError: %T", err)
	}
	if de.Code != "node.binary_copy_failed" {
		t.Errorf("Code = %q, want node.binary_copy_failed", de.Code)
	}
	got, readErr := fs.ReadFile(target)
	if readErr != nil || string(got) != "old-agent" {
		t.Errorf("copy failure changed old target: content=%q err=%v", string(got), readErr)
	}
	if fs.Exists(target + ".install-new") {
		t.Errorf("staging file remains after copy failure")
	}
}

func TestAgentInstaller_Install_ChmodFailsPreservesTargetAndCleansStaging(t *testing.T) {
	fs := newMemFS(t)
	mkdir(t, fs, "/usr/local/bin")
	target := "/usr/local/bin/xnode-agent"
	writeBinary(t, fs, target, "old-agent")
	src := "/tmp/xnode-agent"
	writeBinary(t, fs, src, "new-agent")
	fs.failChmod = ".install-new"

	inst := AgentInstaller{fs: fs, version: &fakeVersionReader{}, clock: fixedClock{}, Layout: Layout{}}
	_, err := inst.Install(src)
	if err == nil {
		t.Fatalf("Install succeeded, want chmod error")
	}
	got, readErr := fs.ReadFile(target)
	if readErr != nil || string(got) != "old-agent" {
		t.Errorf("chmod failure changed old target: content=%q err=%v", string(got), readErr)
	}
	if fs.Exists(target + ".install-new") {
		t.Errorf("staging file remains after chmod failure")
	}
}

func TestAgentInstaller_Install_RenameFailsPreservesTargetAndCleansStaging(t *testing.T) {
	fs := newMemFS(t)
	mkdir(t, fs, "/usr/local/bin")
	target := "/usr/local/bin/xnode-agent"
	writeBinary(t, fs, target, "old-agent")
	src := "/tmp/xnode-agent"
	writeBinary(t, fs, src, "new-agent")
	fs.failRename = ".install-new"

	inst := AgentInstaller{fs: fs, version: &fakeVersionReader{}, clock: fixedClock{}, Layout: Layout{}}
	_, err := inst.Install(src)
	if err == nil {
		t.Fatalf("Install succeeded, want rename error")
	}
	got, readErr := fs.ReadFile(target)
	if readErr != nil || string(got) != "old-agent" {
		t.Errorf("rename failure changed old target: content=%q err=%v", string(got), readErr)
	}
	if fs.Exists(target + ".install-new") {
		t.Errorf("staging file remains after rename failure")
	}
}

func TestAgentInstaller_Install_VersionReadFailsStillInstalls(t *testing.T) {
	fs := newMemFS(t)
	if err := fs.MkdirAll("/usr/local/bin", 0o755); err != nil {
		t.Fatal(err)
	}
	src := "/tmp/xnode-agent"
	writeBinary(t, fs, src, "x")
	inst := AgentInstaller{
		fs:      fs,
		version: &fakeVersionReader{err: errors.New("version boom")},
		clock:   fixedClock{},
		Layout:  Layout{},
	}
	res, err := inst.Install(src)
	if err != nil {
		t.Fatalf("Install should succeed despite version read failure: %v", err)
	}
	if res.Version != "" {
		t.Errorf("Version = %q, want empty on read failure", res.Version)
	}
	if !fs.Exists(res.Binary) {
		t.Errorf("binary should be installed even when version read fails")
	}
}
