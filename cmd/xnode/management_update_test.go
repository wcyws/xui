//go:build linux

package main

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/node/install"
)

func TestManagementOnlyCLIRejectsBootstrapWithAnOrdinaryInputTag(t *testing.T) {
	prior := xnodeVersion
	t.Cleanup(func() { xnodeVersion = prior })
	for _, tag := range []string{"management-v0.1.7-pm07.17", "management-v0.1.7-pm07.18", "management-v0.1.7-pm07.23"} {
		xnodeVersion = tag
		r, err := runManagedBootstrap(t.Context(), managedInput{NodeRelease: "v0.1.7-pm07.16"})
		if err == nil || !strings.Contains(err.Error(), "reserved for managed Node updates") || r.Phase != "verify-assets" || len(r.CompletedActions) != 0 {
			t.Fatalf("management-only candidate %s reached bootstrap: %+v %v", tag, r, err)
		}
	}
}

func TestManagementCandidateRejectsAnotherPairBeforeMutation(t *testing.T) {
	prior := xnodeVersion
	t.Cleanup(func() { xnodeVersion = prior })
	for _, pair := range []struct{ build, target, source string }{
		{"management-v0.1.7-pm07.18", "management-v0.1.7-pm07.18", "v0.1.7-pm07.16"},
		{"management-v0.1.7-pm07.18", "management-v0.1.7-pm07.17", "v0.1.7-pm07.7"},
		{"management-v0.1.7-pm07.17", "management-v0.1.7-pm07.17", "v0.1.7-pm07.7"},
		{"v0.1.7-pm07.16", "v0.1.7-pm07.16", "v0.1.7-pm07.16"},
		{"management-v0.1.7-pm07.23", "management-v0.1.7-pm07.23", "management-v0.1.7-pm07.21"},
		{"management-v0.1.7-pm07.23", "management-v0.1.7-pm07.19", "management-v0.1.7-pm07.18"},
	} {
		xnodeVersion = pair.build
		input := install.ManagementUpdateInput{ManagementUpdateIdentity: install.ManagementUpdateIdentity{
			NodeID: "node", OperationID: "operation", PlanID: "plan", SourceRelease: pair.source, NodeRelease: pair.target,
		}}
		r, err := runManagementUpdate(t.Context(), input)
		if err == nil || !strings.Contains(err.Error(), "invalid management update input") || r.Phase != "verify-assets" || r.Outcome != "failed" ||
			r.Before != nil || r.AgentReplaced || r.RestartRequested || r.CLIReplaced {
			t.Fatalf("incompatible candidate pair reached preflight: %+v %v", r, err)
		}
	}
}

func TestManagementSnapshotSocketRequiresTheObservedAgentPID(t *testing.T) {
	dir, err := os.MkdirTemp("", "xui-peer-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	addr := &net.UnixAddr{Name: filepath.Join(dir, "agent.sock"), Net: "unix"}
	listener, err := net.ListenUnix("unix", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	conn, err := net.DialUnix("unix", nil, addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := verifyAgentPeer(conn, os.Getpid()); err != nil {
		t.Fatal(err)
	}
	if err := verifyAgentPeer(conn, os.Getpid()+1); err == nil {
		t.Fatal("a response from the wrong Unix peer was eligible")
	}
}
