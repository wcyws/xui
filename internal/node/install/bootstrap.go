package install

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	nodestate "github.com/wcyws/xui/internal/node/state/core"
)

// InitNodeConfig is the input to N00-F01 InitNode. It carries the agent source
// binary path, the exact authoritative Node ID, optional state/layout overrides,
// and optional service user value used when rendering the systemd unit. The
// orchestration is idempotent: running InitNode twice with the same config
// leaves the host in the same state.
type InitNodeConfig struct {
	// CoreType and APIAddress must be supplied together to write canonical config.
	CoreType   string
	APIAddress string
	// AgentBinary is the source agent binary to install (N00-F02 input). It must
	// already exist on disk.
	AgentBinary string
	// ServiceUser overrides the unit User (defaults to "xui").
	ServiceUser string
	// DryRun, when true, writes units but skips the daemon-reload (passed
	// through to the unit installer). Detection, directories and agent install
	// still run.
	DryRun bool
	// StateDBPath optionally overrides the state database path. When empty,
	// InitNode uses filepath.Join(Layout.Path("var"), "state.db").
	StateDBPath string
	// Root optionally configures the existing Layout.Root for this invocation.
	// An empty value leaves the bootstrapper's current layout unchanged; the
	// production bootstrapper's zero layout remains rooted at "/".
	Root string
	// NodeID is the authoritative exact identity to persist in node.id. It must
	// be non-empty and contain no leading or trailing whitespace; valid bytes are
	// stored without trimming or normalization.
	NodeID string
}

// nodeStateHandle is the caller-owned Node state database handle used by the
// bootstrap orchestration. The implementation adapter wraps the *sql.DB
// returned by the state core; tests inject a small handle to prove ownership
// and exactly-once close behavior without opening a real database.
type nodeStateHandle interface {
	Close() error
}

// nodeMetaRepository is the narrow metadata seam consumed by InitNode. The
// concrete production implementation is state/core.MetaRepository; the
// repository does not own the database lifecycle.
type nodeMetaRepository interface {
	GetMeta(key string) (string, error)
	SetMeta(key, value string) error
}

type stateDBOpener func(path string) (nodeStateHandle, error)
type stateDBMigrator func(nodeStateHandle) error
type stateMetaFactory func(nodeStateHandle) nodeMetaRepository

// sqlStateHandle adapts the state core's *sql.DB to the narrow bootstrap seam.
type sqlStateHandle struct{ db *sql.DB }

func (h *sqlStateHandle) Close() error {
	if h == nil || h.db == nil {
		return errors.New("node state database handle is unavailable")
	}
	return h.db.Close()
}

func openNodeStateDB(path string) (nodeStateHandle, error) {
	db, err := nodestate.OpenStateDB(path)
	if err != nil {
		return nil, err
	}
	return &sqlStateHandle{db: db}, nil
}

func migrateNodeStateDB(handle nodeStateHandle) error {
	sqlHandle, ok := handle.(*sqlStateHandle)
	if !ok || sqlHandle == nil || sqlHandle.db == nil {
		return errors.New("node state database handle is unavailable")
	}
	_, err := nodestate.MigrateStateDB(sqlHandle.db)
	return err
}

func newNodeMetaRepository(handle nodeStateHandle) nodeMetaRepository {
	sqlHandle, ok := handle.(*sqlStateHandle)
	if !ok || sqlHandle == nil {
		return nil
	}
	return nodestate.NewMetaRepository(sqlHandle.db)
}

// Bootstrapper implements N00-F01 InitNode. It composes the four installer
// sub-functions plus the Node state lifecycle in a fixed order and aggregates
// their reports into an InitResult. Side effects are shared across the composed
// components via the injected fs/runner/version/clock/state fields, so one fake
// set drives a full end-to-end bootstrap in a temp directory.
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
	// State lifecycle seams default to the production Node state core and are
	// injectable so the orchestration order and ownership can be tested without
	// touching a host database.
	openStateDB       stateDBOpener
	migrateStateDB    stateDBMigrator
	newMetaRepository stateMetaFactory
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
// or a *DomainError. The order is fixed: validate -> detect -> dirs -> state ->
// agent -> units.
func (b Bootstrapper) InitNode(cfg InitNodeConfig) result.Result[InitResult] {
	out, err := b.InitNodeDetailed(cfg)
	if err != nil {
		return result.Err[InitResult](err)
	}
	return result.Ok(out)
}

// InitNodeDetailed preserves completed steps on failure for the Bootstrap caller.
func (b Bootstrapper) InitNodeDetailed(cfg InitNodeConfig) (out InitResult, err error) {
	out.FailurePhase = "validate"
	if err := validateInitNodeConfig(cfg); err != nil {
		return out, errBootstrapFailed("validate", err)
	}
	if cfg.Root != "" {
		b.Layout.Root = cfg.Root
	}

	out.NodeID = cfg.NodeID
	out.StateDBPath = b.stateDBPath(cfg)

	// 1) Detect environment (N00-F05).
	out.FailurePhase = "detect"
	det := b.detector()
	envRes := det.Detect()
	if envRes.IsErr() {
		return out, errBootstrapFailed("detect", envRes.Err())
	}
	out.Environment = envRes.Value()
	out.Steps = append(out.Steps, "detect")

	// 2) Create directories (N00-F04).
	out.FailurePhase = "dirs"
	creator := b.directoryCreator()
	layout, err := creator.Create()
	if err != nil {
		// Agent step never ran; Agent stays zero-valued.
		return out, errBootstrapFailed("dirs", err)
	}
	out.Layout = *layout
	out.Steps = append(out.Steps, "dirs")

	// 3) Initialize the Node state identity before installing runnable service
	// artifacts. This is fail-forward: committed state is never removed after a
	// later agent or unit failure.
	out.FailurePhase = "state"
	if err := b.initializeState(out.StateDBPath, cfg.NodeID); err != nil {
		return out, errBootstrapFailed("state", err)
	}
	out.Steps = append(out.Steps, "state")

	if cfg.CoreType != "" {
		out.FailurePhase = "agent-config"
		data, err := MarshalAgentConfig(AgentConfigInput{CoreType: cfg.CoreType, APIAddress: cfg.APIAddress, StateDBPath: out.StateDBPath, IPCSocketPath: filepath.Join(b.Layout.Path("run"), "agent.sock")})
		if err != nil {
			return out, errBootstrapFailed("agent-config", err)
		}
		fs := b.fs
		if fs == nil {
			fs = OSFilesystem{}
		}
		path := filepath.Join(b.Layout.Path("etc/agent"), "config.json")
		existing, readErr := fs.ReadFile(path)
		if readErr == nil && string(existing) != string(data) {
			return out, errBootstrapFailed("agent-config", errors.New("existing Agent configuration differs"))
		}
		if readErr != nil && !os.IsNotExist(readErr) {
			return out, errBootstrapFailed("agent-config", readErr)
		}
		if os.IsNotExist(readErr) {
			if err := fs.WriteFile(path, data, 0600); err != nil {
				return out, errBootstrapFailed("agent-config", err)
			}
		}
		out.AgentConfigWritten = true
		out.Steps = append(out.Steps, "agent-config")
	}

	// 4) Install agent (N00-F02).
	out.FailurePhase = "agent"
	inst := b.agentInstaller()
	install, err := inst.Install(cfg.AgentBinary)
	if err != nil {
		return out, errBootstrapFailed("agent", err)
	}
	out.Agent = *install
	out.Steps = append(out.Steps, "agent")

	// 5) Install systemd units (N00-F03). The unit directory may not exist on a
	// clean host; ensure it is present before writing units.
	out.FailurePhase = "units"
	ui := b.unitInstaller(cfg.DryRun)
	if err := b.ensureUnitDir(); err != nil {
		return out, errBootstrapFailed("units", err)
	}
	tmpl := RenderAgentUnit(AgentUnitSpec{
		User:        cfg.ServiceUser,
		WantsCore:   cfg.CoreType != "",
		CoreType:    cfg.CoreType,
		AgentBinary: b.Layout.AgentBinaryPath(),
	})
	if err := ui.Install([]UnitTemplate{tmpl}); err != nil {
		return out, errBootstrapFailed("units", err)
	}
	out.Steps = append(out.Steps, "units")

	out.FailurePhase = ""
	return out, nil
}

func validateInitNodeConfig(cfg InitNodeConfig) error {
	if cfg.CoreType != "" || cfg.APIAddress != "" {
		if _, err := MarshalAgentConfig(AgentConfigInput{CoreType: cfg.CoreType, APIAddress: cfg.APIAddress}); err != nil {
			return err
		}
	}
	if cfg.NodeID == "" || strings.TrimSpace(cfg.NodeID) != cfg.NodeID {
		return errConfigInvalid("NodeID")
	}
	return nil
}

func (b Bootstrapper) stateDBPath(cfg InitNodeConfig) string {
	if cfg.StateDBPath != "" {
		return cfg.StateDBPath
	}
	return filepath.Join(b.Layout.Path("var"), "state.db")
}

func (b Bootstrapper) initializeState(path, nodeID string) error {
	if b.openStateDB == nil {
		if handled, err := b.initializeNewState(path, nodeID); handled {
			return err
		}
	}
	return b.initializeExistingState(path, nodeID)
}

func (b Bootstrapper) initializeExistingState(path, nodeID string) (err error) {
	open := b.openStateDB
	if open == nil {
		open = openNodeStateDB
	}
	migrate := b.migrateStateDB
	if migrate == nil {
		migrate = migrateNodeStateDB
	}
	newMeta := b.newMetaRepository
	if newMeta == nil {
		newMeta = newNodeMetaRepository
	}

	handle, openErr := open(path)
	if handle == nil {
		if openErr == nil {
			openErr = errors.New("state opener returned a nil handle")
		}
		return errStateFailed("open", path, openErr)
	}
	defer func() {
		closeErr := handle.Close()
		if closeErr == nil {
			return
		}
		if err == nil {
			err = errStateFailed("close", path, closeErr)
			return
		}
		err = errStateFailed("close", path, errors.Join(err, closeErr))
	}()
	if openErr != nil {
		return errStateFailed("open", path, openErr)
	}

	if err := migrate(handle); err != nil {
		return errStateFailed("migrate", path, err)
	}
	meta := newMeta(handle)
	if meta == nil {
		return errStateFailed("repo", path, errors.New("metadata repository is unavailable"))
	}
	existing, err := meta.GetMeta(nodestate.NodeIDMetaKey)
	if err != nil && !errors.Is(err, derrors.ErrNotFound) {
		return errStateFailed("get", path, err)
	}
	if err == nil && existing != nodeID {
		return errIdentityConflict(path, existing, nodeID)
	}
	if err := meta.SetMeta(nodestate.NodeIDMetaKey, nodeID); err != nil {
		return errStateFailed("set", path, err)
	}
	return nil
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
