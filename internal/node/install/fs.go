package install

import (
	"fmt"
	"io"
	"os"
)

// Filesystem abstracts the file-system side effects used by the Node installer
// so they can be replaced in tests. The operating-system implementation is
// [OSFilesystem]; tests may provide a fake rooted at a temp directory.
//
// The interface intentionally mirrors a small subset of the os package rather
// than wrapping every os call — only what the installer needs.
type Filesystem interface {
	// MkdirAll creates the directory and any necessary parents with the given
	// permission bits (subject to umask on the OS implementation).
	MkdirAll(path string, perm os.FileMode) error
	// Exists reports whether path exists. An error accessing the path (other
	// than "not exist") is treated as "does not exist".
	Exists(path string) bool
	// Stat returns metadata for path.
	Stat(path string) (FileInfo, error)
	// Copy copies the regular file at src to dst, creating or truncating dst.
	// dst is created with perm. It does not preserve ownership; callers that
	// need ownership preservation do so after a successful copy.
	Copy(src, dst string, perm os.FileMode) error
	// WriteFile writes data to path with perm, creating or truncating it.
	WriteFile(path string, data []byte, perm os.FileMode) error
	// ReadFile reads the entire file at path.
	ReadFile(path string) ([]byte, error)
	// Chmod changes the mode bits of path.
	Chmod(path string, perm os.FileMode) error
	// Rename renames (moves) old to new. On the OS implementation this is atomic
	// when old and new are on the same filesystem.
	Rename(old, new string) error
	// RemoveAll removes path and any children it contains, like os.RemoveAll.
	RemoveAll(path string) error
	// Remove removes the named file. It returns an error if path is a non-empty
	// directory or does not exist.
	Remove(path string) error
}

// FileInfo carries the small subset of file metadata the installer needs.
type FileInfo struct {
	Mode os.FileMode
	Size int64
	Dir  bool
}

// OSFilesystem is the Filesystem implementation backed by the os package.
type OSFilesystem struct{}

// MkdirAll implements Filesystem.
func (OSFilesystem) MkdirAll(path string, perm os.FileMode) error {
	return os.MkdirAll(path, perm)
}

// Exists implements Filesystem.
func (OSFilesystem) Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Stat implements Filesystem.
func (OSFilesystem) Stat(path string) (FileInfo, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return FileInfo{}, err
	}
	return FileInfo{Mode: fi.Mode(), Size: fi.Size(), Dir: fi.IsDir()}, nil
}

// Copy implements Filesystem.
func (OSFilesystem) Copy(src, dst string, perm os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// WriteFile implements Filesystem.
func (OSFilesystem) WriteFile(path string, data []byte, perm os.FileMode) error {
	return os.WriteFile(path, data, perm)
}

// ReadFile implements Filesystem.
func (OSFilesystem) ReadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// Chmod implements Filesystem.
func (OSFilesystem) Chmod(path string, perm os.FileMode) error {
	return os.Chmod(path, perm)
}

// Rename implements Filesystem.
func (OSFilesystem) Rename(old, new string) error {
	return os.Rename(old, new)
}

// RemoveAll implements Filesystem.
func (OSFilesystem) RemoveAll(path string) error {
	return os.RemoveAll(path)
}

// Remove implements Filesystem.
func (OSFilesystem) Remove(path string) error {
	return os.Remove(path)
}

// cleanupStaging removes a temporary file if it exists. A failed copy may not
// have created the path, so a missing staging file is already a successful
// cleanup. Any other removal failure is returned to the caller instead of
// being silently discarded.
func cleanupStaging(fs Filesystem, path string) error {
	if !fs.Exists(path) {
		return nil
	}
	return fs.Remove(path)
}

// withStagingCleanup preserves the primary operation error while making a
// staging cleanup failure observable to the caller.
func withStagingCleanup(primary error, fs Filesystem, path string) error {
	if cleanupErr := cleanupStaging(fs, path); cleanupErr != nil {
		return fmt.Errorf("%w; failed to clean staging file %q: %v", primary, path, cleanupErr)
	}
	return primary
}
