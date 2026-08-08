package install

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
)

// AgentInstaller implements N00-F02 InstallAgent. It validates the input
// binary, copies (or replaces) it at the agent target path, preserves the
// executable permission, reads the installed version, and returns an
// InstallResult. Side effects (file system, version read, clock) are injected
// so the installer is fully testable against a temp directory and a fake runner.
type AgentInstaller struct {
	fs      Filesystem
	version VersionReader
	clock   Clock
	// Layout is the resolved layout; the agent target is Layout.AgentBinaryPath.
	Layout Layout
}

// NewAgentInstaller builds an AgentInstaller with OS defaults.
func NewAgentInstaller() AgentInstaller {
	return AgentInstaller{
		fs:      OSFilesystem{},
		version: ExecVersionReader{Runner: ExecRunner{}},
		clock:   RealClock{},
		Layout:  Layout{},
	}
}

// Install stages the binary at srcPath beside the agent target, preserves
// executable mode 0755, and atomically renames the staged file over the target
// after the staging checks. It then reads the installed version. It returns:
//
//   - node.binary_missing (invalid) when srcPath does not exist;
//   - node.binary_copy_failed when the copy fails (Context: src, dst);
//   - the InstallResult still reports a successful install when the version
//     read fails, but Version is empty. A separate node.version_unreadable
//     error is NOT raised here so that a functioning binary with an odd version
//     format still installs; callers wanting strict version checks use Upgrade.
func (a AgentInstaller) Install(srcPath string) (*InstallResult, error) {
	const op = "InstallAgent"
	fs := a.fs
	if fs == nil {
		fs = OSFilesystem{}
	}
	version := a.version
	if version == nil {
		version = ExecVersionReader{Runner: ExecRunner{}}
	}
	clock := a.clock
	if clock == nil {
		clock = RealClock{}
	}

	if !fs.Exists(srcPath) {
		return nil, errBinaryMissing(op, srcPath)
	}

	dst := a.Layout.AgentBinaryPath()
	replaced := fs.Exists(dst)
	tmp := dst + ".install-new"

	hash, _ := sha256OfFile(fs, srcPath)

	if err := fs.Copy(srcPath, tmp, mode0755); err != nil {
		return nil, errBinaryCopyFailed(op, srcPath, dst, withStagingCleanup(err, fs, tmp))
	}
	// Preserve executable permission regardless of the source's mode on the
	// (fake) filesystem; a service binary must be executable. This happens on
	// the staging path so a chmod failure cannot damage the live target.
	if err := fs.Chmod(tmp, mode0755); err != nil {
		return nil, errBinaryCopyFailed(op, srcPath, dst, withStagingCleanup(err, fs, tmp))
	}

	result := &InstallResult{
		Binary:      dst,
		SourceHash:  hash,
		Replaced:    replaced,
		InstalledAt: clock.Now(),
	}
	if err := fs.Rename(tmp, dst); err != nil {
		return nil, errBinaryCopyFailed(op, srcPath, dst, withStagingCleanup(err, fs, tmp))
	}
	// Version read is best-effort on install: a working binary that reports an
	// unfamiliar version shape should still install. Callers that need a strict
	// version guarantee use UpgradeNodePackage.
	if v, err := version.Read(dst); err == nil {
		result.Version = v
	}
	return result, nil
}

// sha256OfFile computes the hex SHA-256 of the file at path, returning "" on
// any read error. It is used for the audit/idempotency hash; a hash failure is
// non-fatal.
func sha256OfFile(fs Filesystem, path string) (string, error) {
	data, err := fs.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// mode0755 is the canonical executable mode for installed binaries.
const mode0755 os.FileMode = 0o755
