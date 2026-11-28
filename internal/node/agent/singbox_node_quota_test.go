//go:build linux

package agent

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/state/core"
)

func TestSingBoxAgentPersistsNodeQuotaWithoutClaimingEnforcement(t *testing.T) {
	root, err := os.MkdirTemp(os.TempDir(), "sbq-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	dbPath, socketPath := filepath.Join(root, "state.db"), filepath.Join(root, "agent.sock")
	db, err := core.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := core.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	const nodeID = "sing-managed-node"
	meta := core.NewMetaRepository(db)
	if err := meta.SetMeta(core.NodeIDMetaKey, nodeID); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- RunAgent(ctx, AgentConfig{StateDBPath: dbPath, IPCSocketPath: socketPath,
			Core: AgentCoreConfig{Type: "sing-box", APIAddress: "127.0.0.1:19090"}})
	}()
	defer func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(3 * time.Second):
			t.Error("Agent did not stop")
		}
	}()
	waitForAgentSocket(t, socketPath)

	mode := trafficpolicy.NodeUsageModeOutboundOnly
	const quota = int64(9007199254741773)
	policyID := trafficpolicy.NodeQuotaContentID(quota, mode, nil)
	request := trafficpolicy.NodeQuotaRequest{ReceivedNodeQuota: trafficpolicy.ReceivedNodeQuota{
		PolicyID: policyID, NodeQuotaBytes: quota, NodeUsageMode: mode, ResetPolicyPresent: true,
	}}
	send := func(target string) trafficpolicy.NodeQuotaResponse {
		t.Helper()
		request.NodeID = target
		payload, err := json.Marshal(request)
		if err != nil {
			t.Fatal(err)
		}
		conn, err := net.Dial("unix", socketPath)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		if err := json.NewEncoder(conn).Encode(command.CommandRequest{SchemaVersion: command.SchemaVersionV1,
			RequestID: "managed-quota", Command: trafficpolicy.NodeQuotaCommand, Payload: payload}); err != nil {
			t.Fatal(err)
		}
		raw, err := bufio.NewReader(conn).ReadBytes('\n')
		if err != nil {
			t.Fatal(err)
		}
		var envelope command.CommandResponse
		var receipt trafficpolicy.NodeQuotaResponse
		if json.Unmarshal(raw, &envelope) != nil || envelope.OK || envelope.RequestID != "managed-quota" ||
			envelope.Error == nil || envelope.Error.Code != "node.policy_apply_failed" ||
			json.Unmarshal(envelope.Data, &receipt) != nil || receipt.NodeID != target || receipt.PolicyID != policyID ||
			receipt.Applicability != "unknown" || receipt.Enforcement != nil || receipt.Recovery != nil {
			t.Fatalf("unexpected quota response: %s", bytes.TrimSpace(raw))
		}
		return receipt
	}
	if got := send("another-node"); got.Saved || got.Execution != "error" || got.FailurePhase != "save" {
		t.Fatalf("wrong-target receipt: %+v", got)
	}
	if _, err := meta.GetMeta("traffic.node_quota"); !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("wrong-target request modified state: %v", err)
	}
	if got := send(nodeID); !got.Saved || got.Execution != "unavailable" || got.FailurePhase != "accounting" {
		t.Fatalf("received quota without persistent accounting: %+v", got)
	}
	raw, err := meta.GetMeta("traffic.node_quota")
	if err != nil {
		t.Fatal(err)
	}
	persisted, err := trafficpolicy.DecodeReceivedNodeQuota([]byte(raw))
	if err != nil || persisted != request.ReceivedNodeQuota {
		t.Fatalf("persisted quota = %+v, err = %v", persisted, err)
	}
}
