package install

import (
	"os"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
)

// InitNodeConfig is the input to N00-F01 InitNode. It carries the agent source
// binary path and optional overrides for the service user/UDS socket used when
// rendering the systemd unit. The orchestration is idempotent: running InitNode
// twice with the same config leaves the host in the same state.
type InitNodeConfig struct {
	// AgentBinary is the source agent binary to install (N00-F02 input). It must
	// already exist on disk.
	AgentBinary string
	// ServiceUser overrides the unit User (defaults to "xui").
	ServiceUser string
	// UDSSocket overrides the agent UDS path (defaults to /run/xui/agent.sock).
	UDSSocket string
	// DryRun, when true, writes units but skips the daemon-reload (passed
	// through to the unit installer). Detection, directories and agent install
	// still run.
	DryRun bool
}

// Bootstrapper implements N00-F01 InitNode. It composes the four sub-functions
// (DetectNodeEnvironment, CreateNodeDirectories, InstallAgent,
// InstallSystemdUnits) in that fixed order and aggregates their reports into an
// InitResult. Side effects are shared across the composed components via the
// injected fs/runner/version/clock fields, so one fake set drives a full
// end-to-end bootstrap in a temp directory.
//
// On a step failure, InitNode stops at the failing step, returns the partial
// InitResult aggregated so far wrapped in a *DomainError with code
// node.bootstrap_failed whose Op names the failed step (InitNode.<step>) and
// whose wrapped cause keeps its original code (e.g. node.directory_create_failed)
// so callers can match the precise cause via errors.Is / errors.CodeOf.
type Bootstrapper struct {
	fs      Filesystem
	runner  CommandRunner
	version VersionReader
	clock   Clock
	// isRoot/lookPath are wired into the detector for testability.
	isRoot   func() int
	lookPath func(string) (string, error)
	// Layout is the shared layout for the composed components.
	Layout Layout
}

// NewBootstrapper builds a Bootstrapper with OS defaults and the production
// layout.
func NewBootstrapper() Bootstrapper {
	return Bootstrapper{
		fs:       OSFilesystem{},
		runner:   ExecRunner{},
		version:  ExecVersionReader{Runner: ExecRunner{}},
		clock:    RealClock{},
		isRoot:   os.Getuid,
		lookPath: lookPathFunc,
		Layout:   Layout{},
	}
}

// InitNode runs the full bootstrap and returns a Result carrying the InitResult
// or a *DomainError. The order is fixed: detect -> dirs -> agent -> units.
func (b Bootstrapper) InitNode(cfg InitNodeConfig) result.Result[InitResult] {
	out := InitResult{}

	// 1) Detect environment (N00-F05).
	det := b.detector()
	envRes := det.Detect()
	if envRes.IsErr() {
		return result.Err[InitResult](errBootstrapFailed("detect", envRes.Err()))
	}
	out.Environment = envRes.Value()
	out.Steps = append(out.Steps, "detect")

	// 2) Create directories (N00-F04).
	creator := b.directoryCreator()
	layout, err := creator.Create()
	if err != nil {
		// Agent step never ran; Agent stays zero-valued.
		return result.Err[InitResult](errBootstrapFailed("dirs", err))
	}
	out.Layout = *layout
	out.Steps = append(out.Steps, "dirs")

	// 3) Install agent (N00-F02).
	inst := b.agentInstaller()
	install, err := inst.Install(cfg.AgentBinary)
	if err != nil {
		return result.Err[InitResult](errBootstrapFailed("agent", err))
	}
	out.Agent = *install
	out.Steps = append(out.Steps, "agent")

	// 4) Install systemd units (N00-F03). The unit directory may not exist on a
	// clean host; ensure it is present before writing units.
	ui := b.unitInstaller(cfg.DryRun)
	if err := b.ensureUnitDir(); err != nil {
		return result.Err[InitResult](errBootstrapFailed("units", err))
	}
	tmpl := RenderAgentUnit(AgentUnitSpec{
		User:        cfg.ServiceUser,
		AgentBinary: b.Layout.AgentBinaryPath(),
		UDSSocket:   cfg.UDSSocket,
	})
	if err := ui.Install([]UnitTemplate{tmpl}); err != nil {
		return result.Err[InitResult](errBootstrapFailed("units", err))
	}
	out.Steps = append(out.Steps, "units")

	return result.Ok(out)
}

// detector builds the EnvironmentDetector sharing this bootstrapper's side
// effects.
func (b Bootstrapper) detector() EnvironmentDetector {
	return EnvironmentDetector{
		fs: b.fs, runner: b.runner, clock: b.clock,
		isRoot: b.isRoot, lookPath: b.lookPath,
	}
}

// directoryCreator builds the DirectoryCreator sharing this bootstrapper's fs.
func (b Bootstrapper) directoryCreator() DirectoryCreator {
	return DirectoryCreator{fs: b.fs, Layout: b.Layout}
}

// agentInstaller builds the AgentInstaller sharing this bootstrapper's side
// effects.
func (b Bootstrapper) agentInstaller() AgentInstaller {
	return AgentInstaller{fs: b.fs, version: b.version, clock: b.clock, Layout: b.Layout}
}

// unitInstaller builds the UnitInstaller. The unit directory is taken from the
// environment-detected UnitDir when available so it matches the real system;
// otherwise it falls back to the layout default.
func (b Bootstrapper) unitInstaller(dryRun bool) UnitInstaller {
	return UnitInstaller{
		fs: b.fs, runner: b.runner, Layout: b.Layout,
		UnitDir: b.Layout.Path("units"),
		DryRun:  dryRun,
	}
}

// ensureUnitDir makes sure the unit directory exists before the unit installer
// tries to write into it. On a real system /etc/systemd/system already exists,
// so this is a no-op; on a clean/fake host it creates the directory.
func (b Bootstrapper) ensureUnitDir() error {
	fs := b.fs
	if fs == nil {
		fs = OSFilesystem{}
	}
	dir := b.Layout.Path("units")
	if err := fs.MkdirAll(dir, 0o755); err != nil {
		return errDirectoryCreateFailed("InitNode.units", dir, err)
	}
	return nil
}

// derrorsSentinel is a compile-time assertion that this file exercises the PM00
// error contract; it also documents the code set. Keep in sync with errors.go.
var _ derrors.Code = codeBootstrapFailed
