package install

import (
	"errors"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// pathVersionReader returns a version keyed by the binary path suffix, letting a
// single fake distinguish the old target from the staged new file.
type pathVersionReader struct {
	bySuffix map[string]string
	err      error
}

func (p *pathVersionReader) Read(path string) (string, error) {
	if p.err != nil {
		return "", p.err
	}
	for suffix, v := range p.bySuffix {
		if len(path) >= len(suffix) && path[len(path)-len(suffix):] == suffix {
			return v, nil
		}
	}
	return "", nil
}

func newUpgradeFS(t *testing.T) (*memFS, *pathVersionReader) {
	t.Helper()
	fs := newMemFS(t)
	mkdir(t, fs, "/usr/local/bin")
	// existing installed agent
	writeBinary(t, fs, "/usr/local/bin/xnode-agent", "old-bytes")
	vr := &pathVersionReader{bySuffix: map[string]string{
		"xnode-agent":             "1.0.0", // current target
		"xnode-agent.upgrade-new": "2.0.0", // staged new
	}}
	return fs, vr
}

func TestUpgrader_Upgrade_ReplacesAndReportsVersions(t *testing.T) {
	fs, vr := newUpgradeFS(t)
	src := "/tmp/new-agent"
	writeBinary(t, fs, src, "new-bytes")
	clock := fixedClock{t: time.Unix(1_700_000_000, 0)}

	u := Upgrader{fs: fs, version: vr, clock: clock, Layout: Layout{}}
	res, err := u.Upgrade(src)
	if err != nil {
		t.Fatalf("Upgrade error: %v", err)
	}
	if res.OldVersion != "1.0.0" {
		t.Errorf("OldVersion = %q, want 1.0.0", res.OldVersion)
	}
	if res.NewVersion != "2.0.0" {
		t.Errorf("NewVersion = %q, want 2.0.0", res.NewVersion)
	}
	if !res.Replaced {
		t.Errorf("Replaced = false, want true")
	}
	if res.RolledBack {
		t.Errorf("RolledBack = true, want false on success")
	}
	// content replaced
	got, _ := fs.ReadFile(res.Binary)
	if string(got) != "new-bytes" {
		t.Errorf("content = %q, want new-bytes", string(got))
	}
	// backup cleaned up
	if fs.Exists("/usr/local/bin/xnode-agent.upgrade-backup") {
		t.Errorf("backup should be removed on success")
	}
	if fs.Exists("/usr/local/bin/xnode-agent.upgrade-new") {
		t.Errorf("staged temp should be gone after swap")
	}
}

func TestUpgrader_Upgrade_FreshInstall(t *testing.T) {
	fs := newMemFS(t)
	mkdir(t, fs, "/usr/local/bin")
	// No pre-existing target.
	src := "/tmp/new-agent"
	writeBinary(t, fs, src, "new-bytes")
	vr := &pathVersionReader{bySuffix: map[string]string{"upgrade-new": "3.0.0"}}
	u := Upgrader{fs: fs, version: vr, clock: fixedClock{}, Layout: Layout{}}
	res, err := u.Upgrade(src)
	if err != nil {
		t.Fatalf("Upgrade error: %v", err)
	}
	if res.Replaced {
		t.Errorf("Replaced = true, want false")
	}
	if res.OldVersion != "" {
		t.Errorf("OldVersion = %q, want empty", res.OldVersion)
	}
	if res.NewVersion != "3.0.0" {
		t.Errorf("NewVersion = %q", res.NewVersion)
	}
}

func TestUpgrader_Upgrade_InputMissing(t *testing.T) {
	fs, vr := newUpgradeFS(t)
	u := Upgrader{fs: fs, version: vr, clock: fixedClock{}, Layout: Layout{}}
	_, err := u.Upgrade("/tmp/nope")
	if err == nil {
		t.Fatalf("Upgrade succeeded, want error")
	}
	var de *derrors.DomainError
	if !errors.As(err, &de) || de.Code != "node.binary_missing" {
		t.Errorf("Code = %v, want node.binary_missing", err)
	}
	// old binary untouched
	if got, _ := fs.ReadFile("/usr/local/bin/xnode-agent"); string(got) != "old-bytes" {
		t.Errorf("old binary changed on missing-input failure")
	}
}

func TestUpgrader_Upgrade_CopyFails(t *testing.T) {
	fs, vr := newUpgradeFS(t)
	src := "/tmp/new-agent"
	writeBinary(t, fs, src, "new-bytes")
	fs.failCopy = "upgrade-new" // staging copy fails
	u := Upgrader{fs: fs, version: vr, clock: fixedClock{}, Layout: Layout{}}
	_, err := u.Upgrade(src)
	if err == nil {
		t.Fatalf("Upgrade succeeded, want copy error")
	}
	var de *derrors.DomainError
	if !errors.As(err, &de) || de.Code != "node.upgrade_failed" {
		t.Errorf("Code = %v, want node.upgrade_failed", err)
	}
	// old binary untouched
	if got, _ := fs.ReadFile("/usr/local/bin/xnode-agent"); string(got) != "old-bytes" {
		t.Errorf("old binary changed on copy failure")
	}
}

func TestUpgrader_Upgrade_NewVersionUnreadableAbortsBeforeSwap(t *testing.T) {
	fs, vr := newUpgradeFS(t)
	src := "/tmp/new-agent"
	writeBinary(t, fs, src, "new-bytes")
	// Make the staged-new version read fail.
	vr.err = errors.New("cannot read new version")
	u := Upgrader{fs: fs, version: vr, clock: fixedClock{}, Layout: Layout{}}
	_, err := u.Upgrade(src)
	if err == nil {
		t.Fatalf("Upgrade succeeded, want version error")
	}
	var de *derrors.DomainError
	if !errors.As(err, &de) {
		t.Fatalf("error not *DomainError: %T", err)
	}
	if de.Code != "node.upgrade_failed" {
		t.Errorf("Code = %q, want node.upgrade_failed", de.Code)
	}
	// old binary untouched AND no backup left behind
	if got, _ := fs.ReadFile("/usr/local/bin/xnode-agent"); string(got) != "old-bytes" {
		t.Errorf("old binary changed on version-read failure")
	}
	if fs.Exists("/usr/local/bin/xnode-agent.upgrade-backup") {
		t.Errorf("backup should not exist when swap never happened")
	}
}

func TestUpgrader_Upgrade_SwapFailsPreservesTargetWithoutFalseRollback(t *testing.T) {
	fs, vr := newUpgradeFS(t)
	src := "/tmp/new-agent"
	writeBinary(t, fs, src, "new-bytes")
	// The only rename is the final atomic replacement of
	// "xnode-agent.upgrade-new" over "xnode-agent". Injecting its failure must
	// leave the old target in place; there is no target->backup absence window.
	fs.failRename = "upgrade-new"
	u := Upgrader{fs: fs, version: vr, clock: fixedClock{}, Layout: Layout{}}
	res, err := u.Upgrade(src)
	if err == nil {
		t.Fatalf("Upgrade succeeded, want swap error")
	}
	if res == nil {
		t.Fatalf("Upgrade returned nil result on swap error")
	}
	if res.RolledBack {
		t.Errorf("RolledBack = true, want false because target was never removed")
	}
	// The old target remains present and unchanged after the failed atomic swap.
	if !fs.Exists("/usr/local/bin/xnode-agent") {
		t.Fatalf("old binary disappeared after failed atomic swap")
	}
	if got, _ := fs.ReadFile("/usr/local/bin/xnode-agent"); string(got) != "old-bytes" {
		t.Errorf("old binary changed after failed atomic swap: %q", string(got))
	}
	if fs.Exists("/usr/local/bin/xnode-agent.upgrade-new") {
		t.Errorf("staging file remains after failed atomic swap")
	}
	if fs.Exists("/usr/local/bin/xnode-agent.upgrade-backup") {
		t.Errorf("backup should never be created by atomic swap")
	}
}
