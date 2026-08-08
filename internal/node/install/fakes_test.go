package install

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// This file holds the small fakes used across the installer tests: an
// in-memory/filesystem-backed Filesystem rooted at a temp dir, a recording
// CommandRunner, and a fixed Clock. They intentionally implement exactly the
// production interfaces and nothing more.

// memFS is a Filesystem backed by a real temp directory (so permission and
// cross-package behavior stay realistic) with hooks to inject failures. Set
// failCopy, failMkdir, or failWrite to a non-empty path to make that operation
// error when it touches the path.
type memFS struct {
	root       string
	failMkdir  string // a path substring whose presence makes MkdirAll fail
	failCopy   string // a src path substring whose presence makes Copy fail
	failWrite  string // a path substring whose presence makes WriteFile fail
	failChmod  string // a path substring whose presence makes Chmod fail
	failRename string // a path substring whose presence makes Rename fail
}

func newMemFS(t testingT) *memFS {
	t.Helper()
	dir := t.TempDir()
	return &memFS{root: dir}
}

func (m *memFS) abs(path string) string {
	if filepath.IsAbs(path) {
		// relocate absolute paths under the temp root so a Layout rooted at "/"
		// still writes inside the temp dir
		return filepath.Join(m.root, path)
	}
	return filepath.Join(m.root, path)
}

func (m *memFS) MkdirAll(path string, perm os.FileMode) error {
	if m.failMkdir != "" && strings.Contains(path, m.failMkdir) {
		return fmt.Errorf("injected mkdir failure on %s", path)
	}
	return os.MkdirAll(m.abs(path), perm)
}
func (m *memFS) Exists(path string) bool { _, err := os.Stat(m.abs(path)); return err == nil }
func (m *memFS) Stat(path string) (FileInfo, error) {
	fi, err := os.Stat(m.abs(path))
	if err != nil {
		return FileInfo{}, err
	}
	return FileInfo{Mode: fi.Mode(), Size: fi.Size(), Dir: fi.IsDir()}, nil
}
func (m *memFS) Copy(src, dst string, perm os.FileMode) error {
	if m.failCopy != "" && (strings.Contains(src, m.failCopy) || strings.Contains(dst, m.failCopy)) {
		return fmt.Errorf("injected copy failure src=%s dst=%s", src, dst)
	}
	return OSFilesystem{}.Copy(m.abs(src), m.abs(dst), perm)
}
func (m *memFS) WriteFile(path string, data []byte, perm os.FileMode) error {
	if m.failWrite != "" && strings.Contains(path, m.failWrite) {
		return fmt.Errorf("injected write failure on %s", path)
	}
	return os.WriteFile(m.abs(path), data, perm)
}
func (m *memFS) ReadFile(path string) ([]byte, error) { return os.ReadFile(m.abs(path)) }
func (m *memFS) Chmod(path string, perm os.FileMode) error {
	if m.failChmod != "" && strings.Contains(path, m.failChmod) {
		return fmt.Errorf("injected chmod failure on %s", path)
	}
	return os.Chmod(m.abs(path), perm)
}
func (m *memFS) Rename(old, new string) error {
	if m.failRename != "" && (strings.Contains(old, m.failRename) || strings.Contains(new, m.failRename)) {
		return fmt.Errorf("injected rename failure old=%s new=%s", old, new)
	}
	return os.Rename(m.abs(old), m.abs(new))
}
func (m *memFS) RemoveAll(path string) error { return os.RemoveAll(m.abs(path)) }
func (m *memFS) Remove(path string) error    { return os.Remove(m.abs(path)) }

// fakeRunner is a CommandRunner that records calls and returns canned output or
// errors. Each call is matched against the recorded (name, args) keys; an exact
// match wins, otherwise the wildcard "*" key is used.
type fakeRunner struct {
	outputs map[string]string // key -> stdout
	errs    map[string]error  // key -> error
	calls   []string          // recorded "name args..." in order
}

func newFakeRunner() *fakeRunner {
	return &fakeRunner{outputs: map[string]string{}, errs: map[string]error{}}
}

func keyOf(name string, args []string) string { return name + " " + strings.Join(args, " ") }

func (r *fakeRunner) Run(name string, args ...string) error {
	k := keyOf(name, args)
	r.calls = append(r.calls, k)
	if err, ok := r.errs[k]; ok {
		return err
	}
	if err, ok := r.errs["*"]; ok {
		return err
	}
	return nil
}

func (r *fakeRunner) Output(name string, args ...string) ([]byte, error) {
	k := keyOf(name, args)
	r.calls = append(r.calls, k)
	if err, ok := r.errs[k]; ok {
		return nil, err
	}
	if err, ok := r.errs["*"]; ok {
		return nil, err
	}
	if out, ok := r.outputs[k]; ok {
		return []byte(out), nil
	}
	return []byte(r.outputs["*"]), nil
}

// callsContaining reports whether any recorded call contains substr.
func (r *fakeRunner) callsContaining(substr string) bool {
	for _, c := range r.calls {
		if strings.Contains(c, substr) {
			return true
		}
	}
	return false
}

// fixedClock returns a constant time for deterministic result timestamps.
type fixedClock struct{ t time.Time }

func (f fixedClock) Now() time.Time { return f.t }

// testingT is the small subset of *testing.T used by helpers, so they can be
// shared between tests and examples without importing testing everywhere.
type testingT interface {
	Helper()
	TempDir() string
	Fatalf(format string, args ...any)
}

// writeDebianOSRelease writes a Debian-style /etc/os-release under the fake
// filesystem's temp root so detection has realistic input.
func writeDebianOSRelease(t testingT, m *memFS, id, version string) {
	t.Helper()
	content := fmt.Sprintf(`PRETTY_NAME="%s %s"
NAME="%s"
VERSION_ID="%s"
ID=%s
`, id, version, id, version, id)
	if err := m.MkdirAll("/etc", 0o755); err != nil {
		t.Fatalf("mkdir /etc: %v", err)
	}
	if err := m.WriteFile("/etc/os-release", []byte(content), 0o644); err != nil {
		t.Fatalf("write os-release: %v", err)
	}
}

// mkdir creates a directory under the fake filesystem's temp root, failing the
// test on error.
func mkdir(t testingT, m *memFS, path string) {
	t.Helper()
	if err := m.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
}

// writeBinary writes a fake executable file at path with the given content.
func writeBinary(t testingT, m *memFS, path, content string) {
	t.Helper()
	if err := m.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir for binary: %v", err)
	}
	if err := m.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatalf("write binary %s: %v", path, err)
	}
}
