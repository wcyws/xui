package install

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/contracts/bundle"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/node/state/core"
)

// newTestBootstrapper wires a Bootstrapper to the temp-rooted memFS and a fake
// runner that reports a Linux/amd64 environment with systemd available.
func newTestBootstrapper(t *testing.T) (Bootstrapper, *memFS, *fakeRunner) {
	t.Helper()
	fs := newMemFS(t)
	// Provide a Debian-style os-release for realistic detection.
	writeDebianOSRelease(t, fs, "debian", "12")
	// Make the systemd socket exist so detection marks systemd available.
	mkdir(t, fs, "/run/systemd/system")
	runner := newFakeRunner()
	runner.outputs["uname -r"] = "6.1.0\n"
	runner.outputs["uname -m"] = "x86_64\n"
	b := Bootstrapper{
		fs:       fs,
		runner:   runner,
		version:  &fakeVersionReader{version: "9.9.9"},
		clock:    fixedClock{},
		isRoot:   func() int { return 0 },
		lookPath: func(string) (string, error) { return "/usr/bin/systemctl", nil },
		Layout:   Layout{},
	}
	events := []string{}
	wireFakeState(&b, &events, nil)
	return b, fs, runner
}

func TestBootstrapper_InitNode_FullAndIdempotent(t *testing.T) {
	b, fs, runner := newTestBootstrapper(t)
	src := "/tmp/agent-src"
	writeBinary(t, fs, src, "agent-bytes")

	cfg := InitNodeConfig{NodeID: "node-1", AgentBinary: src}

	// First run: all five steps complete.
	res := b.InitNode(cfg)
	if res.IsErr() {
		t.Fatalf("first InitNode error: %v", res.Err())
	}
	first := res.Value()
	if len(first.Steps) != 5 {
		t.Fatalf("Steps = %v, want 5", first.Steps)
	}
	wantSteps := []string{"detect", "dirs", "state", "agent", "units"}
	for i, s := range wantSteps {
		if first.Steps[i] != s {
			t.Errorf("Steps[%d] = %q, want %q", i, first.Steps[i], s)
		}
	}
	if first.Environment.OS != "debian" {
		t.Errorf("Environment.OS = %q", first.Environment.OS)
	}
	if len(first.Layout.Created) != len(layoutSpecs) {
		t.Errorf("Layout.Created = %d, want %d", len(first.Layout.Created), len(layoutSpecs))
	}
	if first.Agent.Version != "9.9.9" {
		t.Errorf("Agent.Version = %q", first.Agent.Version)
	}
	if first.Agent.Replaced {
		t.Errorf("first run Replaced = true, want false (fresh install)")
	}
	// unit written + daemon-reload called.
	if !fs.Exists("/etc/systemd/system/xnode-agent.service") {
		t.Errorf("agent unit not written")
	}
	if !runner.callsContaining("daemon-reload") {
		t.Errorf("daemon-reload not called")
	}

	// Second run: idempotent. No new dirs created, agent replaced (same path),
	// daemon-reload called again (units are always reloaded on install).
	res2 := b.InitNode(cfg)
	if res2.IsErr() {
		t.Fatalf("second InitNode error: %v", res2.Err())
	}
	second := res2.Value()
	if len(second.Layout.Created) != 0 {
		t.Errorf("second run Created = %v, want empty (idempotent)", second.Layout.Created)
	}
	if !second.Agent.Replaced {
		t.Errorf("second run Replaced = true, want true (binary already present)")
	}
	if len(second.Steps) != 5 {
		t.Errorf("second run Steps = %v, want 5", second.Steps)
	}
}

func TestBootstrapper_InitNode_StopsOnDirectoryFailure(t *testing.T) {
	b, fs, _ := newTestBootstrapper(t)
	// Inject a directory creation failure; detection still succeeds.
	fs.failMkdir = "/var/lib/xui"
	src := "/tmp/agent-src"
	writeBinary(t, fs, src, "agent-bytes")

	res := b.InitNode(InitNodeConfig{NodeID: "node-1", AgentBinary: src})
	if res.IsOk() {
		t.Fatalf("InitNode succeeded, want error")
	}
	err := res.Err()
	var de *derrors.DomainError
	if !errors.As(err, &de) {
		t.Fatalf("error not *DomainError: %T", err)
	}
	// Outer code is bootstrap_failed, Op names the dirs step.
	if de.Code != "node.bootstrap_failed" {
		t.Errorf("Code = %q, want node.bootstrap_failed", de.Code)
	}
	if de.Op != "InitNode.dirs" {
		t.Errorf("Op = %q, want InitNode.dirs", de.Op)
	}
	// The wrapped cause keeps the precise code, reachable via errors.Is.
	if !errors.Is(err, derrors.New(codeDirectoryCreateFailed, "")) {
		t.Errorf("underlying code not directory_create_failed: %v", err)
	}
	// The wrapped DomainError cause should carry the path in Context.
	var cause *derrors.DomainError
	errors.As(err, &cause)
	// errors.As finds the first DomainError (the bootstrap one); drill into Err.
	if inner, ok := de.Err.(*derrors.DomainError); ok {
		cause = inner
	}
	if cause == nil {
		t.Fatalf("could not extract inner cause")
	}
	var hasPath bool
	for _, kv := range cause.Context {
		if kv.Key == "path" {
			hasPath = true
		}
	}
	if !hasPath {
		t.Errorf("inner cause missing path context: %+v", cause.Context)
	}
}

func TestBootstrapper_InitNode_StopsOnDaemonReloadFailure(t *testing.T) {
	b, fs, runner := newTestBootstrapper(t)
	src := "/tmp/agent-src"
	writeBinary(t, fs, src, "agent-bytes")
	// Units step fails on daemon-reload.
	runner.errs["systemctl daemon-reload"] = errors.New("systemd busy")

	res := b.InitNode(InitNodeConfig{NodeID: "node-1", AgentBinary: src})
	if res.IsOk() {
		t.Fatalf("InitNode succeeded, want units error")
	}
	err := res.Err()
	var de *derrors.DomainError
	if !errors.As(err, &de) {
		t.Fatalf("error not *DomainError: %T", err)
	}
	if de.Op != "InitNode.units" {
		t.Errorf("Op = %q, want InitNode.units", de.Op)
	}
	if !errors.Is(err, derrors.New(codeDaemonReloadFailed, "")) {
		t.Errorf("underlying code not daemon_reload_failed: %v", err)
	}
}

func TestBootstrapper_InitNode_AgentMissingStopsAtAgent(t *testing.T) {
	b, fs, _ := newTestBootstrapper(t)
	// directories must still be created so we reach the agent step.
	_ = fs
	res := b.InitNode(InitNodeConfig{NodeID: "node-1", AgentBinary: "/tmp/no-such-binary"})
	if res.IsOk() {
		t.Fatalf("InitNode succeeded, want agent error")
	}
	var de *derrors.DomainError
	if !errors.As(res.Err(), &de) {
		t.Fatalf("error not *DomainError")
	}
	if de.Op != "InitNode.agent" {
		t.Errorf("Op = %q, want InitNode.agent", de.Op)
	}
	if !errors.Is(res.Err(), derrors.New(codeBinaryMissing, "")) {
		t.Errorf("underlying code not binary_missing")
	}
}

func TestBootstrapper_InitNode_ContractFieldsAndValidationAreFrozen(t *testing.T) {
	configType := reflect.TypeOf(InitNodeConfig{})
	for _, field := range []string{"NodeID", "StateDBPath", "Root"} {
		if _, ok := configType.FieldByName(field); !ok {
			t.Fatalf("InitNodeConfig.%s is missing", field)
		}
	}
	resultType := reflect.TypeOf(InitResult{})
	for _, field := range []string{"NodeID", "StateDBPath"} {
		if _, ok := resultType.FieldByName(field); !ok {
			t.Fatalf("InitResult.%s is missing", field)
		}
	}

	for _, nodeID := range []string{"", " node", "node ", "\tnode", "node\n", " \t"} {
		b, fs, runner := newTestBootstrapper(t)
		events := []string{}
		wireFakeState(&b, &events, nil)
		src := "/tmp/agent-src"
		writeBinary(t, fs, src, "agent-bytes")

		res := b.InitNode(InitNodeConfig{NodeID: nodeID, AgentBinary: src})
		if res.IsOk() {
			t.Fatalf("NodeID %q succeeded, want validation failure", nodeID)
		}
		if !errors.Is(res.Err(), derrors.New(codeConfigInvalid, "")) {
			t.Fatalf("NodeID %q error = %v, want config-invalid cause", nodeID, res.Err())
		}
		if len(events) != 0 || len(runner.calls) != 0 {
			t.Fatalf("NodeID %q side effects before validation: state=%v runner=%v", nodeID, events, runner.calls)
		}
		for _, name := range []string{"bin", "etc", "etc/agent", "var", "opt", "run", "log"} {
			if fs.Exists(Layout{}.Path(name)) {
				t.Fatalf("NodeID %q created layout path %q before validation", nodeID, name)
			}
		}
	}
}

func TestBootstrapper_InitNode_StateOrderAndExactPaths(t *testing.T) {
	b, fs, _ := newTestBootstrapper(t)
	src := "/tmp/agent-src"
	writeBinary(t, fs, src, "agent-bytes")
	root := filepath.Join(t.TempDir(), "node-root")
	events := []string{}
	wireFakeState(&b, &events, nil)

	res := b.InitNode(InitNodeConfig{
		NodeID:      "node- exact/id",
		AgentBinary: src,
		Root:        root,
	})
	if res.IsErr() {
		t.Fatalf("InitNode() error = %v", res.Err())
	}
	wantEvents := []string{"open:" + filepath.Join(root, "var/lib/xui/state.db"), "migrate", "repo", "get:node.id", "set:node.id=node- exact/id", "close"}
	if !reflect.DeepEqual(events, wantEvents) {
		t.Fatalf("state events = %#v, want %#v", events, wantEvents)
	}
	got := res.Value()
	if got.NodeID != "node- exact/id" {
		t.Errorf("InitResult.NodeID = %q, want exact bytes", got.NodeID)
	}
	if got.StateDBPath != filepath.Join(root, "var/lib/xui/state.db") {
		t.Errorf("InitResult.StateDBPath = %q, want explicit Layout-derived path", got.StateDBPath)
	}
	if !reflect.DeepEqual(got.Steps, []string{"detect", "dirs", "state", "agent", "units"}) {
		t.Errorf("InitResult.Steps = %#v", got.Steps)
	}
}

func TestBootstrapper_InitNode_ExplicitStatePathIsNotRewritten(t *testing.T) {
	b, fs, _ := newTestBootstrapper(t)
	src := "/tmp/agent-src"
	writeBinary(t, fs, src, "agent-bytes")
	events := []string{}
	wireFakeState(&b, &events, nil)
	explicit := filepath.Join(t.TempDir(), "custom-state.db")

	res := b.InitNode(InitNodeConfig{
		NodeID:      "node-explicit",
		AgentBinary: src,
		StateDBPath: explicit,
		Root:        filepath.Join(t.TempDir(), "root"),
		DryRun:      true,
	})
	if res.IsErr() {
		t.Fatalf("InitNode() error = %v", res.Err())
	}
	if res.Value().StateDBPath != explicit {
		t.Fatalf("StateDBPath = %q, want exact override %q", res.Value().StateDBPath, explicit)
	}
	if len(events) == 0 || events[0] != "open:"+explicit {
		t.Fatalf("state open events = %#v, want exact override first", events)
	}
}

func TestBootstrapper_InitNode_StateHandleClosesOnceOnEveryStateExit(t *testing.T) {
	cases := []struct {
		name       string
		phase      string
		wantAgent  bool
		wantUnits  bool
		wantClose  int
		closeError bool
	}{
		{name: "migration", phase: "migrate", wantClose: 1},
		{name: "repository", phase: "repo", wantClose: 1},
		{name: "get", phase: "get", wantClose: 1},
		{name: "set", phase: "set", wantClose: 1},
		{name: "close", phase: "close", wantClose: 1, closeError: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b, fs, runner := newTestBootstrapper(t)
			src := "/tmp/agent-src"
			writeBinary(t, fs, src, "agent-bytes")
			events := []string{}
			handle, meta := wireFakeState(&b, &events, nil)
			if tc.phase == "migrate" {
				b.migrateStateDB = func(nodeStateHandle) error {
					events = append(events, "migrate")
					return errors.New("migration failed")
				}
			}
			if tc.phase == "repo" {
				b.newMetaRepository = func(nodeStateHandle) nodeMetaRepository {
					events = append(events, "repo")
					return nil
				}
			}
			if tc.phase == "get" {
				meta.getErr = errors.New("meta read failed")
			}
			if tc.phase == "set" {
				meta.setErr = errors.New("meta write failed")
			}
			if tc.closeError {
				handle.closeErr = errors.New("close failed")
			}

			res := b.InitNode(InitNodeConfig{NodeID: "node-1", AgentBinary: src})
			if res.IsOk() {
				t.Fatal("InitNode() succeeded, want state failure")
			}
			if !errors.Is(res.Err(), derrors.New(codeStateFailed, "")) {
				t.Fatalf("error = %v, want state failure cause", res.Err())
			}
			if handle.closeCalls != tc.wantClose {
				t.Fatalf("close calls = %d, want %d (events=%v)", handle.closeCalls, tc.wantClose, events)
			}
			if runner.callsContaining("daemon-reload") {
				t.Fatal("units ran after state failure")
			}
			if fs.Exists(b.Layout.AgentBinaryPath()) {
				t.Fatal("agent installed after state failure")
			}
		})
	}
}

func TestBootstrapper_InitNode_SameIDReplayAndDifferentIDConflict(t *testing.T) {
	b, fs, _ := newTestBootstrapper(t)
	src := "/tmp/agent-src"
	writeBinary(t, fs, src, "agent-bytes")
	events := []string{}
	_, meta := wireFakeState(&b, &events, map[string]string{"node.id": "node-1"})

	same := b.InitNode(InitNodeConfig{NodeID: "node-1", AgentBinary: src})
	if same.IsErr() {
		t.Fatalf("same ID replay error = %v", same.Err())
	}
	if !meta.hasExact("node.id", "node-1") {
		t.Fatalf("same ID replay changed stored identity: %#v", meta.values)
	}

	events = nil
	different := b.InitNode(InitNodeConfig{NodeID: "node-2", AgentBinary: src})
	if different.IsOk() {
		t.Fatal("different ID replay succeeded, want identity conflict")
	}
	if !errors.Is(different.Err(), derrors.New(codeIdentityConflict, "")) {
		t.Fatalf("different ID error = %v, want identity conflict", different.Err())
	}
	if meta.values["node.id"] != "node-1" {
		t.Fatalf("different ID replay overwrote identity: %#v", meta.values)
	}
	if strings.Contains(strings.Join(events, "\n"), "set:node.id=node-2") {
		t.Fatalf("different ID replay attempted overwrite: %v", events)
	}
}

type stateTestHandle struct {
	events     *[]string
	closeErr   error
	closeCalls int
}

func (h *stateTestHandle) Close() error {
	h.closeCalls++
	*h.events = append(*h.events, "close")
	return h.closeErr
}

type stateTestMeta struct {
	events  *[]string
	values  map[string]string
	getErr  error
	setErr  error
	getCall []string
}

func (m *stateTestMeta) GetMeta(key string) (string, error) {
	if m.events != nil {
		*m.events = append(*m.events, "get:"+key)
	}
	m.getCall = append(m.getCall, key)
	if m.getErr != nil {
		return "", m.getErr
	}
	value, ok := m.values[key]
	if !ok {
		return "", derrors.NotFound("missing", "test.meta", "key", key)
	}
	return value, nil
}

func (m *stateTestMeta) SetMeta(key, value string) error {
	if m.events != nil {
		*m.events = append(*m.events, "set:"+key+"="+value)
	}
	if m.setErr != nil {
		return m.setErr
	}
	m.values[key] = value
	return nil
}

func (m *stateTestMeta) hasExact(key, value string) bool { return m.values[key] == value }

func wireFakeState(b *Bootstrapper, events *[]string, initial map[string]string) (*stateTestHandle, *stateTestMeta) {
	if initial == nil {
		initial = map[string]string{}
	}
	handle := &stateTestHandle{events: events}
	meta := &stateTestMeta{events: events, values: initial}
	b.openStateDB = func(path string) (nodeStateHandle, error) {
		*events = append(*events, "open:"+path)
		return handle, nil
	}
	b.migrateStateDB = func(nodeStateHandle) error {
		*events = append(*events, "migrate")
		return nil
	}
	b.newMetaRepository = func(nodeStateHandle) nodeMetaRepository {
		*events = append(*events, "repo")
		return meta
	}
	return handle, meta
}
func TestInitNode_UsesStateProviderIdentityVocabulary(t *testing.T) {
	if core.NodeIDMetaKey != "node.id" {
		t.Fatalf("core.NodeIDMetaKey = %q, want exact node.id", core.NodeIDMetaKey)
	}
}

func TestBootstrapper_InitNode_ProductionStatePersistsAndPM08Validates(t *testing.T) {
	root := t.TempDir()
	cfg := InitNodeConfig{
		NodeID:      "production-node-1",
		AgentBinary: "/bin/true",
		Root:        root,
		DryRun:      true,
	}

	first := NewBootstrapper().InitNode(cfg)
	if first.IsErr() {
		t.Fatalf("first production InitNode() error = %v", first.Err())
	}
	statePath := filepath.Join(root, "var/lib/xui/state.db")
	if first.Value().StateDBPath != statePath {
		t.Fatalf("first StateDBPath = %q, want %q", first.Value().StateDBPath, statePath)
	}

	assertProductionNodeIdentity(t, statePath, "production-node-1")

	replay := NewBootstrapper().InitNode(cfg)
	if replay.IsErr() {
		t.Fatalf("same-ID production replay error = %v", replay.Err())
	}
	assertProductionNodeIdentity(t, statePath, "production-node-1")

	different := NewBootstrapper().InitNode(InitNodeConfig{
		NodeID:      "production-node-2",
		AgentBinary: "/bin/true",
		Root:        root,
		DryRun:      true,
	})
	if different.IsOk() {
		t.Fatal("different-ID production replay succeeded")
	}
	if !errors.Is(different.Err(), derrors.New(codeIdentityConflict, "")) {
		t.Fatalf("different-ID production error = %v, want identity conflict", different.Err())
	}
	assertProductionNodeIdentity(t, statePath, "production-node-1")
}

func assertProductionNodeIdentity(t *testing.T, path, want string) {
	t.Helper()
	db, err := core.OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB(%q): %v", path, err)
	}
	repo := core.NewMetaRepository(db)
	got, err := repo.GetMeta(core.NodeIDMetaKey)
	if err != nil {
		_ = db.Close()
		t.Fatalf("GetMeta(%q): %v", core.NodeIDMetaKey, err)
	}
	if got != want {
		_ = db.Close()
		t.Fatalf("node.id = %q, want %q", got, want)
	}
	var rowCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_meta`).Scan(&rowCount); err != nil {
		_ = db.Close()
		t.Fatalf("count node_meta: %v", err)
	}
	if rowCount != 1 {
		_ = db.Close()
		t.Fatalf("node_meta row count = %d, want one exact default meta row", rowCount)
	}
	if err := deploy.NewBundleTargetValidator(repo).ValidateBundleTarget(bundle.Manifest{
		SchemaVersion: bundle.SchemaVersionV1,
		NodeID:        want,
		Slot:          bundle.SlotA,
	}); err != nil {
		_ = db.Close()
		t.Fatalf("PM08 BundleTargetValidator exact match error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close state database: %v", err)
	}
}

func TestBootstrapper_InitNode_FailForwardAgentAndUnitsRetryWithSameID(t *testing.T) {
	t.Run("agent failure", func(t *testing.T) {
		root := t.TempDir()
		cfg := InitNodeConfig{NodeID: "retry-agent", AgentBinary: filepath.Join(root, "missing-agent"), Root: root, DryRun: true}
		failed := NewBootstrapper().InitNode(cfg)
		if failed.IsOk() {
			t.Fatal("missing agent InitNode() succeeded")
		}
		assertProductionNodeIdentity(t, filepath.Join(root, "var/lib/xui/state.db"), "retry-agent")

		retry := cfg
		retry.AgentBinary = "/bin/true"
		if res := NewBootstrapper().InitNode(retry); res.IsErr() {
			t.Fatalf("same-ID agent retry error = %v", res.Err())
		}
		assertProductionNodeIdentity(t, filepath.Join(root, "var/lib/xui/state.db"), "retry-agent")
	})

	t.Run("unit failure", func(t *testing.T) {
		root := t.TempDir()
		runner := newFakeRunner()
		runner.outputs["uname -r"] = "6.1.0\n"
		runner.outputs["uname -m"] = "x86_64\n"
		runner.errs["systemctl daemon-reload"] = errors.New("daemon reload unavailable")
		b := NewBootstrapper()
		b.runner = runner
		b.version = &fakeVersionReader{version: "test"}
		cfg := InitNodeConfig{NodeID: "retry-units", AgentBinary: "/bin/true", Root: root}
		failed := b.InitNode(cfg)
		if failed.IsOk() {
			t.Fatal("daemon-reload failure InitNode() succeeded")
		}
		if !errors.Is(failed.Err(), derrors.New(codeDaemonReloadFailed, "")) {
			t.Fatalf("unit failure = %v, want daemon-reload cause", failed.Err())
		}
		assertProductionNodeIdentity(t, filepath.Join(root, "var/lib/xui/state.db"), "retry-units")

		cfg.DryRun = true
		if retry := b.InitNode(cfg); retry.IsErr() {
			t.Fatalf("same-ID unit retry error = %v", retry.Err())
		}
		assertProductionNodeIdentity(t, filepath.Join(root, "var/lib/xui/state.db"), "retry-units")
	})
}

func TestBootstrapper_InitNode_FailForwardMigrationAndMetaRetryWithSameID(t *testing.T) {
	for _, tc := range []struct {
		name string
		fail func(*Bootstrapper)
	}{
		{
			name: "migration",
			fail: func(b *Bootstrapper) {
				b.migrateStateDB = func(nodeStateHandle) error { return errors.New("injected migration failure") }
			},
		},
		{
			name: "meta read",
			fail: func(b *Bootstrapper) {
				b.newMetaRepository = func(nodeStateHandle) nodeMetaRepository {
					return &stateTestMeta{values: map[string]string{}, getErr: errors.New("injected meta read failure")}
				}
			},
		},
		{
			name: "meta write",
			fail: func(b *Bootstrapper) {
				b.newMetaRepository = func(nodeStateHandle) nodeMetaRepository {
					return &stateTestMeta{values: map[string]string{}, setErr: errors.New("injected meta write failure")}
				}
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			cfg := InitNodeConfig{NodeID: "retry-" + tc.name, AgentBinary: "/bin/true", Root: root, DryRun: true}
			b := NewBootstrapper()
			tc.fail(&b)
			failed := b.InitNode(cfg)
			if failed.IsOk() {
				t.Fatal("injected state failure InitNode() succeeded")
			}
			if !errors.Is(failed.Err(), derrors.New(codeStateFailed, "")) {
				t.Fatalf("state failure = %v, want state failure", failed.Err())
			}
			statePath := filepath.Join(root, "var/lib/xui/state.db")
			db, err := core.OpenStateDB(statePath)
			if err != nil {
				t.Fatalf("state database was not preserved after %s failure: %v", tc.name, err)
			}
			if err := db.Close(); err != nil {
				t.Fatalf("close inspection database after %s failure: %v", tc.name, err)
			}

			if retry := NewBootstrapper().InitNode(cfg); retry.IsErr() {
				t.Fatalf("same-ID %s retry error = %v", tc.name, retry.Err())
			}
			assertProductionNodeIdentity(t, statePath, cfg.NodeID)
		})
	}
}
