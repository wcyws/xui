package install

// UnitInstaller implements N00-F03 InstallSystemdUnits. It renders the supplied
// unit templates to the systemd unit directory and then executes an injectable
// daemon-reload. The daemon-reload command is injected so unit tests can assert
// it is called and simulate its failure without touching a real systemd.
//
// Per the catalog, the function returns an error (nil on success). It does not
// enable or start any unit, and it must not operate on the real systemd from a
// unit test — that is enforced by injecting a fake runner.
type UnitInstaller struct {
	fs     Filesystem
	runner CommandRunner
	// Layout locates the unit directory (Layout.Path("units")).
	Layout Layout
	// DryRun, when true, writes the units to disk but skips the daemon-reload
	// call. It is intended for smoke/inspection only.
	DryRun bool
	// UnitDir overrides Layout.Path("units") when non-empty (mainly for tests
	// that relocate the unit directory under a temp root via the filesystem).
	UnitDir string
}

// NewUnitInstaller builds a UnitInstaller with OS defaults.
func NewUnitInstaller() UnitInstaller {
	return UnitInstaller{fs: OSFilesystem{}, runner: ExecRunner{}, Layout: Layout{}}
}

// Install writes each template to the unit directory (mode 0644, the
// conventional mode for systemd units) and, when DryRun is false, runs
// `systemctl daemon-reload` via the injected runner. A render/validation error
// returns node.unit_render_failed; a write error returns node.unit_write_failed
// with the path in Context; a daemon-reload failure returns
// node.daemon_reload_failed.
func (u UnitInstaller) Install(templates []UnitTemplate) error {
	const op = "InstallSystemdUnits"
	fs := u.fs
	if fs == nil {
		fs = OSFilesystem{}
	}
	runner := u.runner
	if runner == nil {
		runner = ExecRunner{}
	}

	unitDir := u.UnitDir
	if unitDir == "" {
		unitDir = u.Layout.Path("units")
	}

	for _, tmpl := range templates {
		if err := validateUnitName(tmpl.Name); err != nil {
			return errUnitRenderFailed(op, tmpl.Name, err)
		}
		if tmpl.Content == "" {
			return errUnitRenderFailed(op, tmpl.Name, errEmpty("unit content is empty"))
		}
		path := unitFilePath(unitDir, tmpl.Name)
		if err := fs.WriteFile(path, []byte(tmpl.Content), 0o644); err != nil {
			return errUnitWriteFailed(op, path, err)
		}
	}

	if u.DryRun {
		return nil
	}
	if err := runner.Run("systemctl", "daemon-reload"); err != nil {
		return errDaemonReloadFailed(op, err)
	}
	return nil
}

// errEmpty wraps a plain validation message into an error.
func errEmpty(msg string) error { return &simpleErr{msg: msg} }

type simpleErr struct{ msg string }

func (e *simpleErr) Error() string { return e.msg }
