//go:build linux

package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"reflect"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/node/ipc/common"
	ipctelemetry "github.com/wcyws/xui/internal/node/ipc/telemetry"
	"github.com/wcyws/xui/internal/node/metrics"
)

func TestReadLiveRuntimeConfirmationCallsOnlyOwner(t *testing.T) {
	const nodeID = "live-node"
	for _, allowed := range []bool{true, false} {
		t.Run(fmt.Sprint(allowed), func(t *testing.T) {
			ctx := context.Background()
			want := confirmationFixture(nodeID, allowed)
			calls := 0
			handler := ipctelemetry.NewRuntimeConfirmationHandler(func(context.Context) (metrics.RuntimeConfirmation, error) {
				calls++
				return want, nil
			})
			registry := common.NewCommandRegistry()
			if err := registry.RegisterCommand(command.RuntimeConfirmationCommand, handler); err != nil {
				t.Fatal(err)
			}
			runner := observationRunner(func(gotCtx context.Context, gotNode, line string, stdin []byte) (sshtransport.CommandResult, error) {
				if gotCtx != ctx || gotNode != nodeID || line != runtimeConfirmationCLI || stdin != nil {
					t.Fatal("unexpected requested source", gotNode, line)
				}
				client, server := net.Pipe()
				defer client.Close()
				go func() { _ = registry.HandleCommand(server) }()
				request := command.CommandRequest{SchemaVersion: command.SchemaVersionV1, RequestID: "xnode-proof", Command: command.RuntimeConfirmationCommand, Payload: json.RawMessage(`{}`)}
				if err := json.NewEncoder(client).Encode(request); err != nil {
					return sshtransport.CommandResult{}, err
				}
				var raw json.RawMessage
				if err := json.NewDecoder(client).Decode(&raw); err != nil {
					return sshtransport.CommandResult{}, err
				}
				return sshtransport.CommandResult{Stdout: append(raw, '\n')}, nil
			})
			reader := NewNodeObservationReader(observationNodeFixture{}, runner)
			got, err := reader.ReadRuntimeConfirmation(ctx, nodeID)
			section := got.Observation.RuntimeConfirmation
			if err != nil || section == nil || section.Error != nil || !reflect.DeepEqual(section.Value, want) || calls != 1 || got.ReadAt.IsZero() || got.Observation.Raw != nil {
				t.Fatal("live confirmation differs from one native owner result", calls, err)
			}
		})
	}
}

func TestReadLiveRuntimeConfirmationRejectsMismatchAndFailures(t *testing.T) {
	value, err := json.Marshal(confirmationFixture("other-node", true))
	if err != nil {
		t.Fatal(err)
	}
	frame := []byte(fmt.Sprintf("{\"type\":\"response\",\"request_id\":\"xnode-proof\",\"ok\":true,\"data\":{\"runtime_confirmation\":{\"value\":%s,\"error\":null,\"duration_ns\":14}}}\n", value))
	for _, test := range []struct {
		name   string
		result sshtransport.CommandResult
		err    error
	}{
		{name: "wrong target", result: sshtransport.CommandResult{Stdout: frame}},
		{name: "truncated frame", result: sshtransport.CommandResult{Stdout: bytes.TrimSuffix(frame, []byte{'\n'})}},
		{name: "network", err: errors.New("unavailable")},
		{name: "possible exit", result: sshtransport.CommandResult{ExitCode: 1}, err: errors.New("exit not authenticated")},
	} {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			runner := observationRunner(func(context.Context, string, string, []byte) (sshtransport.CommandResult, error) {
				calls++
				return test.result, test.err
			})
			got, err := NewNodeObservationReader(observationNodeFixture{}, runner).ReadRuntimeConfirmation(context.Background(), "expected-node")
			if err == nil || calls != 1 || got.Observation.RuntimeConfirmation != nil {
				t.Fatal("unverified source was accepted or retried", calls, err)
			}
		})
	}
}

func TestRuntimeConfirmationUnavailableFrameRequiresExactRegistryMiss(t *testing.T) {
	frame := []byte(`{"type":"response","request_id":"xnode-proof","ok":false,"error":{"code":"node.ipc_command_not_found","message":"command is not registered","context":[{"key":"event","value":"COMMAND_NOT_FOUND"},{"key":"command","value":"runtime.confirmation"}]}}` + "\n")
	if !runtimeConfirmationUnavailableFrame(frame) {
		t.Fatal("original registry miss was not recognized")
	}
	for _, altered := range [][]byte{
		bytes.Replace(frame, []byte("runtime.confirmation"), []byte("snapshot"), 1),
		bytes.Replace(frame, []byte("node.ipc_command_not_found"), []byte("node.ipc_snapshot_request_invalid"), 1),
		bytes.TrimSuffix(frame, []byte{'\n'}),
	} {
		if runtimeConfirmationUnavailableFrame(altered) {
			t.Fatal("an unrelated response was treated as an unsupported command")
		}
	}
}

func confirmationFixture(nodeID string, allowed bool) metrics.RuntimeConfirmation {
	requested := metrics.RuntimeEligibility{ClientID: "proof-client", Eligible: allowed}
	decision := metrics.RuntimeDecision{Scope: metrics.RuntimeScope{Type: "client", ID: requested.ClientID}, Allowed: allowed}
	if !allowed {
		requested.Reason = "quota_exhausted"
		decision.Reason = requested.Reason
	}
	return metrics.RuntimeConfirmation{
		NodeID: nodeID, RevisionID: "applied-revision", CoreType: "xray", CoreVersion: "26.11.9", CoreBootID: "test-boot",
		Confirmed: true, ObservedAt: time.Date(2026, 11, 24, 17, 0, 0, 0, time.UTC),
		Limits: &metrics.RuntimeLimits{
			NodeUsageMode: trafficpolicy.NodeUsageModeSumInOut, NodeQuotaBytes: 11279, NodeCycleUsage: 4425,
			ClientEligibilities: []metrics.RuntimeEligibility{requested},
			Decisions: []metrics.RuntimeDecision{
				{Scope: metrics.RuntimeScope{Type: "node", ID: nodeID}, Allowed: true},
				{Scope: metrics.RuntimeScope{Type: "inbound", ID: "proof-inbound"}, Allowed: true},
				decision,
			},
		},
	}
}

type observationRunner func(context.Context, string, string, []byte) (sshtransport.CommandResult, error)

func (f observationRunner) Run(ctx context.Context, node, line string, input []byte) (sshtransport.CommandResult, error) {
	return f(ctx, node, line, input)
}

type observationNodeFixture struct{}

func (observationNodeFixture) Get(context.Context, string) (nodes.Node, error) {
	return nodes.Node{}, nil
}
