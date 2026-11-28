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
	send := func(name string, payload any) command.CommandResponse {
		t.Helper()
		body, err := json.Marshal(payload)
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
			RequestID: "managed-policy", Command: name, Payload: body}); err != nil {
			t.Fatal(err)
		}
		raw, err := bufio.NewReader(conn).ReadBytes('\n')
		if err != nil {
			t.Fatal(err)
		}
		var envelope command.CommandResponse
		if err := json.Unmarshal(raw, &envelope); err != nil || envelope.RequestID != "managed-policy" {
			t.Fatalf("unexpected command response: %s", bytes.TrimSpace(raw))
		}
		return envelope
	}
	sendQuota := func(target string) trafficpolicy.NodeQuotaResponse {
		t.Helper()
		request.NodeID = target
		envelope := send(trafficpolicy.NodeQuotaCommand, request)
		var receipt trafficpolicy.NodeQuotaResponse
		if envelope.OK || envelope.Error == nil || envelope.Error.Code != "node.policy_apply_failed" ||
			json.Unmarshal(envelope.Data, &receipt) != nil || receipt.NodeID != target || receipt.PolicyID != policyID ||
			receipt.Applicability != "unknown" || receipt.Enforcement != nil || receipt.Recovery != nil {
			t.Fatalf("unexpected quota envelope: %+v, receipt: %+v", envelope, receipt)
		}
		return receipt
	}
	if got := sendQuota("another-node"); got.Saved || got.Execution != "error" || got.FailurePhase != "save" {
		t.Fatalf("wrong-target receipt: %+v", got)
	}
	if _, err := meta.GetMeta("traffic.node_quota"); !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("wrong-target request modified state: %v", err)
	}
	if got := sendQuota(nodeID); !got.Saved || got.Execution != "unavailable" || got.FailurePhase != "accounting" {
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

	t.Run("client eligibility", func(t *testing.T) {
		expiry := time.Date(2030, 1, 23, 2, 17, 19, 123456789, time.UTC)
		eligible := trafficpolicy.ClientEligibility{ClientID: "stable-client", Eligible: true, ExpiresAt: &expiry}
		received := trafficpolicy.ReceivedEligibility{
			ClientID: eligible.ClientID, PolicyID: trafficpolicy.EligibilityContentID(eligible),
			Eligible: eligible.Eligible, ExpiresAt: eligible.ExpiresAt,
		}
		const key = "traffic.eligibility.737461626c652d636c69656e74"
		sendEligibility := func(target string) trafficpolicy.EligibilityResponse {
			t.Helper()
			request := trafficpolicy.EligibilityRequest{NodeID: target, ReceivedEligibility: received}
			envelope := send(trafficpolicy.EligibilityCommand, request)
			var receipt trafficpolicy.EligibilityResponse
			if envelope.OK || envelope.Error == nil || envelope.Error.Code != "node.eligibility_apply_failed" ||
				json.Unmarshal(envelope.Data, &receipt) != nil || receipt.NodeID != target ||
				receipt.ClientID != received.ClientID || receipt.PolicyID != received.PolicyID ||
				receipt.Applicability != "unknown" || receipt.Enforcement != nil || receipt.Recovery != nil {
				t.Fatalf("unexpected eligibility envelope: %+v, receipt: %+v", envelope, receipt)
			}
			return receipt
		}
		if got := sendEligibility("another-node"); got.Saved || got.Execution != "error" || got.FailurePhase != "save" {
			t.Fatalf("wrong-target eligibility receipt: %+v", got)
		}
		if _, err := meta.GetMeta(key); !errors.Is(err, derrors.ErrNotFound) {
			t.Fatalf("wrong-target eligibility modified state: %v", err)
		}
		if got := sendEligibility(nodeID); !got.Saved || got.Execution != "unavailable" || got.FailurePhase != "accounting" {
			t.Fatalf("eligibility without persistent accounting: %+v", got)
		}
		raw, err := meta.GetMeta(key)
		if err != nil {
			t.Fatal(err)
		}
		persisted, err := trafficpolicy.DecodeReceivedEligibility([]byte(raw))
		if err != nil || persisted.ClientID != received.ClientID || persisted.PolicyID != received.PolicyID ||
			!persisted.Eligible || persisted.Reason != "" || persisted.ExpiresAt == nil || !persisted.ExpiresAt.Equal(expiry) {
			t.Fatalf("persisted eligibility = %+v, err = %v", persisted, err)
		}
	})
}
