package dd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/command"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	contracttraffic "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/bootstrap"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/metrics"
	nodeslots "github.com/wcyws/xui/internal/node/slots"
	nodecore "github.com/wcyws/xui/internal/node/state/core"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
)

func TestDDVerifyConsumesRealAppliedRunningState(t *testing.T) {
	for _, which := range []string{"applied", "restored-failed", "wrong-revision", "wrong-version", "runtime-unknown", "limits-missing"} {
		t.Run(which, func(t *testing.T) {
			db, err := nodecore.OpenStateDB(filepath.Join(t.TempDir(), "state.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if _, err := nodecore.MigrateStateDB(db); err != nil {
				t.Fatal(err)
			}
			repo := stateslots.NewRunningConfigRepo(db)
			state := stateslots.RunningConfigState{SourceRevisionID: "old-unverified-source", RequestedRevisionID: "restored-revision", RunningRevisionID: "restored-revision", CoreType: "xray", CoreVersion: "26.9.9", BinaryPath: "/opt/xui/cores/xray/26.9.9/xray", ConfigPath: "/etc/xui/core/config.json", RuntimeState: bundle.RuntimeStateApplied, Status: bundle.StatusSucceeded}
			if which == "wrong-revision" {
				state.RequestedRevisionID = "another-revision"
				state.RunningRevisionID = "another-revision"
			}
			if which == "wrong-version" {
				state.CoreVersion = "26.7.28"
			}
			if err := repo.Upsert(state); err != nil {
				t.Fatal(err)
			}
			if which == "restored-failed" {
				state.SourceRevisionID = ""
				state.RuntimeState = bundle.RuntimeStateRestored
				state.Status = bundle.StatusFailed
				if err := repo.Upsert(state); err != nil {
					t.Fatal(err)
				}
			}
			running, err := metrics.NewRunningConfigSnapshotCollector(nodeslots.NewRunningConfigService(repo)).CollectRunningConfigSnapshot()
			if err != nil || running == nil || running.SourceRevisionID != "" {
				t.Fatal("real provider did not clear old unverified source", err)
			}
			r := &record{Result: Result{NodeID: "node", Options: Options{Bootstrap: bootstrap.Options{Core: bootstrap.CoreOptions{Type: "xray", Version: "26.9.9"}}}}}
			receipt := command.StateRestoreResult{RevisionID: "restored-revision", CoreBootID: "321:777"}
			version := "26.9.9"
			snapshot := telemetry.NodeObservation{RequestID: "fresh-read",
				Xray:                telemetry.NodeObservationSection[metrics.XrayMetrics]{Value: metrics.XrayMetrics{Runtime: &metrics.XrayRuntimeMetrics{PID: 321}, Version: &version}},
				RunningConfig:       telemetry.NodeObservationSection[*stateslots.RunningConfigState]{Value: running},
				Traffic:             telemetry.NodeObservationSection[contracttraffic.TrafficContributionSnapshot]{Value: contracttraffic.TrafficContributionSnapshot{NodeID: "node", Source: "persisted_node_counters"}},
				CertificateAutonomy: &telemetry.NodeObservationSection[cert.AutonomyObservation]{},
				ManagementHealth:    &telemetry.NodeObservationSection[metrics.ManagementHealth]{Value: metrics.ManagementHealth{NodeID: "node", Health: command.AgentHealth{DBHealthy: true, CoreHealthy: true}}},
				RuntimeConfirmation: &telemetry.NodeObservationSection[metrics.RuntimeConfirmation]{Value: metrics.RuntimeConfirmation{NodeID: "node", RevisionID: receipt.RevisionID, CoreType: "xray", CoreVersion: version, CoreBootID: receipt.CoreBootID, ObservedAt: time.Now().UTC(), Confirmed: true, Limits: &metrics.RuntimeLimits{NodeUsageMode: trafficpolicy.NodeUsageMode("sum_in_out"), ClientEligibilities: []metrics.RuntimeEligibility{}, Decisions: []metrics.RuntimeDecision{}}}},
			}
			if which == "runtime-unknown" {
				snapshot.RuntimeConfirmation.Value = metrics.RuntimeConfirmation{NodeID: "node", ObservedAt: time.Now().UTC(), Reason: "window_invalid"}
			}
			if which == "limits-missing" {
				snapshot.RuntimeConfirmation.Value.Limits = nil
			}
			got, err := verifyRestoredObservation(r, receipt, snapshot)
			if which == "applied" {
				if err != nil || got == nil {
					t.Fatalf("valid real applied/source-empty state rejected: %v", err)
				}
			} else if err == nil {
				t.Fatal("invalid state/revision/version/runtime was accepted")
			}
		})
	}
}

type ddOutputRunFixture struct {
	result sshtransport.CommandResult
	err    error
	calls  int
}

func (r *ddOutputRunFixture) Run(context.Context, string, string, []byte) (sshtransport.CommandResult, error) {
	r.calls++
	return r.result, r.err
}

func TestDDBootstrapOutputPreservesRunAndExitKnowledge(t *testing.T) {
	for _, test := range []struct {
		name string
		err  error
	}{{"known exit", nil}, {"missing transport exit", errors.New("original transport error")}} {
		t.Run(test.name, func(t *testing.T) {
			runner := &ddOutputRunFixture{result: sshtransport.CommandResult{Stdout: []byte("raw stdout\x00\n"), Stderr: []byte("raw stderr\xff\n"), ExitCode: 0}, err: test.err}
			output := &bootstrapOutput{CommandRunner: runner, directory: t.TempDir(), rootID: "root", taskID: "task", planID: "plan"}
			result, err := output.Run(context.Background(), "node", "/bin/sh -s", []byte("stdin is not evidence"))
			if !reflect.DeepEqual(result, runner.result) || err != runner.err || output.saveErr != nil || runner.calls != 1 {
				t.Fatal("private capture changed/repeated the Run")
			}
			var metadata struct {
				ExitCode       *int   `json:"exit_code"`
				TransportError string `json:"transport_error"`
			}
			raw, readErr := os.ReadFile(filepath.Join(output.directory, "result.json"))
			if readErr != nil {
				t.Fatal(readErr)
			}
			if json.Unmarshal(raw, &metadata) != nil || (metadata.ExitCode == nil) != (test.err != nil) || strings.Contains(string(raw), "stdin is not evidence") {
				t.Fatal("exit knowledge or stdin privacy differs")
			}
			for name, want := range map[string][]byte{"stdout": runner.result.Stdout, "stderr": runner.result.Stderr} {
				got, err := os.ReadFile(filepath.Join(output.directory, name))
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatal("raw bytes differ")
				}
			}
		})
	}
}

type ddSavedNode struct {
	node  nodes.Node
	trust nodes.SSHTrustSnapshot
}

func (n ddSavedNode) Get(context.Context, string) (nodes.Node, error) { return n.node, nil }
func (n ddSavedNode) ReadSSHTrust(context.Context, string) (nodes.SSHTrustSnapshot, error) {
	return n.trust, nil
}

type ddReadFailure struct {
	err                  error
	cancel               context.CancelFunc
	reads, closes, other int
}

func (r *ddReadFailure) Run(_ context.Context, _ string, command string, stdin []byte) (sshtransport.CommandResult, error) {
	if command != "/bin/sh -s" || !strings.Contains(string(stdin), "XUI_DD_TARGET") {
		r.other++
		return sshtransport.CommandResult{}, errors.New("unexpected command")
	}
	r.reads++
	if r.cancel != nil {
		r.cancel()
	}
	return sshtransport.CommandResult{}, r.err
}
func (r *ddReadFailure) CloseConnection(string) error { r.closes++; return nil }
func (r *ddReadFailure) Download(context.Context, string, string, string) (sshtransport.TransferResult, error) {
	r.other++
	return sshtransport.TransferResult{}, errors.New("unexpected download")
}

func ddUnchangedTrust() ddSavedNode {
	node := nodes.Node{ID: "saved-node", Host: "saved.invalid", SSHPort: 22, CredentialID: "saved-credential"}
	endpoint := nodes.NodeEndpoint(node)
	return ddSavedNode{node: node, trust: nodes.SSHTrustSnapshot{Endpoint: endpoint, TrustEndpoint: endpoint, CredentialID: node.CredentialID, Algorithm: "ssh-ed25519", Key: "old-public-key", Version: "1", Confirmed: true}}
}

func TestDDTrustRequiredStopsWaitWithUnchangedConfirmedSnapshot(t *testing.T) {
	saved := ddUnchangedTrust()
	required := &nodes.SSHTrustRequired{NodeID: saved.node.ID, Observed: nodes.HostKeyCandidate{Endpoint: saved.trust.Endpoint, Algorithm: "ssh-ed25519", Fingerprint: "SHA256:changed"}}
	transport := &ddReadFailure{err: fmt.Errorf("SSH Run: %w", required)}
	root := strings.Repeat("a", 32)
	store := &classificationStore{tasks: map[string]contracttask.Task{root: {ID: root, Kind: TaskKind, Status: contracttask.StatusRunning}}}
	s := &Service{directory: t.TempDir(), nodes: saved, trust: saved, transport: transport, store: store}
	path, err := s.recordPath(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	// Arrange already-recorded facts at wait-system. No installer is run; the
	// saved trust remains confirmed exactly as the real changed-key store does.
	r := &record{RootTaskID: root, LatestTaskID: root, InstallationID: strings.Repeat("b", 32), Initial: bootstrap.Plan{NodeID: saved.node.ID}, Trust: saved.trust, FinalPath: "already-preserved-final",
		Result: Result{RootTaskID: root, NodeID: saved.node.ID, InstallationID: strings.Repeat("b", 32), Target: Target{NodeID: saved.node.ID, Endpoint: saved.trust.Endpoint, CredentialID: saved.node.CredentialID, Disk: "/dev/vda"},
			Attempts: Attempts{Capture: Step{Attempted: true, Completed: true}, Freeze: Step{Attempted: true, Completed: true}, Prepare: Step{Attempted: true, Outcome: "unknown"}}}}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	err = s.execute(ctx, admission{plan: r, resume: true})
	var cause *nodes.SSHTrustRequired
	if !errors.As(err, &cause) || cause != required || ctx.Err() != nil {
		t.Fatalf("known trust requirement did not return before the wait: %v", err)
	}
	if transport.reads != 1 || transport.closes != 0 || transport.other != 0 || saved.trust != r.Trust {
		t.Fatalf("wait continued or mutated: reads=%d closes=%d other=%d", transport.reads, transport.closes, transport.other)
	}
	var result Result
	if err := json.Unmarshal(store.tasks[root].Payload, &result); err != nil {
		t.Fatal(err)
	}
	if result.ErrorCode != "dd.trust_confirmation_required" || result.Continuation != "explicit_confirmation_required" || result.Outcome != "unknown" || result.Phase != "wait-system" || result.Attempts.Prepare.Outcome != "unknown" {
		t.Fatalf("original Task lost its trust handoff or unknown history: %+v", result)
	}
	t.Log("typed trust-required preserved; old confirmed snapshot unchanged; one read, zero polling/other commands; original Task explicitly handed back")
}

func TestDDTemporaryUnreachableRetainsBoundedWait(t *testing.T) {
	saved := ddUnchangedTrust()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	transport := &ddReadFailure{err: errors.New("temporary endpoint unreachable"), cancel: cancel}
	s := &Service{nodes: saved, trust: saved, transport: transport}
	r := &record{Trust: saved.trust, Result: Result{NodeID: saved.node.ID, Target: Target{NodeID: saved.node.ID, Endpoint: saved.trust.Endpoint, CredentialID: saved.node.CredentialID, Disk: "/dev/vda"}}}
	_, err := s.waitFinalSystem(ctx, r)
	var required *nodes.SSHTrustRequired
	if !errors.Is(err, context.Canceled) || errors.As(err, &required) || transport.reads != 1 || transport.closes != 1 || transport.other != 0 {
		t.Fatalf("temporary failure stopped outside the original bounded wait: %v reads=%d closes=%d other=%d", err, transport.reads, transport.closes, transport.other)
	}
}

func runDDResumeProof(t *testing.T, f *ddPreCLIProof) (contracttask.Task, Result) {
	t.Helper()
	ctx := context.Background()
	next, err := f.service.ResumeDDTask(ctx, f.originalPrevious.ID, ResumeOptions{Confirm: true})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-f.entered:
	case <-time.After(3 * time.Second):
		t.Fatal("resumed Task did not enter the real Dispatcher")
	}
	close(f.proceed)
	select {
	case <-f.finished:
	case <-time.After(3 * time.Second):
		t.Fatal("resumed Task did not finish")
	}
	f.dispatcher.Shutdown()
	f.stopped = true
	actual, err := f.store.Get(ctx, next.ID)
	if err != nil {
		t.Fatal(err)
	}
	var result Result
	if err := json.Unmarshal(actual.Payload, &result); err != nil {
		t.Fatal(err)
	}
	return actual, result
}

func TestDDResumeReconfirmsFinalBoot(t *testing.T) {
	f := newDDPreCLIProof(t)
	// The persisted previous Task/plan still records final-boot. Only the
	// external Node fixture has rebooted within the same installation.
	f.r.Result.FinalSystem.BootID = "next-final-boot"
	actual, result := runDDResumeProof(t, f)
	if result.FinalSystem == nil || result.FinalSystem.BootID != "next-final-boot" || result.ErrorCode != "dd.bootstrap_not_complete" || result.BootstrapContinuation == nil || !result.BootstrapContinuation.Attempt.Attempted || f.remote.runs != 1 {
		t.Fatalf("explicit continuation did not re-confirm the final system before Bootstrap: task=%s result=%+v", actual.Status, result)
	}
	f.assertHistory()
	t.Log("new explicit Resume -> pending -> execute re-confirmed the same installation's new boot; original Task/Bootstrap history retained; one inline Bootstrap Run")
}

func TestDDResumeRejectsBootChangeWithinExecution(t *testing.T) {
	f := newDDPreCLIProof(t)
	// Known completed operations are skipped. The external Node reboots just
	// after its late marker is read, before this window's final verification.
	f.r.Result.Attempts.Bootstrap = f.r.Result.Attempts.Prepare
	f.r.Result.Attempts.Restore = f.r.Result.Attempts.Prepare
	f.r.Result.Phase = "verify"
	if err := f.service.save(context.Background(), f.r, 90); err != nil {
		t.Fatal(err)
	}
	f.originalPrevious, _ = f.store.Get(context.Background(), f.r.LatestTaskID)
	f.remote.bootAfterMarker = "changed-within-window"
	actual, result := runDDResumeProof(t, f)
	if actual.Status != contracttask.StatusFailed || result.Phase != "verify" || result.ErrorCode != "dd.verification_not_complete" || result.FinalSystem.BootID != "final-boot" || f.remote.runs != 0 || f.remote.other != 0 {
		t.Fatalf("verification accepted a different boot or replayed a completed operation: %+v", result)
	}
	f.assertHistory()
	t.Log("boot changed after this execution window's first confirmation; verify rejected it before restore-receipt/telemetry reads, with no completed operation replay")
}
