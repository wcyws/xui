//go:build linux

package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/xray"
	"github.com/wcyws/xui/internal/xraymodel"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

// This test isolates only systemctl. The official Core, RPC, InitNode DB/counter,
// canonical writer/reader, RunAgent and command transport are real. Actual
// systemd enable/start and installed permissions are the PM's VM acceptance.
func TestBootstrapManagementHealth(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("XRAY_BINARY required for official management proof")
	}
	binary, err := filepath.Abs(binary)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	api := listener.Addr().String()
	listener.Close()
	node, err := xraymodel.BuildNodeIR(xraymodel.NodeBuildInput{Draft: ir.NodeDraft{NodeID: "bootstrap-health"}})
	if err != nil {
		t.Fatal(err)
	}
	compiled, err := compiler.CompileNode(compiler.CompileInput{Node: node, CoreType: "xray", TargetVersion: "26.7.28", APIAddress: api})
	if err != nil {
		t.Fatal(err)
	}
	if len(compiled.ClientIdentities) != 0 || len(compiled.InboundBindings) != 0 || len(compiled.OutboundIdentities) != 0 {
		t.Fatal("management plan contains business identities")
	}
	configPath := filepath.Join(root, "core.json")
	if err := os.WriteFile(configPath, compiled.JSON, 0600); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command(binary, "run", "-test", "-c", configPath).CombinedOutput(); err != nil {
		t.Fatalf("official checker: %v %s", err, output)
	}
	proc := exec.Command(binary, "run", "-config", configPath)
	if err := proc.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { proc.Process.Kill(); proc.Wait() }()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	_, err = xray.NewStatsProvider(api).QueryStats(ctx, "", false)
	cancel()
	if err != nil {
		t.Fatal(err)
	}
	// Legacy binary leaf accepts this local fixture. Versioned real Agent has a
	// separate no-config process test; no production release is implied here.
	source := filepath.Join(root, "agent-source")
	if err := os.WriteFile(source, []byte("#!/bin/sh\necho fixture-agent\n"), 0755); err != nil {
		t.Fatal(err)
	}
	initialized, err := install.NewBootstrapper().InitNodeDetailed(install.InitNodeConfig{Root: root, NodeID: "bootstrap-health", AgentBinary: source, ServiceUser: "root", DryRun: true, CoreType: "xray", APIAddress: api})
	if err != nil || !initialized.AgentConfigWritten {
		t.Fatalf("InitNode: %+v %v", initialized, err)
	}
	cfg, err := loadAgentConfigFile(filepath.Join(root, "etc/xui/agent/config.json"))
	if err != nil {
		t.Fatal(err)
	}
	// Real process facts are read through /proc. This script cannot start/stop.
	shim := filepath.Join(root, "systemctl")
	script := fmt.Sprintf("#!/bin/sh\ncase \"$1\" in\nis-active) exit 0;;\nshow) printf 'MainPID=%d\\nExecMainStartTimestamp=\\nExecMainStatus=0\\nNRestarts=0\\n';;\n*) exit 1;;\nesac\n", proc.Process.Pid)
	if err := os.WriteFile(shim, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", root+":"+os.Getenv("PATH"))
	agentCtx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- RunAgent(agentCtx, cfg) }()
	defer func() {
		stop()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	waitForAgentSocket(t, cfg.IPCSocketPath)
	call := func(name, id string) command.CommandResponse {
		conn, err := net.Dial("unix", cfg.IPCSocketPath)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(5 * time.Second))
		if err := json.NewEncoder(conn).Encode(command.CommandRequest{SchemaVersion: command.SchemaVersionV1, RequestID: id, Command: name, Payload: json.RawMessage(`{}`)}); err != nil {
			t.Fatal(err)
		}
		var r command.CommandResponse
		if err := json.NewDecoder(conn).Decode(&r); err != nil {
			t.Fatal(err)
		}
		if !r.OK || r.RequestID != id {
			t.Fatalf("%s: %+v", name, r)
		}
		return r
	}
	health := call("agent.health", "health-bootstrap-1")
	var h command.AgentHealth
	if err := json.Unmarshal(health.Data, &h); err != nil || !h.DBHealthy || !h.CoreHealthy || h.CoreType != "xray" {
		t.Fatalf("health: %s %v", health.Data, err)
	}
	snap := call("snapshot", "snapshot-bootstrap-1")
	t.Logf("snapshot (real Core/proc, isolated systemctl): %s", snap.Data)
	db, err := core.OpenStateDB(cfg.StateDBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	counter, err := counters.NewCounterRepo(db).Get(counters.TrafficScope{Type: "node", ID: "bootstrap-health"})
	if err != nil {
		t.Fatal(err)
	}
	if counter.CycleUsage != 0 || counter.XrayBootID != "" {
		t.Fatalf("initial counter changed: %+v", counter)
	}
	for _, table := range []string{"running_config", "current_traffic_policy"} {
		// No management success is allowed to fabricate a business source/revision.
		var n int
		if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("%s contains business state", table)
		}
	}
	// Completed inactive-service observation remains a successful query.
	if err := os.WriteFile(shim, []byte("#!/bin/sh\nexit 3\n"), 0755); err != nil {
		t.Fatal(err)
	}
	unhealthy := call("agent.health", "health-bootstrap-2")
	if err := json.Unmarshal(unhealthy.Data, &h); err != nil || !h.DBHealthy || h.CoreHealthy {
		t.Fatalf("unhealthy: %s %v", unhealthy.Data, err)
	}
}
