//go:build linux

package agent

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	"github.com/wcyws/xui/internal/node/state/core"
)

func TestSingBoxAgentServesCoreInstallReceipt(t *testing.T) {
	// Keep the socket path short, as in the other production Agent tests.
	root, err := os.MkdirTemp(os.TempDir(), "sbi-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	dbPath, socketPath := filepath.Join(root, "state.db"), filepath.Join(root, "agent.sock")
	db, err := core.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := core.MigrateStateDB(db); err != nil {
		db.Close()
		t.Fatal(err)
	}
	const nodeID = "sing-install-node"
	if err := core.NewMetaRepository(db).SetMeta(core.NodeIDMetaKey, nodeID); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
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
	plan, err := catalog.BuildInstallPlan(nodeID, catalog.SingBox, "1.14.4")
	if err != nil {
		t.Fatal(err)
	}
	// A missing archive exercises the real installer without writing to the
	// production Core directory, even if an official version is installed.
	payload, err := json.Marshal(map[string]any{"plan": plan, "archive": filepath.Join(root, "absent.tar.gz"), "architecture": runtime.GOARCH})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(command.CommandRequest{SchemaVersion: command.SchemaVersionV1, RequestID: "install-request", Command: "core.install", Payload: payload})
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
	if _, err := conn.Write(append(raw, '\n')); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		t.Fatal(err)
	}
	var response command.CommandResponse
	if err := json.Unmarshal(line, &response); err != nil {
		t.Fatal(err)
	}
	var receipt catalog.InstallReceipt
	if response.OK || response.RequestID != "install-request" || response.Error == nil ||
		response.Error.Code != "node.core_install_failed" || json.Unmarshal(response.Data, &receipt) != nil ||
		receipt.NodeID != nodeID || receipt.CoreType != "sing-box" || receipt.Version != "1.14.4" ||
		receipt.PlanID != plan.PlanID || receipt.Outcome != "failed" || receipt.Phase != "install" ||
		receipt.Installed != nil || receipt.ErrorCode == nil || *receipt.ErrorCode != "core_install_failed" {
		t.Fatalf("expected installer failure receipt through actual sing-box Agent: %s", line)
	}
}
