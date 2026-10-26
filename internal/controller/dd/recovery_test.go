package dd

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/backup"
	"github.com/wcyws/xui/internal/controller/bootstrap"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/tasks"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/node/events"
	"github.com/wcyws/xui/internal/node/install"
	nodecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/slots"
	"github.com/wcyws/xui/internal/node/xray"
	clientmigrations "github.com/wcyws/xui/migrations/controller/clients"
	nodemigrations "github.com/wcyws/xui/migrations/controller/nodes"
	taskmigrations "github.com/wcyws/xui/migrations/controller/tasks"
	trafficmigrations "github.com/wcyws/xui/migrations/controller/traffic"
)

const ddPreCLICoreFixture = "DD pre-CLI synthetic Core fixture; never executed\n"

func ddPreCLIDirectory(t *testing.T) string {
	t.Helper()
	if base := os.Getenv("XUI_DD_PRECLI_PROOF_DIRECTORY"); base != "" {
		dir, err := os.MkdirTemp(base, "fixture-")
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("private isolated fixture: %s", dir)
		return dir
	}
	return t.TempDir()
}

type ddPreCLIRelease struct{ value bootstrap.Release }

func (r *ddPreCLIRelease) Resolve(context.Context, string) (bootstrap.Release, error) {
	return r.value, nil
}

// This fixture uses the real SQLite repositories, complete package validator,
// Task creator/Dispatcher and inline ExecutePlan. Only the Node's OS/SSH reply
// and immutable Core digest leaf are fixtures; no binary or shell is executed.
type ddPreCLIProof struct {
	t                              *testing.T
	db                             *sql.DB
	service                        *Service
	store                          *storetasks.Repository
	clients                        *storeclients.Repository
	policy                         *storetraffic.Repository
	node                           ddSavedNode
	release                        *ddPreCLIRelease
	remote                         *ddPreCLINode
	r                              *record
	originalRoot, originalPrevious contracttask.Task
	dispatcher                     *tasks.Dispatcher
	entered, proceed, finished     chan struct{}
	stopped                        bool
}

type ddPreCLINode struct {
	proof              *ddPreCLIProof
	root               string
	script             string
	bootAfterMarker    string
	runs, reads, other int
}

func (n *ddPreCLINode) CloseConnection(string) error { return nil }
func (n *ddPreCLINode) Download(context.Context, string, string, string) (sshtransport.TransferResult, error) {
	n.other++
	return sshtransport.TransferResult{}, errors.New("fixture forbids recovery/download transfer")
}
func (n *ddPreCLINode) Run(_ context.Context, nodeID, command string, stdin []byte) (sshtransport.CommandResult, error) {
	f := n.proof
	if nodeID != f.node.node.ID {
		f.t.Fatal("provider received a different Node")
	}
	if command == "/bin/sh -s" && strings.Contains(string(stdin), "XUI_DD_TARGET") {
		n.reads++
		system, target := f.r.Result.FinalSystem, f.r.Result.Target
		return sshtransport.CommandResult{Stdout: []byte(fmt.Sprintf("XUI_DD_TARGET\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", system.OSVersion, system.Architecture, system.Disk, target.DiskID, target.RootDevice, system.BootID, target.Firmware))}, nil
	}
	if command == "cat /var/lib/xui/dd-installation.json" {
		system := f.r.Result.FinalSystem
		raw, _ := json.Marshal(installationMarker{InstallationID: f.r.InstallationID, NodeID: nodeID, OSVersion: system.OSVersion, Architecture: system.Architecture, Disk: system.Disk, InstallerCommit: InstallerCommit})
		if n.bootAfterMarker != "" {
			system.BootID = n.bootAfterMarker
		}
		return sshtransport.CommandResult{Stdout: raw}, nil
	}
	if command == "/bin/sh -s" && strings.Contains(string(stdin), "phase=download") {
		n.runs++
		n.script = string(stdin)
		if n.runs != 1 {
			f.t.Fatal("Bootstrap provider called twice")
		}
		parts := strings.Split(string(stdin), "<<'XUI_FROZEN_INPUT'\n")
		if len(parts) != 3 {
			f.t.Fatal("not the production two-architecture Bootstrap script")
		}
		var input struct {
			TaskID  string `json:"task_id"`
			RetryOf string `json:"retry_of"`
			PlanID  string `json:"plan_id"`
			NodeID  string `json:"node_id"`
		}
		if err := json.Unmarshal([]byte(strings.Split(parts[1], "\nXUI_FROZEN_INPUT")[0]), &input); err != nil {
			f.t.Fatal(err)
		}
		if input.TaskID != f.r.RootTaskID || input.RetryOf != f.r.RootTaskID || input.PlanID != f.r.Initial.ID || input.NodeID != nodeID {
			f.t.Fatalf("installation owner/source changed: %+v", input)
		}
		persisted, err := f.service.readRecord(f.r.RootTaskID)
		if err != nil || persisted.BootstrapContinuation == nil || !persisted.BootstrapContinuation.Attempt.Attempted || persisted.BootstrapContinuation.Attempt.ID != persisted.LatestTaskID || persisted.BootstrapContinuation.PreviousTaskID != f.originalPrevious.ID || !reflect.DeepEqual(persisted.Bootstrap, f.r.Bootstrap) || !reflect.DeepEqual(persisted.Result.Attempts.Bootstrap, f.r.Result.Attempts.Bootstrap) {
			f.t.Fatalf("new attempt was not durable before Run, or old history changed: %v", err)
		}
		owner, err := install.BeginBootstrap(n.root, input.TaskID, input.RetryOf, input.NodeID, input.PlanID)
		if err != nil {
			f.t.Fatal(err)
		}
		if owner.TaskID != f.r.RootTaskID || owner.Started {
			f.t.Fatal("actual Node provider lost the original owner")
		}
		owner.Close()
		return sshtransport.CommandResult{Stdout: []byte(`{"outcome":`), Stderr: []byte("fixture lost transport\x00raw\n"), ExitCode: 0}, io.ErrUnexpectedEOF
	}
	n.other++
	return sshtransport.CommandResult{}, errors.New("fixture forbids OS prepare/reboot/freeze/install/import")
}

func ddPreCLIHash(raw []byte) string { sum := sha256.Sum256(raw); return hex.EncodeToString(sum[:]) }

func newDDExistingCoreProof(t *testing.T) *ddPreCLIProof {
	t.Helper()
	f := newDDPreCLIProof(t)
	ctx := context.Background()
	plan := f.r.Management.Bootstrap
	previous := f.r.LatestTaskID
	when := time.Now().UTC()
	receipt := &bootstrap.Receipt{NodeID: plan.NodeID, Arch: "amd64", NodeRelease: plan.Release.Tag, CoreType: plan.Options.Core.Type, CoreVersion: plan.Options.Core.Version,
		Phase: "core-start", Outcome: "unknown", ErrorCode: "bootstrap.core-start_failed", AgentConfigSHA256: ddPreCLIHash(plan.AgentConfig), ObservedAt: when,
		CompletedActions: []string{"verified-assets", "installed-cli", "installed-core", "init-detect", "init-dirs", "init-state", "init-agent-config", "init-agent", "init-units", "core-checked"}}
	old := &bootstrap.Result{NodeID: plan.NodeID, NodeRelease: plan.Release.Tag, SourceCommit: plan.Release.Commit, MetadataCommit: plan.Release.MetadataCommit, ReleaseID: plan.Release.ID,
		PlanID: plan.ID, RetryRoot: f.r.RootTaskID, Outcome: "unknown", Phase: "unknown", ErrorCode: receipt.ErrorCode, Receipt: receipt}
	f.r.BootstrapContinuation = &BootstrapContinuation{PreviousTaskID: f.r.RootTaskID, Attempt: Step{ID: previous, Attempted: true, Outcome: "unknown", StartedAt: &when}, Result: old}
	f.r.Result.PreviousTaskID = f.r.RootTaskID
	if err := f.service.save(ctx, f.r, 60); err != nil {
		t.Fatal(err)
	}
	path, _ := f.service.recordPath(f.r.RootTaskID)
	rawDir := filepath.Join(filepath.Dir(path), "bootstrap-"+previous)
	if err := os.MkdirAll(rawDir, 0700); err != nil {
		t.Fatal(err)
	}
	stdout, _ := json.Marshal(receipt)
	stderr := []byte("process executable identity does not match configured binary\n")
	metadata, _ := json.Marshal(map[string]any{"root_task_id": f.r.RootTaskID, "task_id": previous, "node_id": plan.NodeID, "plan_id": plan.ID, "exit_code": 1,
		"stdout_sha256": ddPreCLIHash(stdout), "stderr_sha256": ddPreCLIHash(stderr), "stdout_bytes": len(stdout), "stderr_bytes": len(stderr)})
	for name, data := range map[string][]byte{"stdout": stdout, "stderr": stderr, "result.json": metadata} {
		if err := os.WriteFile(filepath.Join(rawDir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	f.originalPrevious, _ = f.store.Get(ctx, previous)
	return f
}

func TestDDExistingCoreResumeAdmitsConfirmationWithoutReplayingBootstrap(t *testing.T) {
	f := newDDExistingCoreProof(t)
	ctx := context.Background()
	previous := f.r.LatestTaskID
	before, err := f.store.Get(ctx, previous)
	if err != nil {
		t.Fatal(err)
	}
	next, err := f.service.ResumeDDTask(ctx, previous, ResumeOptions{Confirm: true})
	if err != nil {
		t.Fatalf("explicit original-owner Core confirmation was rejected: %v", err)
	}
	if next.ID == previous || f.remote.runs != 0 {
		t.Fatal("confirmation reused history or ran full Bootstrap during admission")
	}
	after, err := f.store.Get(ctx, previous)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("original unknown Task changed", err)
	}
}

func TestDDExistingCoreResumeRejectsIncompatibleHistory(t *testing.T) {
	for _, which := range []string{"owner", "agent-started", "restore-attempted", "raw-changed"} {
		t.Run(which, func(t *testing.T) {
			f := newDDExistingCoreProof(t)
			switch which {
			case "owner":
				f.r.BootstrapContinuation.Result.RetryRoot = "different-owner"
			case "agent-started":
				f.r.BootstrapContinuation.Result.Receipt.CompletedActions = append(f.r.BootstrapContinuation.Result.Receipt.CompletedActions, "agent-started")
			case "restore-attempted":
				f.r.Result.Attempts.Restore.Attempted = true
			case "raw-changed":
				path, _ := f.service.recordPath(f.r.RootTaskID)
				if err := os.WriteFile(filepath.Join(filepath.Dir(path), "bootstrap-"+f.r.LatestTaskID, "stderr"), []byte("changed original raw"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := f.service.save(context.Background(), f.r, 60); err != nil {
				t.Fatal(err)
			}
			if _, err := f.service.ResumeDDTask(context.Background(), f.r.LatestTaskID, ResumeOptions{Confirm: true}); err == nil || f.remote.runs != 0 {
				t.Fatal("incompatible original installation admitted")
			}
		})
	}
}

func TestDDExistingCoreReopenDoesNotExecutePersistedConfirmation(t *testing.T) {
	f := newDDExistingCoreProof(t)
	next, err := f.service.ResumeDDTask(context.Background(), f.r.LatestTaskID, ResumeOptions{Confirm: true})
	if err != nil {
		t.Fatal(err)
	}
	f.dispatcher.Shutdown()
	f.stopped = true
	reopened, err := NewService(f.db, f.node, nil, f.node, f.release, f.remote, f.service.management, f.service.recovery, tasks.NewTaskCreator(f.store), f.store, f.dispatcher)
	if err != nil {
		t.Fatal(err)
	}
	if err := reopened.RecoverInterrupted(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := reopened.HandleTask(context.Background(), next); err == nil || f.remote.runs != 0 || f.remote.other != 0 {
		t.Fatal("persisted confirmation recreated execution authority")
	}
}

type ddExistingCoreRun struct {
	*ddPreCLINode
	calls    int
	lostTail bool
	boot     string
}

func (n *ddExistingCoreRun) Run(ctx context.Context, id, command string, stdin []byte) (sshtransport.CommandResult, error) {
	if n.boot != "" && strings.Contains(string(stdin), "XUI_DD_TARGET") {
		out, err := n.ddPreCLINode.Run(ctx, id, command, stdin)
		out.Stdout = []byte(strings.Replace(string(out.Stdout), n.proof.r.Result.FinalSystem.BootID, n.boot, 1))
		return out, err
	}
	if !strings.Contains(string(stdin), "read_facts()") {
		return n.ddPreCLINode.Run(ctx, id, command, stdin)
	}
	f := n.proof
	n.calls++
	r, err := f.service.readRecord(f.r.RootTaskID)
	if err != nil || r.ManagementConfirmation == nil || !r.ManagementConfirmation.Attempt.Attempted || r.ManagementConfirmation.Attempt.ID != r.LatestTaskID || !reflect.DeepEqual(r.BootstrapContinuation, f.r.BootstrapContinuation) {
		f.t.Fatal("confirmation not durable before Run, or original unknown changed", err)
	}
	plan := f.r.Management.Bootstrap
	binary := "/opt/xui/cores/xray/26.9.9/xray"
	unit, _ := install.RenderXrayUnit(binary, "/etc/xui/core/config.json")
	agentUnit := install.RenderAgentUnit(install.AgentUnitSpec{User: "root", WantsCore: true})
	files := map[string]string{"/usr/local/bin/xnode": plan.Release.CLI["amd64"].SHA256, "/usr/local/bin/xnode-agent": plan.Release.Agent["amd64"].SHA256, binary: ddPreCLIHash([]byte(ddPreCLICoreFixture)), "/etc/xui/core/config.json": ddPreCLIHash(plan.CoreConfig), "/etc/xui/agent/config.json": ddPreCLIHash(plan.AgentConfig), "/etc/systemd/system/xray.service": ddPreCLIHash([]byte(unit.Content)), "/etc/systemd/system/xnode-agent.service": ddPreCLIHash([]byte(agentUnit.Content))}
	input, _ := json.Marshal(map[string]any{"node_release": plan.Release.Tag, "core": plan.Options.Core, "cli_sha256": files["/usr/local/bin/xnode"], "agent_sha256": files["/usr/local/bin/xnode-agent"], "core_archive_sha256": plan.CoreAssets["amd64"].SHA256, "core_config_sha256": files["/etc/xui/core/config.json"], "agent_config_sha256": files["/etc/xui/agent/config.json"]})
	facts, _ := json.Marshal(map[string]any{"owner": install.BootstrapOwnership{Input: input, TaskID: f.r.RootTaskID, NodeID: id, PlanID: plan.ID, Files: files, Started: true, StateInitialized: true}, "owner_sha256": strings.Repeat("c", 64), "os_boot_id": f.r.Result.FinalSystem.BootID, "core_boot_id": "2788:99", "arch": "amd64", "files": files})
	if n.calls == 1 {
		return sshtransport.CommandResult{Stdout: facts}, nil
	}
	if n.lostTail {
		return sshtransport.CommandResult{Stdout: []byte(`{"outcome":"unknown","phase":"health","completed_actions":["core-confirmed","services-enabled","agent-started"]}`), Stderr: []byte("fixture lost receipt after Agent started")}, io.ErrUnexpectedEOF
	}
	snapshot := fmt.Sprintf(`{"schema_version":"snapshot.xui/v1","traffic":{"value":{"node_id":%q,"source":"persisted_node_counters","node":{"inbound_total":0,"outbound_total":0,"cycle_usage":0}},"error":null},"running_config":{"value":null,"error":null},"xray":{"value":{"version":"26.9.9","runtime":{"pid":2788},"listeners":[{"address":"127.0.0.1","port":10085}]},"error":null}}`, id)
	wire, _ := json.Marshal(map[string]any{"outcome": "managed", "phase": "completed", "completed_actions": []string{"core-confirmed", "services-enabled", "agent-started", "fresh-health", "fresh-snapshot"}, "facts_sha256": ddPreCLIHash(facts), "health": map[string]any{"type": "response", "request_id": "new-health", "ok": true, "data": map[string]any{"db_healthy": true, "core_healthy": true, "core_type": "xray"}}, "snapshot": map[string]any{"type": "response", "request_id": "new-snapshot", "ok": true, "data": json.RawMessage(snapshot)}})
	return sshtransport.CommandResult{Stdout: wire}, nil
}

func TestDDExistingCoreResumeRejectsNewOSBootBeforeTail(t *testing.T) {
	f := newDDExistingCoreProof(t)
	remote := &ddExistingCoreRun{ddPreCLINode: f.remote, boot: "different-boot"}
	f.service.transport = remote
	_, result := runDDResumeProof(t, f)
	if result.ErrorCode != "dd.management_boot_changed" || remote.calls != 0 || f.remote.runs != 0 || result.ManagementConfirmation.Attempt.Attempted {
		t.Fatal("new boot reused old Agent execution history", result.ErrorCode)
	}
}

func TestDDExistingCoreResumeReachesOriginalRestoreAndKeepsHistory(t *testing.T) {
	for _, lost := range []bool{false, true} {
		t.Run(fmt.Sprint("tail-unknown=", lost), func(t *testing.T) {
			f := newDDExistingCoreProof(t)
			remote := &ddExistingCoreRun{ddPreCLINode: f.remote, lostTail: lost}
			f.service.transport = remote
			// Actual Restore provider, deliberately missing the central Node in this
			// isolated fixture. Its real lookup failure proves the caller reached it;
			// Node Restore itself and the real field result are not simulated success.
			tx := storecore.NewTransactor(f.db)
			f.service.recovery = backup.NewNodeRecoveryService(f.db, storenodes.NewRepository(f.db, tx), f.clients, nil, nil, traffic.NewClientEligibilityService(f.policy, storetraffic.NewContributionRepository(f.db)), nil, nil, nil)
			before, err := f.store.Get(context.Background(), f.r.LatestTaskID)
			if err != nil {
				t.Fatal(err)
			}
			originalRaw := map[string][]byte{}
			originalPath, _ := f.service.recordPath(f.r.RootTaskID)
			for _, name := range []string{"stdout", "stderr", "result.json"} {
				originalRaw[name], err = os.ReadFile(filepath.Join(filepath.Dir(originalPath), "bootstrap-"+f.r.LatestTaskID, name))
				if err != nil {
					t.Fatal(err)
				}
			}
			if err := f.service.RecoverInterrupted(context.Background()); err != nil || remote.calls != 0 {
				t.Fatal("reopen executed confirmation", err)
			}
			next, result := runDDResumeProof(t, f)
			c := result.ManagementConfirmation
			if remote.calls != 2 || f.remote.runs != 0 || c == nil || c.Result == nil || c.Result.Confirmation == nil {
				t.Fatal("real inline confirmation did not execute", remote.calls, result.ErrorCode)
			}
			if lost {
				if c.Attempt.Completed || c.Result.Outcome != "unknown" || result.Attempts.Restore.Attempted {
					t.Fatal("unknown Agent tail advanced Restore")
				}
				if _, err := f.service.ResumeDDTask(context.Background(), next.ID, ResumeOptions{Confirm: true}); err == nil || remote.calls != 2 {
					t.Fatal("unknown management tail replayed")
				}
			} else if !c.Attempt.Completed || c.Result.Outcome != "managed" || !result.Attempts.Restore.Attempted || result.ErrorCode != "dd.restore_not_complete" {
				t.Fatal("original Restore provider not reached", result.ErrorCode)
			}
			after, err := f.store.Get(context.Background(), f.r.LatestTaskID)
			if err != nil || !reflect.DeepEqual(before, after) {
				t.Fatal("old Task history changed", err)
			}
			persisted, err := f.service.readRecord(f.r.RootTaskID)
			if err != nil || !reflect.DeepEqual(persisted.Bootstrap, f.r.Bootstrap) || !reflect.DeepEqual(persisted.BootstrapContinuation, f.r.BootstrapContinuation) {
				t.Fatal("old attempt/receipt changed", err)
			}
			for name, want := range originalRaw {
				got, err := os.ReadFile(filepath.Join(filepath.Dir(originalPath), "bootstrap-"+f.r.LatestTaskID, name))
				if err != nil || !bytes.Equal(got, want) {
					t.Fatal("old Run raw changed", name, err)
				}
			}
			path, _ := f.service.recordPath(f.r.RootTaskID)
			for i := 1; i <= 2; i++ {
				for _, name := range []string{"stdout", "stderr", "result.json"} {
					if _, err := os.Stat(filepath.Join(filepath.Dir(path), "confirmation-"+next.ID, fmt.Sprintf("run-%d", i), name)); err != nil {
						t.Fatal("original Run bytes missing", err)
					}
				}
			}
			t.Log("real SQLite/Resume/pending/Dispatcher/inline confirmation and original Restore provider; SSH/OS are fixtures, no field Restore success claimed")
		})
	}
}

func newDDPreCLIProof(t *testing.T) *ddPreCLIProof {
	t.Helper()
	digest, _ := xray.TrustedCoreDigest("26.9.9", "amd64")
	if digest != ddPreCLIHash([]byte(ddPreCLICoreFixture)) {
		if os.Getenv("XUI_DD_PRECLI_SYNTHETIC_CORE") == "1" {
			t.Fatal("declared Core fixture overlay is missing or differs")
		}
		t.Skip("requires the explicit local synthetic Core digest overlay; no download or installed Core is used")
	}
	ctx := context.Background()
	f := &ddPreCLIProof{t: t, node: ddUnchangedTrust(), entered: make(chan struct{}), proceed: make(chan struct{}), finished: make(chan struct{})}
	var err error
	f.db, err = sql.Open("sqlite", filepath.Join(ddPreCLIDirectory(t), "controller.db"))
	if err != nil {
		t.Fatal(err)
	}
	f.db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if f.dispatcher != nil && !f.stopped {
			f.dispatcher.Shutdown()
		}
		f.db.Close()
	})
	definitions := append(taskmigrations.Definitions(), nodemigrations.Definitions()...)
	definitions = append(definitions, clientmigrations.Definitions()...)
	definitions = append(definitions, trafficmigrations.Definitions()...)
	if _, err := storecore.NewMigrator(f.db, definitions).Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`INSERT INTO nodes(id,alias,host,ssh_port,credential_id,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, f.node.node.ID, "fixture", f.node.node.Host, 22, f.node.node.CredentialID, "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	tx := storecore.NewTransactor(f.db)
	f.store, f.clients, f.policy = storetasks.NewRepository(f.db, tx), storeclients.NewRepository(f.db, tx), storetraffic.NewRepository(f.db)
	if _, err := f.clients.Create(ctx, clients.GlobalClient{ID: "fixture-client", Name: "fixture", Email: "fixture@invalid", VLESSUUID: "fixture-auth", HY2Auth: "fixture-hy2", XrayUserStatIdentity: "fixture-stat"}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.clients.UpsertBinding(ctx, clients.NodeClientBinding{NodeID: f.node.node.ID, ClientID: "fixture-client", InboundIDs: []string{"fixture-inbound"}, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.policy.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: "fixture-client", Enabled: false}); err != nil {
		t.Fatal(err)
	}
	cli, agent := []byte("synthetic CLI; never executed"), []byte("synthetic Agent; never executed")
	f.release = &ddPreCLIRelease{value: bootstrap.Release{Tag: "v0.1.5", Commit: strings.Repeat("c", 40), MetadataCommit: strings.Repeat("d", 40), ID: 7, CLI: map[string]bootstrap.Asset{}, Agent: map[string]bootstrap.Asset{}}}
	for _, arch := range []string{"amd64", "arm64"} {
		f.release.value.CLI[arch] = bootstrap.Asset{Name: "xnode-" + arch, URL: "https://fixture.invalid/xnode-" + arch, SHA256: ddPreCLIHash(cli), Size: int64(len(cli)), ID: 11}
		f.release.value.Agent[arch] = bootstrap.Asset{Name: "xnode-agent-" + arch, URL: "https://fixture.invalid/xnode-agent-" + arch, SHA256: ddPreCLIHash(agent), Size: int64(len(agent)), ID: 12}
	}
	options := Options{OSVersion: "13", TargetDisk: "/dev/vda", Confirm: true, Bootstrap: bootstrap.Options{NodeRelease: "v0.1.5", Core: bootstrap.CoreOptions{Type: "xray", Version: "26.9.9", APIAddress: "127.0.0.1:10085"}}}
	initial, err := bootstrap.BuildReinstallPlan(ctx, f.node.node.ID, options.Bootstrap, f.release)
	if err != nil {
		t.Fatal(err)
	}
	packagePath := ddPreCLIPackage(t, f.node.node.ID, initial, cli, agent)
	management, err := BuildManagementPlan(ctx, f.node.node.ID, options.Bootstrap, packagePath, ddPreCLIDirectory(t), f.release)
	if err != nil {
		t.Fatal(err)
	}
	root, previous, installation := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("e", 32)
	started := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	completed := Step{ID: root, Attempted: true, Completed: true, Outcome: "complete", StartedAt: &started, CompletedAt: &started}
	oldBootstrap := &bootstrap.Result{NodeID: f.node.node.ID, NodeRelease: initial.Release.Tag, SourceCommit: initial.Release.Commit, MetadataCommit: initial.Release.MetadataCommit, ReleaseID: initial.Release.ID, PlanID: initial.ID, Outcome: "failed", Phase: "download", ErrorCode: "download_failed", Receipt: &bootstrap.Receipt{Outcome: "failed", Phase: "download", ErrorCode: "download_failed"}}
	f.r = &record{RootTaskID: root, LatestTaskID: previous, InstallationID: installation, Initial: initial, Management: &management, FinalPath: packagePath, Trust: f.node.trust, Bootstrap: oldBootstrap,
		Result: Result{RootTaskID: root, NodeID: f.node.node.ID, InstallationID: installation, Options: options, Outcome: "unknown", Phase: "bootstrap", Bootstrap: publicBootstrap(oldBootstrap), Management: ManagementSummary{PlanID: initial.ID},
			Target:      Target{NodeID: f.node.node.ID, Endpoint: f.node.trust.Endpoint, CredentialID: f.node.node.CredentialID, OSVersion: "12", Architecture: "amd64", Disk: "/dev/vda", DiskID: "fixture-disk", RootDevice: "/dev/vda1", BootID: "old-boot", Firmware: "BIOS"},
			Attempts:    Attempts{Capture: completed, Freeze: completed, Prepare: completed, Reboot: completed, Bootstrap: Step{ID: root, Attempted: true, Outcome: "failed", StartedAt: &started}, Restore: Step{ID: previous}},
			FinalSystem: &FinalSystem{InstallationID: installation, NodeID: f.node.node.ID, OSVersion: "13", Architecture: "amd64", Disk: "/dev/vda", BootID: "final-boot", InstallerCommit: InstallerCommit}}}
	registry := tasks.NewHandlerRegistry()
	f.dispatcher = tasks.NewDispatcher(tasks.NewTaskRunner(f.store, registry))
	f.remote = &ddPreCLINode{proof: f, root: ddPreCLIDirectory(t)}
	if err := os.Mkdir(filepath.Join(f.remote.root, "run"), 0700); err != nil {
		t.Fatal(err)
	}
	recovery := backup.NewNodeRecoveryService(f.db, nil, f.clients, nil, nil, traffic.NewClientEligibilityService(f.policy, storetraffic.NewContributionRepository(f.db)), nil, nil, nil)
	f.service, err = NewService(f.db, f.node, nil, f.node, f.release, f.remote, bootstrap.NewService(f.node, f.release, f.remote, nil, nil, nil), recovery, tasks.NewTaskCreator(f.store), f.store, f.dispatcher)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.RegisterHandler(TaskKind, func(ctx context.Context, task contracttask.Task) error {
		defer close(f.finished)
		close(f.entered)
		select {
		case <-f.proceed:
			return f.service.HandleTask(ctx, task)
		case <-ctx.Done():
			return ctx.Err()
		}
	}); err != nil {
		t.Fatal(err)
	}
	f.dispatcher.Start(ctx)
	original := Result{RootTaskID: root, NodeID: f.node.node.ID, InstallationID: installation, Options: options, Target: f.r.Result.Target, Management: f.r.Result.Management, Phase: "wait-system", Outcome: "unknown", Attempts: Attempts{Prepare: completed, Reboot: completed}}
	for _, item := range []struct {
		id     string
		result Result
	}{{root, original}, {previous, f.r.Result}} {
		raw, _ := json.Marshal(item.result)
		if _, err := f.store.Create(ctx, contracttask.Task{ID: item.id, Kind: TaskKind, NodeID: &f.node.node.ID, Payload: raw, Status: contracttask.StatusQueued}); err != nil {
			t.Fatal(err)
		}
		if _, err := f.store.UpdateStatus(ctx, item.id, contracttask.StatusFailed, item.result.Phase, 40); err != nil {
			t.Fatal(err)
		}
	}
	f.originalRoot, _ = f.store.Get(ctx, root)
	f.originalPrevious, _ = f.store.Get(ctx, previous)
	path, _ := f.service.recordPath(root)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := events.WriteJSON(path, f.r); err != nil {
		t.Fatal(err)
	}
	return f
}

func ddPreCLIPackage(t *testing.T, nodeID string, plan bootstrap.Plan, cli, agent []byte) string {
	t.Helper()
	ctx := context.Background()
	dir := ddPreCLIDirectory(t)
	core := xray.ConfiguredCore{Binary: "/opt/xui/cores/xray/26.9.9/xray", ConfigPath: "/etc/xui/core/config.json"}
	config := json.RawMessage(`{"inbounds":[{"tag":"fixture-in","protocol":"vless","settings":{"clients":[{"id":"fixture-auth","email":"fixture-stat"}]}}],"outbounds":[{"tag":"direct","protocol":"freedom"}]}`)
	zero := int64(0)
	policy, err := json.Marshal(trafficpolicy.TrafficPolicyDocument{NodeUsageMode: trafficpolicy.NodeUsageModeMaxInOut, ClientIdentities: []trafficpolicy.ClientTrafficIdentity{{ClientID: "fixture-client", XrayUserStatIdentity: "fixture-stat"}}, InboundIdentities: []trafficpolicy.TaggedTrafficIdentity{{ObjectID: "fixture-inbound", XrayTag: "fixture-in"}}, NodeQuotaBytes: &zero, ClientEligibilities: []trafficpolicy.ClientEligibility{{ClientID: "fixture-client", Eligible: true}}, InboundMemberships: []trafficpolicy.InboundMembership{{InboundID: "fixture-inbound", Protocol: "vless", ClientIDs: []string{"fixture-client"}}}})
	if err != nil {
		t.Fatal(err)
	}
	source := deploy.CurrentBundleConfig{NodeID: nodeID, RevisionID: "fixture-revision", CoreType: "xray", CoreVersion: "26.9.9", Core: core, CompleteConfig: config, TrafficPolicyJSON: policy}
	b := bundle.NewBundle(bundle.Manifest{SchemaVersion: bundle.SchemaVersionV2, NodeID: nodeID, RevisionID: source.RevisionID, CoreType: "xray", CoreVersion: "26.9.9"})
	if err := b.AddComponent(bundle.ComponentDescriptor{Name: "core", Kind: bundle.KindCoreConfig, JSON: config}); err != nil {
		t.Fatal(err)
	}
	if err := b.AddComponent(bundle.ComponentDescriptor{Name: "policy", Kind: bundle.KindTrafficPolicy, JSON: policy}); err != nil {
		t.Fatal(err)
	}
	bundleRaw, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dir, "node.db")
	db, err := nodecore.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := nodecore.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	if err := nodecore.NewMetaRepository(db).SetMeta(nodecore.NodeIDMetaKey, nodeID); err != nil {
		t.Fatal(err)
	}
	if err := slots.NewRunningConfigRepo(db).Upsert(slots.RunningConfigState{RequestedRevisionID: source.RevisionID, RunningRevisionID: source.RevisionID, CoreType: "xray", CoreVersion: "26.9.9", BinaryPath: core.Binary, ConfigPath: core.ConfigPath, RuntimeState: bundle.RuntimeStateApplied, Status: bundle.StatusSucceeded}); err != nil {
		t.Fatal(err)
	}
	schema, err := nodecore.ReadNodeSchema(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	dbRaw, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	unit, err := install.RenderXrayUnit(core.Binary, core.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	agentUnit := install.RenderAgentUnit(install.AgentUnitSpec{User: "root", WantsCore: true})
	layout := events.RuntimeLayout{StateDBPath: "/var/lib/xui/state.db", AgentConfigPath: "/etc/xui/agent/config.json", APIAddress: "127.0.0.1:10085", Core: core, CLIBinary: "/usr/local/bin/xnode", AgentBinary: "/usr/local/bin/xnode-agent", ServiceFiles: []string{"/etc/systemd/system/xray.service", "/etc/systemd/system/xnode-agent.service"}}
	members, err := events.PackageMembers(source)
	if err != nil {
		t.Fatal(err)
	}
	services, err := events.PackageServices(source)
	if err != nil {
		t.Fatal(err)
	}
	stamp := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	pack := &events.RuntimePackage{Directory: dir, Database: dbPath, Manifest: events.RuntimeManifest{Format: events.NodePackageFormat, NodeID: nodeID, Architecture: "amd64", CreatedAt: stamp, CutAt: stamp, CoreStoppedAt: stamp, AgentVersion: "xnode-agent v0.1.5", CLIVersion: "xnode v0.1.5", CoreVersion: "26.9.9", RevisionID: source.RevisionID, Layout: layout, Schema: schema, Members: members, Services: services, ContainsSensitiveData: true}}
	files := []struct {
		path, purpose string
		raw           []byte
		mode          uint32
	}{
		{layout.StateDBPath, "database", dbRaw, 0600}, {layout.AgentConfigPath, "agent-config", plan.AgentConfig, 0600}, {core.ConfigPath, "config", config, 0600},
		{layout.StateDBPath + ".bundles/" + hex.EncodeToString([]byte(source.RevisionID)) + ".json", "source", bundleRaw, 0600},
		{layout.CLIBinary, "dependency", cli, 0755}, {layout.AgentBinary, "dependency", agent, 0755}, {core.Binary, "dependency", []byte(ddPreCLICoreFixture), 0755},
		{layout.ServiceFiles[0], "dependency", []byte(unit.Content), 0644}, {layout.ServiceFiles[1], "dependency", []byte(agentUnit.Content), 0644},
	}
	for i, file := range files {
		name := fmt.Sprintf("files/%06d", i)
		if i == 0 {
			name = "node.db"
		}
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), file.raw, 0600); err != nil {
			t.Fatal(err)
		}
		pack.Manifest.Entries = append(pack.Manifest.Entries, events.PackageEntry{Name: name, Path: file.path, Purpose: file.purpose, SHA256: ddPreCLIHash(file.raw), Size: int64(len(file.raw)), Mode: file.mode})
	}
	result, err := events.WriteRuntimePackage(ctx, pack)
	if err != nil {
		t.Fatal(err)
	}
	return result.Path
}

func (f *ddPreCLIProof) assertHistory() {
	f.t.Helper()
	for _, expected := range []contracttask.Task{f.originalRoot, f.originalPrevious} {
		actual, err := f.store.Get(context.Background(), expected.ID)
		if err != nil || !reflect.DeepEqual(actual, expected) {
			f.t.Fatalf("all-nine-field original Task changed: %s %v", expected.ID, err)
		}
	}
	persisted, err := f.service.readRecord(f.r.RootTaskID)
	if err != nil || !reflect.DeepEqual(persisted.Bootstrap, f.r.Bootstrap) || !reflect.DeepEqual(persisted.Result.Attempts.Bootstrap, f.r.Result.Attempts.Bootstrap) {
		f.t.Fatalf("old failed receipt/attempt changed: %v", err)
	}
	decision, err := traffic.NewClientEligibilityService(f.policy, storetraffic.NewContributionRepository(f.db)).GetClientEligibility(context.Background(), "fixture-client", time.Now())
	if err != nil || decision.Eligible || f.remote.other != 0 {
		f.t.Fatal("current B was filtered/changed or another Node operation ran")
	}
}

func TestDDPreCLIResumeConsumesOnceAndKeepsUnknownHistory(t *testing.T) {
	f := newDDPreCLIProof(t)
	ctx := context.Background()
	beforeBindings, _ := f.clients.ListBindingsByNode(ctx, f.node.node.ID)
	beforeB, _ := f.policy.GetClientPolicy(ctx, "fixture-client")
	if _, err := f.service.ResumeDDTask(ctx, f.originalPrevious.ID, ResumeOptions{}); err == nil {
		t.Fatal("missing fresh confirmation accepted")
	}
	if err := f.service.RecoverInterrupted(ctx); err != nil {
		t.Fatal(err)
	}
	if f.remote.runs != 0 {
		t.Fatal("GET/startup executed Bootstrap without a request")
	}
	next, err := f.service.ResumeDDTask(ctx, f.originalPrevious.ID, ResumeOptions{Confirm: true})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-f.entered:
	case <-time.After(3 * time.Second):
		t.Fatal("real Dispatcher did not dispatch resumed Task")
	}
	if next.ID == f.r.RootTaskID || next.ID == f.originalPrevious.ID || next.Kind != TaskKind {
		t.Fatal("new DD Task association differs")
	}
	admitted, ok := f.service.pending.Load(next.ID)
	if !ok || !admitted.(admission).bootstrapContinuation || admitted.(admission).plan.BootstrapContinuation.Attempt.Attempted {
		t.Fatal("explicit request did not create a fresh pending admission")
	}
	f.assertHistory()
	close(f.proceed)
	select {
	case <-f.finished:
	case <-time.After(3 * time.Second):
		t.Fatal("handler did not naturally finish")
	}
	f.dispatcher.Shutdown()
	f.stopped = true
	if _, ok := f.service.pending.Load(next.ID); ok {
		t.Fatal("handler did not consume pending")
	}
	actual, err := f.store.Get(ctx, next.ID)
	if err != nil {
		t.Fatal(err)
	}
	var result Result
	if err := json.Unmarshal(actual.Payload, &result); err != nil {
		t.Fatal(err)
	}
	if actual.Status != contracttask.StatusFailed || result.BootstrapContinuation == nil || result.BootstrapContinuation.Result == nil || result.BootstrapContinuation.Result.Outcome != "unknown" || !result.BootstrapContinuation.Attempt.Attempted || result.BootstrapContinuation.Attempt.Completed || f.remote.runs != 1 {
		t.Fatalf("new unknown attempt was not preserved: error=%s continuation=%+v", result.ErrorCode, result.BootstrapContinuation)
	}
	if _, err := f.service.ResumeDDTask(ctx, next.ID, ResumeOptions{Confirm: true}); err == nil {
		t.Fatal("unknown new attempt fell back to old failed download")
	}
	if _, err := f.service.ResumeDDTask(ctx, f.originalPrevious.ID, ResumeOptions{Confirm: true}); err == nil {
		t.Fatal("old latest Task was selected again")
	}
	f.assertHistory()
	afterBindings, _ := f.clients.ListBindingsByNode(ctx, f.node.node.ID)
	afterB, _ := f.policy.GetClientPolicy(ctx, "fixture-client")
	if !reflect.DeepEqual(beforeBindings, afterBindings) || !reflect.DeepEqual(beforeB, afterB) {
		t.Fatal("complete current member bindings/B changed")
	}
	path, _ := f.service.recordPath(f.r.RootTaskID)
	directory := filepath.Join(filepath.Dir(path), "bootstrap-"+next.ID)
	stdout, err := os.ReadFile(filepath.Join(directory, "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := os.ReadFile(filepath.Join(directory, "stderr"))
	if err != nil {
		t.Fatal(err)
	}
	var metadata struct {
		ExitCode       *int   `json:"exit_code"`
		ReportedExit   int    `json:"reported_exit_code"`
		TransportError string `json:"transport_error"`
	}
	rawMetadata, err := os.ReadFile(filepath.Join(directory, "result.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(rawMetadata, &metadata); err != nil {
		t.Fatal(err)
	}
	if string(stdout) != `{"outcome":` || string(stderr) != "fixture lost transport\x00raw\n" || metadata.ExitCode != nil || metadata.ReportedExit != 0 || metadata.TransportError != io.ErrUnexpectedEOF.Error() || strings.Contains(string(actual.Payload), "fixture lost transport") {
		t.Fatal("original Run bytes/unknown exit were lost or exposed in public Task")
	}
	for _, name := range []string{"stdout", "stderr", "result.json"} {
		info, _ := os.Stat(filepath.Join(directory, name))
		if info.Mode().Perm() != 0600 {
			t.Fatal("raw evidence is not private")
		}
	}
	info, _ := os.Stat(directory)
	if info.Mode().Perm() != 0700 {
		t.Fatal("raw evidence directory is not private")
	}
	t.Log("real Resume→enqueue→LoadAndDelete→execute→ExecutePlan; one original-root Run; durable new association before provider; old two Tasks/receipt/Attempted and all member-B bindings preserved; raw streams exact, transport exit unknown; second requests rejected")
}

func TestDDPreCLIResumeRejectsUntrustedHistory(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*ddPreCLIProof)
	}{
		{"missing receipt", func(f *ddPreCLIProof) { f.r.Bootstrap.Receipt = nil }},
		{"operation unknown", func(f *ddPreCLIProof) { f.r.Bootstrap.Outcome = "unknown" }},
		{"installation phase", func(f *ddPreCLIProof) { f.r.Bootstrap.Phase = "install"; f.r.Bootstrap.Receipt.Phase = "install" }},
		{"possible service start", func(f *ddPreCLIProof) { f.r.Bootstrap.Receipt.CompletedActions = []string{"core-start"} }},
		{"result Node mismatch", func(f *ddPreCLIProof) { f.r.Bootstrap.NodeID = "different" }},
		{"owner mismatch", func(f *ddPreCLIProof) { f.r.Result.Attempts.Bootstrap.ID = strings.Repeat("f", 32) }},
		{"complete frozen Source differs", func(f *ddPreCLIProof) { f.r.Management.Manifest.Members = nil }},
		{"missing protected preparation", func(f *ddPreCLIProof) { f.r.Result.Attempts.Prepare.Completed = false }},
		{"current member disabled", func(f *ddPreCLIProof) {
			_, err := f.clients.UpsertBinding(context.Background(), clients.NodeClientBinding{NodeID: f.node.node.ID, ClientID: "fixture-client", InboundIDs: []string{"fixture-inbound"}, Enabled: false})
			if err != nil {
				f.t.Fatal(err)
			}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newDDPreCLIProof(t)
			test.mutate(f)
			if err := f.service.save(context.Background(), f.r, 40); err != nil {
				t.Fatal(err)
			}
			if _, err := f.service.ResumeDDTask(context.Background(), f.originalPrevious.ID, ResumeOptions{Confirm: true}); err == nil {
				t.Fatal("untrusted continuation accepted")
			}
			if f.remote.runs != 0 || f.remote.reads != 0 || f.remote.other != 0 {
				t.Fatal("rejected history reached a Node operation")
			}
			all, err := f.store.List(context.Background(), contracttask.TaskFilter{Kind: TaskKind})
			if err != nil || len(all) != 2 {
				t.Fatal("rejection created a Task")
			}
		})
	}
}

func TestDDPreCLIResumeRestartCannotRecreatePermission(t *testing.T) {
	f := newDDPreCLIProof(t)
	next, err := f.service.ResumeDDTask(context.Background(), f.originalPrevious.ID, ResumeOptions{Confirm: true})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-f.entered:
	case <-time.After(3 * time.Second):
		t.Fatal("Task not dispatched")
	}
	f.dispatcher.Shutdown()
	f.stopped = true
	// A fresh domain instance has no pending even though the durable association
	// exists. Startup/GET cannot rebuild it; a new explicit request is tested
	// separately as a fresh admission for the still-unattempted operation.
	restarted, err := NewService(f.db, f.node, nil, f.node, f.release, f.remote, f.service.management, f.service.recovery, tasks.NewTaskCreator(f.store), f.store, f.dispatcher)
	if err != nil {
		t.Fatal(err)
	}
	if err := restarted.RecoverInterrupted(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, ok := restarted.pending.Load(next.ID); ok {
		t.Fatal("startup reconstructed admission")
	}
	if err := restarted.HandleTask(context.Background(), next); err == nil {
		t.Fatal("persisted Task entered execute without pending")
	}
	if f.remote.runs != 0 || f.remote.other != 0 {
		t.Fatal("restart executed a provider")
	}
	f.assertHistory()
	// A real new request after reopening is a separate admission. Keep a fresh
	// Dispatcher so a stopped queue cannot accidentally make this a negative.
	f.entered, f.proceed, f.finished = make(chan struct{}), make(chan struct{}), make(chan struct{})
	registry := tasks.NewHandlerRegistry()
	f.dispatcher = tasks.NewDispatcher(tasks.NewTaskRunner(f.store, registry))
	f.stopped = false
	restarted.dispatcher = f.dispatcher
	f.service = restarted
	if err := registry.RegisterHandler(TaskKind, func(ctx context.Context, task contracttask.Task) error {
		defer close(f.finished)
		close(f.entered)
		select {
		case <-f.proceed:
			return restarted.HandleTask(ctx, task)
		case <-ctx.Done():
			return ctx.Err()
		}
	}); err != nil {
		t.Fatal(err)
	}
	f.dispatcher.Start(context.Background())
	f.originalPrevious, _ = f.store.Get(context.Background(), next.ID)
	_, result := runDDResumeProof(t, f)
	if result.BootstrapContinuation == nil || !result.BootstrapContinuation.Attempt.Attempted || f.remote.runs != 1 {
		t.Fatal("a new explicit confirmation could not advance the unattempted operation")
	}
	f.assertHistory()
	t.Log("startup/GET/persisted handler zero execution; only a new explicit confirmation after reopen created a new pending and reached Bootstrap once")
}

func TestDDPreCLIResumeRechecksMembersBeforeBootstrap(t *testing.T) {
	f := newDDPreCLIProof(t)
	ctx := context.Background()
	next, err := f.service.ResumeDDTask(ctx, f.originalPrevious.ID, ResumeOptions{Confirm: true})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-f.entered:
	case <-time.After(3 * time.Second):
		t.Fatal("Task not dispatched")
	}
	if _, err := f.clients.UpsertBinding(ctx, clients.NodeClientBinding{NodeID: f.node.node.ID, ClientID: "fixture-client", InboundIDs: []string{"fixture-inbound"}, Enabled: false}); err != nil {
		t.Fatal(err)
	}
	close(f.proceed)
	select {
	case <-f.finished:
	case <-time.After(3 * time.Second):
		t.Fatal("handler did not naturally finish")
	}
	f.dispatcher.Shutdown()
	f.stopped = true
	current, err := f.store.Get(ctx, next.ID)
	if err != nil {
		t.Fatal(err)
	}
	var result Result
	if err := json.Unmarshal(current.Payload, &result); err != nil {
		t.Fatal(err)
	}
	if current.Status != contracttask.StatusFailed || result.ErrorCode != "dd.members_changed" || result.BootstrapContinuation.Attempt.Attempted || f.remote.runs != 0 {
		t.Fatal("post-admission member change reached Bootstrap")
	}
	f.assertHistory()
	t.Log("member changed after actual Resume/pending; execute revalidated it before any Bootstrap Run and kept old history")
}

// This uses a private copy of the current Controller DB, DD record and complete
// package. Core validation uses the real fixed digest, without a Go overlay.
// Only Node OS/SSH responses and the Node ownership filesystem are fixtures.
func newDDLatestDownloadProof(t *testing.T) *ddPreCLIProof {
	t.Helper()
	source := os.Getenv("XUI_DD_LATEST_SOURCE")
	if source == "" {
		t.Skip("requires an explicit private current Source copy; no Source or Node is opened implicitly")
	}
	dir := ddPreCLIDirectory(t)
	dbRaw, err := os.ReadFile(filepath.Join(source, "controller.db"))
	if err != nil {
		t.Fatal(err)
	}
	if ddPreCLIHash(dbRaw) != "57f1afc53f5d28e67c5c50d8833d987e81c350ed37c5a629b74cf48aa37235a8" {
		t.Fatal("current Source copy differs from the declared seven-Task basis")
	}
	if err := os.WriteFile(filepath.Join(dir, "controller.db"), dbRaw, 0600); err != nil {
		t.Fatal(err)
	}
	roots, err := os.ReadDir(filepath.Join(source, "node-dd-plans"))
	if err != nil || len(roots) != 1 {
		t.Fatal("private proof requires its one original DD record", err)
	}
	raw, err := os.ReadFile(filepath.Join(source, "node-dd-plans", roots[0].Name(), "plan.json"))
	if err != nil || ddPreCLIHash(raw) != "7603ef7125ef065ccb2bedfc711b14e77657b16c316fa5080eab282b940d0641" {
		t.Fatal("current private record copy differs", err)
	}
	f := &ddPreCLIProof{t: t, entered: make(chan struct{}), proceed: make(chan struct{}), finished: make(chan struct{})}
	if err := json.Unmarshal(raw, &f.r); err != nil {
		t.Fatal(err)
	}
	f.r.EarlyPath, f.r.FinalPath = filepath.Join(source, "early.tar.gz"), filepath.Join(source, "final.tar.gz")
	f.release = &ddPreCLIRelease{value: f.r.Initial.Release}
	f.db, err = sql.Open("sqlite", filepath.Join(dir, "controller.db"))
	if err != nil {
		t.Fatal(err)
	}
	f.db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if f.dispatcher != nil && !f.stopped {
			f.dispatcher.Shutdown()
		}
		f.db.Close()
	})
	tx := storecore.NewTransactor(f.db)
	f.store, f.clients, f.policy = storetasks.NewRepository(f.db, tx), storeclients.NewRepository(f.db, tx), storetraffic.NewRepository(f.db)
	nodeRepo := storenodes.NewRepository(f.db, tx)
	f.node.node, err = nodeRepo.Get(context.Background(), f.r.Result.NodeID)
	if err != nil {
		t.Fatal(err)
	}
	f.node.trust, err = nodeRepo.ReadSSHTrust(context.Background(), f.r.Result.NodeID)
	// The original fact file contains the normal JSON serialization of the
	// marshaled public-key string. Resume reads fresh raw trust from this same
	// repository before putting the admission in memory; no key is replaced.
	sourceTrust, sourceErr := json.Marshal(f.node.trust)
	savedTrust, savedErr := json.Marshal(f.r.Trust)
	if err != nil || sourceErr != nil || savedErr != nil || !bytes.Equal(sourceTrust, savedTrust) {
		t.Fatal("saved Source Trust differs from the DD record", err)
	}
	registry := tasks.NewHandlerRegistry()
	f.dispatcher = tasks.NewDispatcher(tasks.NewTaskRunner(f.store, registry))
	f.remote = &ddPreCLINode{proof: f, root: filepath.Join(dir, "node-os-fixture")}
	if err := os.MkdirAll(filepath.Join(f.remote.root, "run"), 0700); err != nil {
		t.Fatal(err)
	}
	recovery := backup.NewNodeRecoveryService(f.db, nodeRepo, f.clients, nil, nil, traffic.NewClientEligibilityService(f.policy, storetraffic.NewContributionRepository(f.db)), nil, nil, nil)
	f.service, err = NewService(f.db, nodeRepo, nil, nodeRepo, f.release, f.remote, bootstrap.NewService(nodeRepo, f.release, f.remote, nil, nil, nil), recovery, tasks.NewTaskCreator(f.store), f.store, f.dispatcher)
	if err != nil {
		t.Fatal(err)
	}
	path, _ := f.service.recordPath(f.r.RootTaskID)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := events.WriteJSON(path, f.r); err != nil {
		t.Fatal(err)
	}
	oldRawDir := filepath.Join(filepath.Dir(path), "bootstrap-"+f.r.LatestTaskID)
	if err := os.Mkdir(oldRawDir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"stdout", "stderr", "result.json"} {
		raw, err := os.ReadFile(filepath.Join(source, "node-dd-plans", f.r.RootTaskID, "bootstrap-"+f.r.LatestTaskID, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(oldRawDir, name), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	f.originalRoot, err = f.store.Get(context.Background(), f.r.RootTaskID)
	if err != nil {
		t.Fatal(err)
	}
	f.originalPrevious, err = f.store.Get(context.Background(), f.r.LatestTaskID)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.RegisterHandler(TaskKind, func(ctx context.Context, task contracttask.Task) error {
		defer close(f.finished)
		close(f.entered)
		select {
		case <-f.proceed:
			return f.service.HandleTask(ctx, task)
		case <-ctx.Done():
			return ctx.Err()
		}
	}); err != nil {
		t.Fatal(err)
	}
	f.dispatcher.Start(context.Background())
	return f
}

func ddSourceRows(t *testing.T, db *sql.DB) map[string][]string {
	t.Helper()
	rows, err := db.Query(`SELECT name FROM sqlite_master WHERE type='table' ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, name)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		t.Fatal(err)
	}
	out := map[string][]string{}
	for _, name := range tables {
		rows, err := db.Query(`SELECT * FROM "` + name + `"`)
		if err != nil {
			t.Fatal(err)
		}
		columns, err := rows.Columns()
		if err != nil {
			t.Fatal(err)
		}
		out[name] = []string{}
		for rows.Next() {
			values, pointers := make([]any, len(columns)), make([]any, len(columns))
			for i := range values {
				pointers[i] = &values[i]
			}
			if err := rows.Scan(pointers...); err != nil {
				t.Fatal(err)
			}
			raw, err := json.Marshal(values)
			if err != nil {
				t.Fatal(err)
			}
			out[name] = append(out[name], string(raw))
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			t.Fatal(err)
		}
		sort.Strings(out[name])
	}
	return out
}

func assertDDSourceRowsRetained(t *testing.T, before, after map[string][]string) {
	t.Helper()
	if len(before) != 27 || len(after) != len(before) || len(before["tasks"]) != 7 || len(before["task_logs"]) != 18 {
		t.Fatal("proof does not cover the declared complete current Source")
	}
	for name, oldRows := range before {
		if name != "tasks" && name != "task_logs" {
			if !reflect.DeepEqual(oldRows, after[name]) {
				t.Fatalf("unrelated Source table changed: %s", name)
			}
			continue
		}
		for _, old := range oldRows {
			i := sort.SearchStrings(after[name], old)
			if i == len(after[name]) || after[name][i] != old {
				t.Fatalf("original full Source row changed: %s", name)
			}
		}
	}
}

func TestDDLatestDownloadResumeAdvancesOnceWithRealSource(t *testing.T) {
	f := newDDLatestDownloadProof(t)
	ctx := context.Background()
	before := ddSourceRows(t, f.db)
	manifest := f.r.Management.Manifest
	if len(manifest.Entries) != 9 || len(manifest.Members) != 1 || len(manifest.Services) != 0 || len(before["clients"]) != len(manifest.Members) || len(before["node_client_bindings"]) != 1 || f.node.trust.Version != "3" {
		t.Fatal("proof omitted the declared complete package, Source clients/bindings or Trust3")
	}
	for _, member := range manifest.Members {
		decision, err := traffic.NewClientEligibilityService(f.policy, storetraffic.NewContributionRepository(f.db)).GetClientEligibility(ctx, member.ClientID, time.Now())
		if err != nil || decision.Eligible {
			t.Fatal("current member-B differs from the declared ineligible Source basis", err)
		}
	}
	if _, err := f.store.Get(ctx, f.r.LatestTaskID); err != nil {
		t.Fatal(err)
	}
	if err := f.service.RecoverInterrupted(ctx); err != nil || f.remote.runs != 0 {
		t.Fatal("GET/startup executed Bootstrap", err)
	}
	if _, err := f.service.ResumeDDTask(ctx, f.r.LatestTaskID, ResumeOptions{}); err == nil {
		t.Fatal("missing explicit confirmation admitted an attempt")
	}
	next, err := f.service.ResumeDDTask(ctx, f.r.LatestTaskID, ResumeOptions{Confirm: true})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-f.entered:
	case <-time.After(3 * time.Second):
		t.Fatal("real Dispatcher did not dispatch the new Task")
	}
	value, ok := f.service.pending.Load(next.ID)
	if !ok || !value.(admission).bootstrapContinuation {
		t.Fatal("actual Resume did not create pending")
	}
	pending := value.(admission).plan
	if pending.BootstrapContinuation.PreviousTaskID != f.r.LatestTaskID || pending.BootstrapContinuation.Attempt.ID != next.ID || pending.BootstrapContinuation.Attempt.Attempted || pending.BootstrapContinuation.Result != nil || !reflect.DeepEqual(pending.Initial, f.r.Initial) || !reflect.DeepEqual(pending.Management, f.r.Management) {
		t.Fatal("single current continuation did not advance from the latest with unchanged complete plans")
	}
	close(f.proceed)
	select {
	case <-f.finished:
	case <-time.After(5 * time.Second):
		t.Fatal("real handler did not finish")
	}
	f.dispatcher.Shutdown()
	f.stopped = true
	if _, ok := f.service.pending.Load(next.ID); ok || f.remote.runs != 1 || f.remote.other != 0 {
		t.Fatal("pending was not consumed once, or another provider ran")
	}
	actual, err := f.store.Get(ctx, next.ID)
	if err != nil {
		t.Fatal(err)
	}
	var result Result
	if err := json.Unmarshal(actual.Payload, &result); err != nil {
		t.Fatal(err)
	}
	if actual.Status != contracttask.StatusFailed || result.PreviousTaskID != f.r.LatestTaskID || result.BootstrapContinuation == nil || result.BootstrapContinuation.PreviousTaskID != f.r.LatestTaskID || !result.BootstrapContinuation.Attempt.Attempted || result.BootstrapContinuation.Result == nil || result.BootstrapContinuation.Result.Outcome != "unknown" {
		t.Fatal("new Task lost the current attempt or its unknown result")
	}
	if _, err := f.service.ResumeDDTask(ctx, next.ID, ResumeOptions{Confirm: true}); err == nil {
		t.Fatal("new unknown attempt fell back to an older failed download")
	}
	if _, err := f.service.ResumeDDTask(ctx, f.r.LatestTaskID, ResumeOptions{Confirm: true}); err == nil {
		t.Fatal("former latest Task was admitted again")
	}
	after := ddSourceRows(t, f.db)
	assertDDSourceRowsRetained(t, before, after)
	if len(after["tasks"])-len(before["tasks"]) != 1 || len(after["task_logs"])-len(before["task_logs"]) != 2 {
		t.Fatal("one resumed Task did not produce its exact normal Task/log delta")
	}
	persisted, err := f.service.readRecord(f.r.RootTaskID)
	if err != nil || !reflect.DeepEqual(persisted.Bootstrap, f.r.Bootstrap) || !reflect.DeepEqual(persisted.Result.Attempts, f.r.Result.Attempts) || !reflect.DeepEqual(persisted.Initial, f.r.Initial) || !reflect.DeepEqual(persisted.Management, f.r.Management) || persisted.RootTaskID != f.r.RootTaskID || persisted.InstallationID != f.r.InstallationID || persisted.Trust != f.r.Trust || persisted.PreparationAttempted != f.r.PreparationAttempted || persisted.ImportAttempted != f.r.ImportAttempted || !reflect.DeepEqual(persisted.Restore, f.r.Restore) {
		t.Fatal("original Root attempt/receipt or protected steps changed", err)
	}
	for _, arch := range []string{"amd64", "arm64"} {
		for _, item := range []struct {
			asset bootstrap.Asset
			file  string
		}{{f.r.Initial.Release.CLI[arch], "xnode"}, {f.r.Initial.Release.Agent[arch], "xnode-agent"}, {f.r.Initial.CoreAssets[arch], "core.zip"}} {
			curl := "curl --http1.1 --fail --silent --show-error --location --proto '=https' --proto-redir '=https' " + shellQuote(item.asset.URL) + " -o \"$stage/" + item.file + "\" || fail download_failed\n"
			digest := "phase=verify-assets\nprintf '%s  %s\\n' " + shellQuote(item.asset.SHA256) + " \"$stage/" + item.file + "\" | sha256sum -c - >/dev/null || fail asset_digest_mismatch\nphase=download\n"
			if !strings.Contains(f.remote.script, curl+digest) {
				t.Fatal("real generated script lost HTTP/1.1/HTTPS/frozen asset or immediate digest")
			}
		}
	}
	path, _ := f.service.recordPath(f.r.RootTaskID)
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), "generated-bootstrap.sh"), []byte(f.remote.script), 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"stdout", "stderr", "result.json"} {
		old := filepath.Join("node-dd-plans", f.r.RootTaskID, "bootstrap-"+f.r.LatestTaskID, name)
		expected, err := os.ReadFile(filepath.Join(os.Getenv("XUI_DD_LATEST_SOURCE"), old))
		if err != nil {
			t.Fatal(err)
		}
		retained, err := os.ReadFile(filepath.Join(f.service.directory, old))
		if err != nil || !bytes.Equal(expected, retained) {
			t.Fatal("original latest raw bytes changed", err)
		}
	}
	t.Logf("current Source DB57f/record7603; real fixed Core/full package and all member-B; Resume→pending→LoadAndDelete→execute→ExecutePlan, previous=%s new=%s owner=%s; old7Tasks/18logs and other25 tables retained, delta Task1/log2; one unknown Run stops later reuse; Node OS/SSH are fixtures", f.r.LatestTaskID, next.ID, f.r.RootTaskID)
}

func TestDDLatestDownloadResumeRejectsUntrustedCurrent(t *testing.T) {
	for _, tc := range []struct {
		name        string
		mutate      func(*ddPreCLIProof)
		privateOnly bool
		olderTask   bool
	}{
		{name: "operation_unknown", mutate: func(f *ddPreCLIProof) { f.r.BootstrapContinuation.Result.Outcome = "unknown" }},
		{name: "started", mutate: func(f *ddPreCLIProof) { f.r.BootstrapContinuation.Attempt.Outcome = "started" }},
		{name: "install", mutate: func(f *ddPreCLIProof) {
			f.r.BootstrapContinuation.Result.Phase = "install"
			f.r.BootstrapContinuation.Result.Receipt.Phase = "install"
		}},
		{name: "possible_start", mutate: func(f *ddPreCLIProof) {
			f.r.BootstrapContinuation.Result.Receipt.CompletedActions = []string{"core-start"}
		}},
		{name: "missing_receipt", mutate: func(f *ddPreCLIProof) { f.r.BootstrapContinuation.Result.Receipt = nil }},
		{name: "private_task_mismatch", privateOnly: true, mutate: func(f *ddPreCLIProof) {
			started := f.r.BootstrapContinuation.Attempt.StartedAt.Add(time.Second)
			f.r.BootstrapContinuation.Attempt.StartedAt = &started
		}},
		{name: "wrong_attempt_id", mutate: func(f *ddPreCLIProof) { f.r.BootstrapContinuation.Attempt.ID = strings.Repeat("f", 32) }},
		{name: "owner_mismatch", mutate: func(f *ddPreCLIProof) { f.r.Result.Attempts.Bootstrap.ID = strings.Repeat("f", 32) }},
		{name: "plan_mismatch", mutate: func(f *ddPreCLIProof) { f.r.BootstrapContinuation.Result.PlanID = strings.Repeat("f", 64) }},
		{name: "complete_plan_mismatch", mutate: func(f *ddPreCLIProof) { f.r.Management.Manifest.Members = nil }},
		{name: "current_binding_changed", mutate: func(f *ddPreCLIProof) {
			bindings, err := f.clients.ListBindingsByNode(context.Background(), f.node.node.ID)
			if err != nil || len(bindings) != 1 {
				f.t.Fatal("expected the complete current binding", err)
			}
			bindings[0].Enabled = false
			if _, err := f.clients.UpsertBinding(context.Background(), bindings[0]); err != nil {
				f.t.Fatal(err)
			}
		}},
		{name: "older_task", olderTask: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newDDLatestDownloadProof(t)
			ctx := context.Background()
			if tc.mutate != nil {
				tc.mutate(f)
				if tc.privateOnly {
					path, _ := f.service.recordPath(f.r.RootTaskID)
					if err := events.WriteJSON(path, f.r); err != nil {
						t.Fatal(err)
					}
				} else if err := f.service.save(ctx, f.r, 60); err != nil {
					t.Fatal(err)
				}
			}
			before := ddSourceRows(t, f.db)
			id := f.r.LatestTaskID
			if tc.olderTask {
				id = f.r.BootstrapContinuation.PreviousTaskID
			}
			if _, err := f.service.ResumeDDTask(ctx, id, ResumeOptions{Confirm: true}); err == nil {
				t.Fatal("untrusted current attempt created a new admission")
			}
			if !reflect.DeepEqual(before, ddSourceRows(t, f.db)) || f.remote.runs != 0 || f.remote.reads != 0 || f.remote.other != 0 {
				t.Fatal("rejection changed Source or reached a Node provider")
			}
		})
	}
}

func TestDDLatestDownloadResumeRestartDoesNotAdmit(t *testing.T) {
	f := newDDLatestDownloadProof(t)
	ctx := context.Background()
	before := ddSourceRows(t, f.db)
	next, err := f.service.ResumeDDTask(ctx, f.r.LatestTaskID, ResumeOptions{Confirm: true})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-f.entered:
	case <-time.After(3 * time.Second):
		t.Fatal("new Task was not dispatched")
	}
	f.dispatcher.Shutdown()
	f.stopped = true
	reopened, err := NewService(f.db, f.service.nodes, nil, f.service.trust, f.release, f.remote, f.service.management, f.service.recovery, tasks.NewTaskCreator(f.store), f.store, f.dispatcher)
	if err != nil {
		t.Fatal(err)
	}
	if err := reopened.RecoverInterrupted(ctx); err != nil {
		t.Fatal(err)
	}
	if _, ok := reopened.pending.Load(next.ID); ok {
		t.Fatal("reopen manufactured pending")
	}
	if err := reopened.HandleTask(ctx, next); err == nil {
		t.Fatal("persisted payload entered execute")
	}
	if f.remote.runs != 0 || f.remote.other != 0 {
		t.Fatal("reopen/payload executed a provider")
	}
	assertDDSourceRowsRetained(t, before, ddSourceRows(t, f.db))
}

func newDDUnattemptedProof(t *testing.T) *ddPreCLIProof {
	t.Helper()
	f := newDDPreCLIProof(t)
	f.r.BootstrapContinuation = &BootstrapContinuation{PreviousTaskID: f.r.RootTaskID, Attempt: Step{ID: f.r.LatestTaskID}}
	f.r.Result.PreviousTaskID = f.r.RootTaskID
	f.r.Result.Phase, f.r.Result.Outcome, f.r.Result.ErrorCode = "wait-system", "unknown", "dd.final_system_not_confirmed"
	if err := f.service.save(context.Background(), f.r, 40); err != nil {
		t.Fatal(err)
	}
	f.originalPrevious, _ = f.store.Get(context.Background(), f.r.LatestTaskID)
	return f
}

func TestDDUnattemptedResumeAdvancesWithFreshConfirmation(t *testing.T) {
	f := newDDUnattemptedProof(t)
	// Preserve old original Run bytes independently of the unattempted latest
	// continuation; the new request must not overwrite either old Task.
	path, _ := f.service.recordPath(f.r.RootTaskID)
	oldRaw := filepath.Join(filepath.Dir(path), "bootstrap-"+f.r.RootTaskID)
	if err := os.Mkdir(oldRaw, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"stdout", "stderr", "result.json"} {
		if err := os.WriteFile(filepath.Join(oldRaw, name), []byte("old "+name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	f.r.Result.FinalSystem.BootID = "new-boot-same-installation"
	actual, result := runDDResumeProof(t, f)
	if actual.Status != contracttask.StatusFailed || result.PreviousTaskID != f.originalPrevious.ID || result.ErrorCode != "dd.bootstrap_not_complete" || result.FinalSystem.BootID != "new-boot-same-installation" || result.BootstrapContinuation == nil || !result.BootstrapContinuation.Attempt.Attempted || result.BootstrapContinuation.Result == nil || result.BootstrapContinuation.Result.Outcome != "unknown" || f.remote.runs != 1 {
		t.Fatalf("unattempted latest continuation did not advance through inline Bootstrap: %+v", result)
	}
	f.assertHistory()
	for _, name := range []string{"stdout", "stderr", "result.json"} {
		raw, err := os.ReadFile(filepath.Join(oldRaw, name))
		if err != nil || string(raw) != "old "+name {
			t.Fatal("original Run bytes changed", err)
		}
	}
	if _, err := f.service.ResumeDDTask(context.Background(), actual.ID, ResumeOptions{Confirm: true}); err == nil {
		t.Fatal("actual unknown Bootstrap was replayed")
	}
	if _, err := f.service.ResumeDDTask(context.Background(), f.originalPrevious.ID, ResumeOptions{Confirm: true}); err == nil {
		t.Fatal("old failed Task was selected instead of latest")
	}
	t.Log("explicit latest unattempted continuation -> fresh pending -> execute -> one inline ExecutePlan; new boot re-confirmed; original Root/Task/attempt/raw retained; actual unknown cannot replay")
}

func TestDDUnattemptedResumeRejectsExecutionEvidence(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*ddPreCLIProof)
	}{
		{"started", func(f *ddPreCLIProof) { f.r.BootstrapContinuation.Attempt.Outcome = "started" }},
		{"started_timestamp", func(f *ddPreCLIProof) {
			stamp := time.Now().UTC()
			f.r.BootstrapContinuation.Attempt.StartedAt = &stamp
		}},
		{"unknown_result", func(f *ddPreCLIProof) { f.r.BootstrapContinuation.Result = &bootstrap.Result{Outcome: "unknown"} }},
		{"Run_bytes", func(f *ddPreCLIProof) {
			path, _ := f.service.recordPath(f.r.RootTaskID)
			dir := filepath.Join(filepath.Dir(path), "bootstrap-"+f.r.LatestTaskID)
			if err := os.Mkdir(dir, 0700); err != nil {
				f.t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "stdout"), []byte("existing Run"), 0600); err != nil {
				f.t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newDDUnattemptedProof(t)
			tc.mutate(f)
			if err := f.service.save(context.Background(), f.r, 40); err != nil {
				t.Fatal(err)
			}
			before, _ := f.store.List(context.Background(), contracttask.TaskFilter{Kind: TaskKind})
			if _, err := f.service.ResumeDDTask(context.Background(), f.r.LatestTaskID, ResumeOptions{Confirm: true}); err == nil {
				t.Fatal("execution evidence was treated as an unattempted operation")
			}
			after, _ := f.store.List(context.Background(), contracttask.TaskFilter{Kind: TaskKind})
			if !reflect.DeepEqual(before, after) || f.remote.reads != 0 || f.remote.runs != 0 || f.remote.other != 0 {
				t.Fatal("rejected execution history created a Task or reached Node")
			}
		})
	}
}

type ddArtifactTransfer struct {
	forbiddenReplay
	data      []byte
	cancel    context.CancelCauseFunc
	cause     error
	downloads int
}

func (d *ddArtifactTransfer) Download(ctx context.Context, _, _, local string) (sshtransport.TransferResult, error) {
	d.downloads++
	data := d.data
	if d.cancel != nil {
		data = data[:len(data)/2]
	}
	if err := os.WriteFile(local, data, 0600); err != nil {
		return sshtransport.TransferResult{}, err
	}
	if d.cancel != nil {
		d.cancel(d.cause)
		return sshtransport.TransferResult{Bytes: int64(len(data))}, context.Cause(ctx)
	}
	return sshtransport.TransferResult{Bytes: int64(len(data))}, nil
}

func TestDDArtifactCancellationKeepsCauseAndOriginalForExplicitRetrieval(t *testing.T) {
	r := ddArtifactRecord()
	r.Initial = bootstrap.Plan{NodeID: r.Result.NodeID}
	r.Result.Phase = "prepare"
	r.Result.Attempts.Prepare = Step{Attempted: true, Completed: true, Outcome: "complete"}
	data := []byte("same original private archive bytes")
	sum := sha256.Sum256(data)
	r.Artifacts = &installerArtifacts{Association: artifactAssociationFor(r), RemotePath: "/var/tmp/xui-dd/" + r.InstallationID + "/artifacts.tar", SHA256: hex.EncodeToString(sum[:]), Size: int64(len(data))}
	store := &classificationStore{tasks: map[string]contracttask.Task{r.RootTaskID: {ID: r.RootTaskID, Kind: TaskKind}}}
	ctx, cancel := context.WithCancelCause(context.Background())
	cause := errors.New("original fixture transfer cancellation")
	transport := &ddArtifactTransfer{data: data, cancel: cancel, cause: cause}
	s := &Service{directory: t.TempDir(), store: store, transport: transport}
	path, _ := s.recordPath(r.RootTaskID)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	err := s.retrieveInstallerArtifacts(ctx, r)
	if !errors.Is(err, cause) || !errors.Is(s.fail(ctx, r, "dd.prepare_artifacts_not_preserved", "partial", 30, err), cause) {
		t.Fatal("original cancellation cause was lost")
	}
	persisted, err := s.readRecord(r.RootTaskID)
	if err != nil || persisted.Artifacts.Retrieved || len(persisted.Artifacts.Downloads) != 1 || !persisted.Result.Attempts.Prepare.Completed || persisted.Result.Attempts.Reboot.Attempted {
		t.Fatalf("known prepare/partial retrieval facts differ: %v", err)
	}
	partialPath := persisted.Artifacts.LocalPath
	partial, _ := os.ReadFile(partialPath)
	if len(partial) == 0 || len(partial) >= len(data) {
		t.Fatal("partial original file missing")
	}
	transport.cancel = nil
	if err := s.retrieveInstallerArtifacts(context.Background(), persisted); err != nil {
		t.Fatal(err)
	}
	if transport.downloads != 2 || !persisted.Artifacts.Retrieved || len(persisted.Artifacts.Downloads) != 2 || persisted.Artifacts.LocalPath == partialPath {
		t.Fatal("explicit retrieval did not retain the predecessor partial file")
	}
	stillPartial, _ := os.ReadFile(partialPath)
	if string(stillPartial) != string(partial) {
		t.Fatal("explicit retrieval overwrote original partial bytes")
	}
	for _, file := range persisted.Artifacts.Downloads {
		info, _ := os.Stat(file)
		dir, _ := os.Stat(filepath.Dir(file))
		if info.Mode().Perm() != 0600 || dir.Mode().Perm() != 0700 {
			t.Fatal("private retrieval modes differ")
		}
	}
	confirmed, err := s.readRecord(r.RootTaskID)
	if err != nil || !confirmed.Artifacts.Retrieved {
		t.Fatal("retrieval confirmation was not persisted")
	}
	if err := s.retrieveInstallerArtifacts(context.Background(), confirmed); err != nil || transport.downloads != 2 {
		t.Fatal("complete original was redownloaded")
	}
	if err := os.WriteFile(confirmed.Artifacts.LocalPath, []byte("wrong archive"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.retrieveInstallerArtifacts(context.Background(), confirmed); err == nil || transport.downloads != 2 {
		t.Fatal("different complete local copy was consumed or redownloaded")
	}
}

func TestDDKnownPrepareWithoutArchiveStopsBeforeReboot(t *testing.T) {
	saved := ddUnchangedTrust()
	r := ddArtifactRecord()
	r.Initial = bootstrap.Plan{NodeID: saved.node.ID}
	r.Result.NodeID = saved.node.ID
	r.Trust = saved.trust
	r.Result.Target = Target{NodeID: saved.node.ID, Endpoint: saved.trust.Endpoint, CredentialID: saved.node.CredentialID, Disk: "/dev/vda", Architecture: "amd64"}
	r.FinalPath = "original-preserved-final"
	for _, step := range []*Step{&r.Result.Attempts.Capture, &r.Result.Attempts.Freeze, &r.Result.Attempts.Prepare} {
		step.Attempted, step.Completed, step.Outcome = true, true, "complete"
	}
	store := &classificationStore{tasks: map[string]contracttask.Task{r.RootTaskID: {ID: r.RootTaskID, Kind: TaskKind}}}
	transport := &forbiddenReplay{}
	s := &Service{directory: t.TempDir(), nodes: saved, trust: saved, store: store, transport: transport}
	path, _ := s.recordPath(r.RootTaskID)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := s.execute(context.Background(), admission{plan: r, resume: true}); err == nil || transport.calls != 0 || r.Result.Attempts.Reboot.Attempted || !r.Result.Attempts.Prepare.Completed || r.Result.ErrorCode != "dd.prepare_artifacts_not_preserved" {
		t.Fatal("old known prepare without artifact receipt reached a Node operation")
	}
}

type ddArtifactConfirmationStore struct {
	*classificationStore
	payloads          int
	afterConfirmation func()
}

func (s *ddArtifactConfirmationStore) UpdatePayload(ctx context.Context, id string, raw json.RawMessage, phase string, progress int) error {
	if err := s.classificationStore.UpdatePayload(ctx, id, raw, phase, progress); err != nil {
		return err
	}
	s.payloads++
	if s.payloads == 2 {
		s.afterConfirmation()
	}
	return nil
}

func TestDDCancellationDuringArtifactConfirmationStopsBeforeReboot(t *testing.T) {
	saved := ddUnchangedTrust()
	r := ddArtifactRecord()
	r.Initial = bootstrap.Plan{NodeID: saved.node.ID}
	r.Result.NodeID, r.Trust = saved.node.ID, saved.trust
	r.Result.Target = Target{NodeID: saved.node.ID, Endpoint: saved.trust.Endpoint, CredentialID: saved.node.CredentialID, Disk: "/dev/vda", Architecture: "amd64"}
	r.FinalPath = "original-preserved-final"
	for _, step := range []*Step{&r.Result.Attempts.Capture, &r.Result.Attempts.Freeze, &r.Result.Attempts.Prepare} {
		step.Attempted, step.Completed, step.Outcome = true, true, "complete"
	}
	data := []byte("same original complete private archive")
	digest := sha256.Sum256(data)
	r.Artifacts = &installerArtifacts{Association: artifactAssociationFor(r), RemotePath: "/var/tmp/xui-dd/" + r.InstallationID + "/artifacts.tar", SHA256: hex.EncodeToString(digest[:]), Size: int64(len(data))}
	ctx, cancel := context.WithCancelCause(context.Background())
	cause := errors.New("original cancellation during durable artifact confirmation")
	store := &ddArtifactConfirmationStore{classificationStore: &classificationStore{tasks: map[string]contracttask.Task{r.RootTaskID: {ID: r.RootTaskID, Kind: TaskKind}}}, afterConfirmation: func() { cancel(cause) }}
	transport := &ddArtifactTransfer{data: data}
	s := &Service{directory: t.TempDir(), nodes: saved, trust: saved, store: store, transport: transport}
	path, _ := s.recordPath(r.RootTaskID)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	err := s.execute(ctx, admission{plan: r, resume: true})
	if !errors.Is(err, cause) || transport.calls != 0 || transport.downloads != 1 || r.Result.Attempts.Reboot.Attempted || !r.Artifacts.Retrieved || r.Result.ErrorCode != "dd.prepare_artifacts_not_preserved" {
		t.Fatal("cancellation during confirmation lost cause or attempted reboot")
	}
	persisted, err := s.readRecord(r.RootTaskID)
	if err != nil || !persisted.Artifacts.Retrieved || persisted.Result.Attempts.Reboot.Attempted {
		t.Fatal("complete original was not retained before cancellation")
	}
	if err := s.retrieveInstallerArtifacts(context.Background(), persisted); err != nil || transport.downloads != 1 {
		t.Fatal("explicit continuation redownloaded the complete original")
	}
}

func TestDDTrustChangeDuringArtifactRetrievalStopsBeforeReboot(t *testing.T) {
	saved := ddUnchangedTrust()
	r := ddArtifactRecord()
	r.Initial = bootstrap.Plan{NodeID: saved.node.ID}
	r.Result.NodeID, r.Trust = saved.node.ID, saved.trust
	r.Result.Target = Target{NodeID: saved.node.ID, Endpoint: saved.trust.Endpoint, CredentialID: saved.node.CredentialID, Disk: "/dev/vda", Architecture: "amd64"}
	r.FinalPath = "original-preserved-final"
	for _, step := range []*Step{&r.Result.Attempts.Capture, &r.Result.Attempts.Freeze, &r.Result.Attempts.Prepare} {
		step.Attempted, step.Completed, step.Outcome = true, true, "complete"
	}
	data := []byte("same original complete private archive")
	digest := sha256.Sum256(data)
	r.Artifacts = &installerArtifacts{Association: artifactAssociationFor(r), RemotePath: "/var/tmp/xui-dd/" + r.InstallationID + "/artifacts.tar", SHA256: hex.EncodeToString(digest[:]), Size: int64(len(data))}
	transport := &ddArtifactTransfer{data: data}
	store := &ddArtifactConfirmationStore{classificationStore: &classificationStore{tasks: map[string]contracttask.Task{r.RootTaskID: {ID: r.RootTaskID, Kind: TaskKind}}}}
	s := &Service{directory: t.TempDir(), nodes: saved, trust: saved, store: store, transport: transport}
	store.afterConfirmation = func() {
		changed := saved
		changed.trust.Version = "2"
		s.trust = changed
	}
	path, _ := s.recordPath(r.RootTaskID)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := s.execute(context.Background(), admission{plan: r, resume: true}); err == nil || transport.calls != 0 || transport.downloads != 1 || r.Result.Attempts.Reboot.Attempted || !r.Artifacts.Retrieved || r.Result.ErrorCode != "dd.trust_confirmation_required" || r.Trust != saved.trust {
		t.Fatal("Trust changed during retrieval but original reboot was attempted")
	}
}
