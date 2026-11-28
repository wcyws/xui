package install

// Upgrader implements N00-F06 UpgradeNodePackage. It atomically replaces the
// installed agent binary with a new one using a temp file + rename, reads the
// old and new versions, and — on failure — restores the previous binary so the
// node never ends up without a working agent. Side effects are injected so the
// upgrade is fully testable against a temp directory and a fake runner.
//
// The contract's "replace xnode/agent and restart agent" responsibility is
// scoped here to the binary replacement; restarting the systemd service is the
// responsibility of the agent lifecycle work (later PM01) and is deliberately
// not performed here. The returned UpgradeResult reports the versions and
// whether a rollback happened, satisfying "版本可回显".
type Upgrader struct {
	fs      Filesystem
	version VersionReader
	clock   Clock
	// Layout locates the target binary (Layout.AgentBinaryPath()).
	Layout Layout
}

// NewUpgrader builds an Upgrader with OS defaults.
func NewUpgrader() Upgrader {
	return Upgrader{
		fs:      OSFilesystem{},
		version: ExecVersionReader{Runner: ExecRunner{}},
		clock:   RealClock{},
		Layout:  Layout{},
	}
}

// Upgrade replaces the installed agent binary with the one at srcPath using a
// same-directory staging file and one atomic rename over the live target. The
// sequence is:
//
//  1. Validate srcPath exists (node.binary_missing otherwise).
//  2. Read the current (old) version from the installed binary, if present.
//  3. Copy srcPath to a temp file beside the target, chmod 0755.
//  4. Read the new version from the temp file (node.version_unreadable aborts
//     before the swap so the old binary is untouched).
//  5. Atomically rename the temp file over the target. On POSIX this replaces
//     an existing target without a target-path absence window.
//
// On any failure before or during the swap, the old target is left untouched and
// the staging file is cleaned up. No backup/restore phase is needed, so a
// failed swap reports RolledBack=false. The returned *DomainError carries
// old/new version in Context when known.
func (u Upgrader) Upgrade(srcPath string) (*UpgradeResult, error) {
	const op = "UpgradeNodePackage"
	fs := u.fs
	if fs == nil {
		fs = OSFilesystem{}
	}
	version := u.version
	if version == nil {
		version = ExecVersionReader{Runner: ExecRunner{}}
	}
	clock := u.clock
	if clock == nil {
		clock = RealClock{}
	}

	if !fs.Exists(srcPath) {
		return nil, errBinaryMissing(op, srcPath)
	}

	target := u.Layout.AgentBinaryPath()
	replaced := fs.Exists(target)

	// Old version (best-effort; missing/unreadable is not fatal pre-swap).
	var oldVersion string
	if replaced {
		if v, err := version.Read(target); err == nil {
			oldVersion = v
		}
	}

	// Stage the new binary in a temp file beside the target.
	tmp := target + ".upgrade-new"
	if err := stageUpgradeFile(fs, op, srcPath, tmp); err != nil {
		return nil, errUpgradeFailed(op, oldVersion, "", withStagingCleanup(err, fs, tmp))
	}

	// Read the new version from the staged file BEFORE swapping. A version-read
	// failure here means we reject the upgrade without touching the old binary.
	newVersion, err := version.Read(tmp)
	if err != nil {
		cause := errVersionUnreadable(op, tmp, err)
		return nil, errUpgradeFailed(op, oldVersion, "", withStagingCleanup(cause, fs, tmp))
	}

	// Atomic swap: rename the staged file over the target. The source and target
	// are in the same directory, so the OS implementation keeps the target path
	// continuously available while replacing its directory entry.
	if err := fs.Rename(tmp, target); err != nil {
		result := &UpgradeResult{
			Binary: target, OldVersion: oldVersion, NewVersion: newVersion,
			Replaced: replaced, UpgradedAt: clock.Now(), RolledBack: false,
		}
		return result, errUpgradeFailed(op, oldVersion, newVersion, withStagingCleanup(err, fs, tmp))
	}

	return &UpgradeResult{
		Binary:     target,
		OldVersion: oldVersion,
		NewVersion: newVersion,
		Replaced:   replaced,
		UpgradedAt: clock.Now(),
	}, nil
}

func stageUpgradeFile(fs Filesystem, op, source, staged string) error {
	if err := fs.Copy(source, staged, mode0755); err != nil {
		return errBinaryCopyFailed(op, source, staged, err)
	}
	return fs.Chmod(staged, mode0755)
}
