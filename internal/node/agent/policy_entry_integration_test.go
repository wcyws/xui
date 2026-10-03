//go:build linux

package agent_test

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/agent"
	"github.com/wcyws/xui/internal/node/install"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
)

func TestPolicyEntryPublicOwnerAndEffective(t *testing.T) {
	root := t.TempDir()
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "state.db")
	socket := filepath.Join(root, "a")
	r := install.NewBootstrapper().InitNode(install.InitNodeConfig{NodeID: "node-a", Root: root, StateDBPath: path, AgentBinary: "/bin/true", DryRun: true})
	if r.IsErr() {
		t.Fatal(r.Err())
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- agent.RunAgent(ctx, agent.AgentConfig{StateDBPath: path, IPCSocketPath: socket}) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(5 * time.Second):
			t.Error("Agent failed to drain")
		}
	})
	pushWait(t, func() bool {
		c, err := net.Dial("unix", socket)
		if err == nil {
			c.Close()
		}
		return err == nil
	})
	request := trafficpolicy.NodeQuotaRequest{NodeID: "node-a", ReceivedNodeQuota: trafficpolicy.ReceivedNodeQuota{NodeQuotaBytes: 17, NodeUsageMode: trafficpolicy.NodeUsageModeOutboundOnly, PolicyID: trafficpolicy.NodeQuotaContentID(17, trafficpolicy.NodeUsageModeOutboundOnly)}}
	call := func(raw []byte) command.CommandResponse {
		t.Helper()
		c, err := net.Dial("unix", socket)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		_ = c.SetDeadline(time.Now().Add(5 * time.Second))
		req := command.CommandRequest{SchemaVersion: command.SchemaVersionV1, RequestID: "policy-test", Command: trafficpolicy.NodeQuotaCommand, Payload: raw}
		if err := json.NewEncoder(c).Encode(req); err != nil {
			t.Fatal(err)
		}
		line, err := bufio.NewReader(c).ReadBytes('\n')
		if err != nil {
			t.Fatal(err)
		}
		var response command.CommandResponse
		if err := json.Unmarshal(line, &response); err != nil {
			t.Fatal(err)
		}
		return response
	}
	raw, _ := json.Marshal(request)
	response := call(raw)
	var receipt trafficpolicy.NodeQuotaResponse
	if err := json.Unmarshal(response.Data, &receipt); err != nil {
		t.Fatal(err)
	}
	if response.OK || !receipt.Saved || receipt.Execution != "unavailable" || receipt.Applicability != "unknown" || receipt.FailurePhase != "source" {
		t.Fatalf("no-source receipt %+v", receipt)
	}
	db, err := statecore.OpenStateDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := statepolicy.NewEligibilityStore(statecore.NewMetaRepository(db), statepolicy.NewRepository(db))
	quota := int64(100)
	seed := trafficpolicy.TrafficPolicyDocument{NodeUsageMode: trafficpolicy.NodeUsageModeSumInOut, NodeQuotaBytes: &quota, ClientEligibilities: []trafficpolicy.ClientEligibility{}, InboundMemberships: []trafficpolicy.InboundMembership{}}
	effective, err := store.ResolveEligibility(ctx, seed)
	if err != nil {
		t.Fatal(err)
	}
	if *effective.NodeQuotaBytes != 17 || effective.NodeUsageMode != trafficpolicy.NodeUsageModeOutboundOnly || *seed.NodeQuotaBytes != 100 {
		t.Fatal("independent A did not override valid raw seed")
	}
	seed.NodeUsageMode = "invalid"
	if _, err := store.ResolveEligibility(ctx, seed); err == nil {
		t.Fatal("independent A rescued invalid raw")
	}
	request.NodeID = "wrong-node"
	raw, _ = json.Marshal(request)
	response = call(raw)
	if response.OK {
		t.Fatal("wrong target saved")
	}
	var wrong trafficpolicy.NodeQuotaResponse
	_ = json.Unmarshal(response.Data, &wrong)
	if wrong.Saved {
		t.Fatal("wrong target mutated")
	}
	raw = []byte(`{"node_id":"node-a","policy_id":"bad","node_quota_bytes":0,"node_usage_mode":"sum_in_out"}`)
	if call(raw).OK {
		t.Fatal("invalid content accepted")
	}
}
