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

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/bootstrap"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
)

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
