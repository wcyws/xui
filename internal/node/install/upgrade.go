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
// temp file and an atomic rename. The sequence is:
//
//  1. Validate srcPath exists (node.binary_missing otherwise).
//  2. Read the current (old) version from the installed binary, if present.
//  3. Copy srcPath to a temp file beside the target, chmod 0755.
//  4. Read the new version from the temp file (node.version_unreadable aborts
//     before the swap so the old binary is untouched).
//  5. Back up the existing target (if any) to "<target>.upgrade-backup".
//  6. Atomically rename the temp file over the target.
//  7. On any failure after the backup, restore the backup and mark RolledBack.
//
// On success the backup is removed. On a failure where no swap happened the old
// binary is left in place. The returned *DomainError carries old/new version in
// Context when known.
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
	if err := fs.Copy(srcPath, tmp, mode0755); err != nil {
		return nil, errUpgradeFailed(op, oldVersion, "", errBinaryCopyFailed(op, srcPath, tmp, err))
	}
	if err := fs.Chmod(tmp, mode0755); err != nil {
		_ = fs.Remove(tmp)
		return nil, errUpgradeFailed(op, oldVersion, "", err)
	}

	// Read the new version from the staged file BEFORE swapping. A version-read
	// failure here means we reject the upgrade without touching the old binary.
	newVersion, err := version.Read(tmp)
	if err != nil {
		_ = fs.Remove(tmp)
		return nil, errUpgradeFailed(op, oldVersion, "", errVersionUnreadable(op, tmp, err))
	}

	// Back up the existing target so we can roll back.
	backup := target + ".upgrade-backup"
	hadBackup := false
	if replaced {
		// Move the current binary aside. Rename is atomic; if it fails we abort
		// before any destructive step.
		if err := fs.Rename(target, backup); err != nil {
			_ = fs.Remove(tmp)
			return nil, errUpgradeFailed(op, oldVersion, newVersion, err)
		}
		hadBackup = true
	}

	// Atomic swap: rename staged file over the target.
	if err := fs.Rename(tmp, target); err != nil {
		// Swap failed: restore the backup if we made one.
		if hadBackup {
			_ = fs.Rename(backup, target)
		}
		_ = fs.Remove(tmp)
		return &UpgradeResult{
			Binary: target, OldVersion: oldVersion, NewVersion: newVersion,
			Replaced: replaced, UpgradedAt: clock.Now(), RolledBack: hadBackup,
		}, errUpgradeFailed(op, oldVersion, newVersion, err)
	}

	// Success: clean up the backup.
	if hadBackup {
		_ = fs.Remove(backup)
	}

	return &UpgradeResult{
		Binary:     target,
		OldVersion: oldVersion,
		NewVersion: newVersion,
		Replaced:   replaced,
		UpgradedAt: clock.Now(),
	}, nil
}
