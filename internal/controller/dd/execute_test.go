package dd

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/command"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	contracttraffic "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/controller/backup"
	"github.com/wcyws/xui/internal/controller/bootstrap"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/tasks"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/events"
	"github.com/wcyws/xui/internal/node/metrics"
	nodeslots "github.com/wcyws/xui/internal/node/slots"
	nodecore "github.com/wcyws/xui/internal/node/state/core"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	"golang.org/x/crypto/ssh"
)

// These explicit inputs reuse the saved production receipt/snapshot and a
// drained Controller DB. Only the DB copy is writable. SSH is confined to a
// loopback peer serving those bytes; every mutating command is rejected.
func TestDDVerifyOnlyResumeOriginalRestore(t *testing.T) {
	paths := []string{"XUI_DD_RESTORE_RECORD", "XUI_DD_RESTORE_SNAPSHOT", "XUI_DD_RESTORE_FACTS", "XUI_DD_RESTORE_DATABASE"}
	inputs := make([][]byte, len(paths))
	for i, name := range paths {
		path := os.Getenv(name)
		if path == "" {
			t.Skip("requires explicitly supplied original Restore evidence and isolated DB input")
		}
		var err error
		inputs[i], err = os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, which := range []string{"saved-complete", "startup-queued", "startup-running", "startup-outcome-differ", "startup-error-code-differ", "startup-continuation-differ", "startup-association-differ", "startup-restore-differ", "receipt-association", "enforcement-partial", "same-pid-new-core", "reused-agent", "source-changed", "observation-changed", "recovery-basis-changed", "public-private-differ"} {
		t.Run(which, func(t *testing.T) {
			startup := strings.HasPrefix(which, "startup-")
			startupTampered := startup && strings.HasSuffix(which, "-differ")
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			var r record
			if err := json.Unmarshal(inputs[0], &r); err != nil || r.Restore == nil || r.Restore.Installed == nil {
				t.Fatal("original installed receipt required", err)
			}
			receipt := *r.Restore.Installed
			facts := strings.Split(strings.TrimSpace(string(inputs[2])), "\t")
			if len(facts) != 8 || facts[0] != "XUI_DD_RESTORED" {
				t.Fatal("original read-only process facts required")
			}
			var snapshot map[string]any
			if err := json.Unmarshal(inputs[1], &snapshot); err != nil {
				t.Fatal(err)
			}
			switch which {
			case "receipt-association":
				receipt.RestoreID = strings.Repeat("f", 32)
			case "enforcement-partial":
				receipt.EnforcementComplete = false
			case "same-pid-new-core":
				facts[5] = "99999999"
			case "reused-agent":
				facts[3] = "99999999"
			case "source-changed":
				facts[6] = strings.Repeat("0", 64)
			case "recovery-basis-changed":
				snapshot["data"].(map[string]any)["traffic"].(map[string]any)["value"].(map[string]any)["recovery"].(map[string]any)["restore_id"] = strings.Repeat("f", 32)
			}
			snapshotRaw, _ := json.Marshal(snapshot)
			receiptRaw, _ := json.Marshal(receipt)
			response, _ := json.Marshal(command.CommandResponse{Type: command.ResponseType, RequestID: "saved-original-restore", OK: true, Data: receiptRaw})
			reads, remoteCalls := 0, 0
			peer := ddRestoreReadPeer(t, r.Result.NodeID, func(cmd string, stdin []byte) ([]byte, error) {
				remoteCalls++
				switch {
				case cmd == "xnode state status --json --id "+shellQuote(r.RootTaskID):
					return response, nil
				case cmd == "xnode snapshot --json":
					return snapshotRaw, nil
				case cmd == "cat /var/lib/xui/dd-installation.json":
					return json.Marshal(installationMarker{InstallationID: r.InstallationID, NodeID: r.Result.NodeID, OSVersion: r.Result.FinalSystem.OSVersion, Architecture: r.Result.FinalSystem.Architecture, Disk: r.Result.Target.Disk, InstallerCommit: InstallerCommit})
				case cmd == "/bin/sh -s" && strings.Contains(string(stdin), "XUI_DD_TARGET"):
					system, target := r.Result.FinalSystem, r.Result.Target
					return []byte(fmt.Sprintf("XUI_DD_TARGET\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", system.OSVersion, system.Architecture, system.Disk, target.DiskID, target.RootDevice, system.BootID, target.Firmware)), nil
				case cmd == "/bin/sh -s" && strings.Contains(string(stdin), "XUI_DD_RESTORED"):
					reads++
					if which == "observation-changed" && reads == 2 {
						facts[7] = strings.Repeat("1", 64)
					}
					return []byte(strings.Join(facts, "\t") + "\n"), nil
				default:
					t.Errorf("verification attempted a forbidden command: %s", cmd)
					return nil, errors.New("only original read operations are allowed")
				}
			})
			dir := t.TempDir()
			database := filepath.Join(dir, "controller.db")
			if err := os.WriteFile(database, inputs[3], 0600); err != nil {
				t.Fatal(err)
			}
			db, err := sql.Open("sqlite", database)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			db.SetMaxOpenConns(1)
			tx := storecore.NewTransactor(db)
			store := storetasks.NewRepository(db, tx)
			oldTasks, err := store.List(ctx, contracttask.TaskFilter{})
			if err != nil {
				t.Fatal(err)
			}
			savedNode := ddSavedNode{node: nodes.Node{ID: r.Result.NodeID, Host: "10.1.2.22", SSHPort: 22, CredentialID: r.Result.Target.CredentialID}, trust: r.Trust}
			registry := tasks.NewHandlerRegistry()
			dispatcher := tasks.NewDispatcher(tasks.NewTaskRunner(store, registry))
			policy := storetraffic.NewRepository(db)
			recovery := backup.NewNodeRecoveryService(db, storenodes.NewRepository(db, tx), storeclients.NewRepository(db, tx), peer, nil, traffic.NewClientEligibilityService(policy, storetraffic.NewContributionRepository(db)), nil, store, dispatcher)
			service, err := NewService(db, savedNode, nil, savedNode, &ddPreCLIRelease{value: r.Initial.Release}, peer, nil, recovery, tasks.NewTaskCreator(store), store, dispatcher)
			if err != nil {
				t.Fatal(err)
			}
			path, _ := service.recordPath(r.RootTaskID)
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			if which == "public-private-differ" {
				r.Result.Restore.Installed.CoreBootID = "3584:99999999"
			}
			if err := events.WriteJSON(path, r); err != nil {
				t.Fatal(err)
			}
			staleTaskID := r.LatestTaskID
			if startup {
				// Keep the original admission durably queued without invoking
				// its handler, then discard that process's in-memory state.
				dispatcher.Start(ctx)
				queued, err := service.ResumeDDTask(ctx, r.LatestTaskID, ResumeOptions{Confirm: true})
				dispatcher.Shutdown()
				if err != nil || queued.Status != contracttask.StatusQueued {
					t.Fatal("initial verify-only admission must remain queued", err)
				}
				queued, err = store.Get(ctx, queued.ID)
				if err != nil || queued.Status != contracttask.StatusQueued {
					t.Fatal("the old process executed the interrupted admission", err)
				}
				if which == "startup-running" {
					// The TaskRunner may have persisted running immediately
					// before the process dies and HandleTask can execute.
					if _, err := store.UpdateStatus(ctx, queued.ID, contracttask.StatusRunning, queued.Phase, queued.Progress); err != nil {
						t.Fatal(err)
					}
				}
				persisted, err := service.readRecord(r.RootTaskID)
				if err != nil {
					t.Fatal(err)
				}
				r = *persisted
				// A process restart loses both the old Dispatcher and pending.
				registry = tasks.NewHandlerRegistry()
				dispatcher = tasks.NewDispatcher(tasks.NewTaskRunner(store, registry))
				service, err = NewService(db, savedNode, nil, savedNode, &ddPreCLIRelease{value: r.Initial.Release}, peer, nil, recovery, tasks.NewTaskCreator(store), store, dispatcher)
				if err != nil {
					t.Fatal(err)
				}
			}
			privateBefore, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			callsBeforeReopen := remoteCalls
			if err := service.RecoverInterrupted(ctx); err != nil || remoteCalls != callsBeforeReopen {
				t.Fatal("reopen must only classify history", err)
			}
			if _, err := store.Get(ctx, r.LatestTaskID); err != nil || remoteCalls != callsBeforeReopen {
				t.Fatal("GET must not execute verification", err)
			}
			privateAfter, err := os.ReadFile(path)
			if err != nil || string(privateAfter) != string(privateBefore) {
				t.Fatal("local startup classification changed the private record", err)
			}
			if startup {
				classified, err := store.Get(ctx, r.LatestTaskID)
				var value Result
				if err != nil || classified.Status != contracttask.StatusFailed || json.Unmarshal(classified.Payload, &value) != nil || value.Outcome != "unknown" || value.ErrorCode != "dd.process_interrupted" || value.Continuation != "explicit_confirmation_required" {
					t.Fatal("startup must retain an explicitly interrupted original Task", err)
				}
				if _, ok := service.pending.Load(classified.ID); ok {
					t.Fatal("startup reconstructed an admission")
				}
				if _, err := service.ResumeDDTask(ctx, staleTaskID, ResumeOptions{Confirm: true}); err == nil || remoteCalls != callsBeforeReopen {
					t.Fatal("an old failed Task bypassed the latest association", err)
				}
				switch which {
				case "startup-outcome-differ":
					value.Outcome = "complete"
				case "startup-error-code-differ":
					value.ErrorCode = "dd.restore_original_unknown"
				case "startup-continuation-differ":
					value.Continuation = "complete"
				case "startup-association-differ":
					value.PreviousTaskID = strings.Repeat("f", 32)
				case "startup-restore-differ":
					value.Restore.Installed.CoreBootID = "3584:99999999"
				}
				if startupTampered {
					raw, err := json.Marshal(value)
					if err != nil {
						t.Fatal(err)
					}
					if err := store.UpdatePayload(ctx, classified.ID, raw, classified.Phase, classified.Progress); err != nil {
						t.Fatal(err)
					}
					classified, err = store.Get(ctx, classified.ID)
					if err != nil {
						t.Fatal(err)
					}
				}
				oldTasks = append(oldTasks, classified)
			}
			assertOldTasks := func() {
				t.Helper()
				for _, before := range oldTasks {
					after, err := store.Get(context.Background(), before.ID)
					if err != nil || !reflect.DeepEqual(after, before) {
						t.Fatal("old Task history changed", err)
					}
				}
			}
			done := make(chan struct{})
			if err := registry.RegisterHandler(TaskKind, func(ctx context.Context, task contracttask.Task) error {
				defer close(done)
				return service.HandleTask(ctx, task)
			}); err != nil {
				t.Fatal(err)
			}
			dispatcher.Start(ctx)
			defer dispatcher.Shutdown()
			next, err := service.ResumeDDTask(ctx, r.LatestTaskID, ResumeOptions{Confirm: true})
			if which == "public-private-differ" || startupTampered {
				if err == nil {
					t.Fatal("different public/private completed Restore admitted")
				}
				assertOldTasks()
				unchanged, readErr := os.ReadFile(path)
				if readErr != nil || string(unchanged) != string(privateAfter) || remoteCalls != callsBeforeReopen {
					t.Fatal("rejected payload changed private history or reached a provider", readErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			select {
			case <-done:
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			dispatcher.Shutdown()
			actual, err := store.Get(context.Background(), next.ID)
			if err != nil {
				t.Fatal(err)
			}
			var result Result
			if err := json.Unmarshal(actual.Payload, &result); err != nil {
				t.Fatal(err)
			}
			if result.RootTaskID != r.RootTaskID || result.PreviousTaskID != r.LatestTaskID {
				t.Fatal("new observation Task lost its original association")
			}
			if which == "saved-complete" || which == "startup-queued" || which == "startup-running" {
				if actual.Status != contracttask.StatusSuccess || result.Outcome != "complete" || result.Verification == nil || result.Verification.RequestID != snapshot["request_id"] || result.Verification.CoreBootID != receipt.CoreBootID {
					t.Fatalf("original complete Restore rejected: status=%s code=%s", actual.Status, result.ErrorCode)
				}
				raw, err := os.ReadFile(filepath.Join(filepath.Dir(path), "verification-"+next.ID, "run-2", "stdout"))
				if err != nil || string(raw) != string(snapshotRaw) {
					t.Fatal("original runtime_confirmation bytes were not preserved", err)
				}
			} else if actual.Status != contracttask.StatusFailed || result.ErrorCode != "dd.verification_not_complete" {
				t.Fatalf("invalid Restore observation accepted: status=%s code=%s", actual.Status, result.ErrorCode)
			}
			assertOldTasks()
			retained, err := service.readRecord(r.RootTaskID)
			if err != nil || !reflect.DeepEqual(retained.Result.Attempts, r.Result.Attempts) || !reflect.DeepEqual(retained.Bootstrap, r.Bootstrap) || !reflect.DeepEqual(retained.BootstrapContinuation, r.BootstrapContinuation) || !reflect.DeepEqual(retained.ManagementConfirmation, r.ManagementConfirmation) || !reflect.DeepEqual(retained.Restore, r.Restore) {
				t.Fatal("original attempt/Bootstrap/management/Restore history changed", err)
			}
			t.Logf("original receipt/snapshot via Resume -> pending -> Dispatcher; case=%s status=%s; old %d Tasks retained; allowed reads only", which, actual.Status, len(oldTasks))
		})
	}
}

type ddRestorePeerIdentity struct{ ddSavedNode }

func (p ddRestorePeerIdentity) ResolveAuth(context.Context, credentials.CredentialRef) (credentials.AuthMaterial, error) {
	return credentials.AuthMaterial{Username: "root", Password: []byte("isolated-restore-fixture")}, nil
}
func (p ddRestorePeerIdentity) SaveHostKey(_ context.Context, record nodes.HostKeyRecord) (nodes.HostKeyObservation, error) {
	if string(record.MarshaledPublicKey) != p.trust.Key {
		return nodes.HostKeyObservation{}, errors.New("fixture host key differs")
	}
	return nodes.HostKeyObservation{Change: nodes.HostKeyUnchanged}, nil
}

// Reuse the existing production-test SSH session protocol, with no SFTP or
// mutation cases. The saved command bytes exercise the real manager/parsers.
func ddRestoreReadPeer(t *testing.T, nodeID string, run func(string, []byte) ([]byte, error)) *sshtransport.ConnectionManager {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	config := &ssh.ServerConfig{PasswordCallback: func(_ ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
		if string(password) != "isolated-restore-fixture" {
			return nil, errors.New("wrong fixture credential")
		}
		return nil, nil
	}}
	config.AddHostKey(signer)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				_, channels, requests, err := ssh.NewServerConn(conn, config)
				if err != nil {
					return
				}
				go ssh.DiscardRequests(requests)
				for next := range channels {
					if next.ChannelType() != "session" {
						next.Reject(ssh.UnknownChannelType, "read-only session")
						continue
					}
					ch, requests, err := next.Accept()
					if err != nil {
						return
					}
					go func() {
						defer ch.Close()
						for req := range requests {
							if req.Type != "exec" {
								req.Reply(false, nil)
								continue
							}
							var p struct{ Command string }
							if ssh.Unmarshal(req.Payload, &p) != nil {
								return
							}
							req.Reply(true, nil)
							stdin, _ := io.ReadAll(ch)
							raw, runErr := run(p.Command, stdin)
							ch.Write(raw)
							status := uint32(0)
							if runErr != nil {
								status = 1
								io.WriteString(ch.Stderr(), runErr.Error())
							}
							ch.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{status}))
							return
						}
					}()
				}
			}()
		}
	}()
	host, port, _ := net.SplitHostPort(listener.Addr().String())
	number, _ := strconv.Atoi(port)
	identity := ddRestorePeerIdentity{ddSavedNode{node: nodes.Node{ID: nodeID, Host: host, SSHPort: number, CredentialID: "isolated"}, trust: nodes.SSHTrustSnapshot{Endpoint: listener.Addr().String(), TrustEndpoint: listener.Addr().String(), CredentialID: "isolated", Algorithm: signer.PublicKey().Type(), Key: string(signer.PublicKey().Marshal()), Confirmed: true, Version: "1"}}}
	manager := sshtransport.NewConnectionManager(identity, identity, nodes.NewHostKeyProvider(identity), time.Second)
	t.Cleanup(func() { manager.Close() })
	return manager
}

func TestDDVerifyConsumesRealAppliedRunningState(t *testing.T) {
	for _, which := range []string{"applied", "restored-failed", "wrong-revision", "wrong-version", "runtime-error"} {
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
				CertificateAutonomy: &telemetry.NodeObservationSection[cert.AutonomyObservation]{Value: cert.AutonomyObservation{NodeID: "node"}},
				ManagementHealth:    &telemetry.NodeObservationSection[metrics.ManagementHealth]{Value: metrics.ManagementHealth{NodeID: "node", Health: command.AgentHealth{DBHealthy: true, CoreHealthy: true}}},
				RuntimeConfirmation: &telemetry.NodeObservationSection[metrics.RuntimeConfirmation]{Value: metrics.RuntimeConfirmation{NodeID: "node", ObservedAt: time.Now().UTC(), Reason: "window_invalid"}},
			}
			if which == "runtime-error" {
				cause := "runtime_confirmation.runtime_read_failed"
				snapshot.RuntimeConfirmation.Error = &cause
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
