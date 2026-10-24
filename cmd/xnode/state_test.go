//go:build linux

package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	"github.com/wcyws/xui/internal/node/events"
)

func TestDDStateCLIExactInput(t *testing.T) {
	for _, args := range [][]string{
		{"dd-freeze", "--json", "--id", "dd-one"},
		{"dd-freeze", "--json", "--id", "dd-one", "--file", "relative.tar.gz"},
		{"dd-freeze", "--json", "--id", "dd-one", "--id", "dd-two", "--file", "/early.tar.gz"},
		{"dd-freeze-status", "--json", "--id", "dd-one", "--file", "/early.tar.gz"},
		{"dd-freeze-status", "--json", "--id", "dd-one", "--json"},
		{"dd-freeze-status", "--json", "-id", "dd-one"},
		{"dd-freeze-status", "--json", "--id"},
	} {
		if err := cmdState(args); err == nil {
			t.Fatalf("accepted DD input %q", args)
		}
	}
}

// The real public CLI reads a retained unknown/frozen result in an isolated
// filesystem with no Agent, IPC listener, systemctl or live database. Looking
// back and a duplicate freeze must leave the original request/archive intact.
func TestDDStateCLIOriginalReceiptDoesNotReplay(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("public CLI isolation requires root chroot")
	}
	root := t.TempDir()
	for _, name := range []string{"etc/xui/agent", "var/lib/xui/state.db.dd-freeze/dd-one", "capture"} {
		if err := os.MkdirAll(filepath.Join(root, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "etc/xui/agent/config.json"), []byte(`{"traffic_interval":"5s","state_db_path":"/var/lib/xui/state.db","ipc_socket_path":"/run/xui/agent.sock","core":{"type":"xray","api_address":"127.0.0.1:10085"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	build := exec.Command("go", "build", "-mod=readonly", "-o", filepath.Join(root, "xnode"), ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}
	archive := filepath.Join(root, "capture/node-state.tar.gz")
	original := []byte("retained original bytes; status does not archive again")
	if err := os.WriteFile(archive, original, 0600); err != nil {
		t.Fatal(err)
	}
	hash, err := events.FileSHA256(context.Background(), archive)
	if err != nil {
		t.Fatal(err)
	}
	requestPath := filepath.Join(root, "var/lib/xui/state.db.dd-freeze/dd-one/request.json")
	cut := time.Now().UTC()
	r := ddFreezeRequest{SourceFile: "/early.tar.gz", Result: ddFreezeResult{OperationID: "dd-one", NodeID: "same-node", SourcePackageSHA256: "early-digest", Phase: "capture", Outcome: "unknown"}}
	run := func(args ...string) (command.CommandResponse, error) {
		t.Helper()
		cmd := exec.Command("chroot", append([]string{root, "/xnode", "state"}, args...)...)
		raw, err := cmd.Output()
		var reply command.CommandResponse
		if decodeErr := json.Unmarshal(raw, &reply); decodeErr != nil {
			t.Fatalf("CLI response: %s: %v", raw, decodeErr)
		}
		return reply, err
	}
	for _, outcome := range []string{"unknown", "frozen"} {
		if outcome == "frozen" {
			r.Result.Phase, r.Result.Outcome = "complete", "frozen"
			r.Result.Path, r.Result.PackageSHA256 = "/capture/node-state.tar.gz", hash
			r.Result.CutAt, r.Result.CoreStoppedAt = &cut, &cut
			r.Result.CertificateJobsDrained, r.Result.AgentStopped = true, true
		}
		if err := events.WriteJSON(requestPath, r); err != nil {
			t.Fatal(err)
		}
		before, err := os.ReadFile(requestPath)
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 2; i++ {
			reply, err := run("dd-freeze-status", "--json", "--id", "dd-one")
			if err != nil || !reply.OK || reply.Type != command.ResponseType || reply.RequestID == "" {
				t.Fatalf("status: %+v %v", reply, err)
			}
			var got ddFreezeResult
			if err := json.Unmarshal(reply.Data, &got); err != nil || got.OperationID != "dd-one" || got.Outcome != outcome || got.PackageSHA256 != r.Result.PackageSHA256 {
				t.Fatalf("original association/result: %+v %v", got, err)
			}
		}
		if reply, err := run("dd-freeze", "--json", "--id", "dd-one", "--file", "/early.tar.gz"); err == nil || reply.OK {
			t.Fatalf("duplicate freeze accepted: %+v %v", reply, err)
		}
		after, err := os.ReadFile(requestPath)
		if err != nil || string(after) != string(before) {
			t.Fatalf("original request changed: %v", err)
		}
		bytes, err := os.ReadFile(archive)
		if err != nil || string(bytes) != string(original) {
			t.Fatalf("original archive changed: %v", err)
		}
	}
}
