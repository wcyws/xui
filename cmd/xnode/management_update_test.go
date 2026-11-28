//go:build linux

package main

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
)

func TestManagementOnlyCLIRejectsBootstrapWithAnOrdinaryInputTag(t *testing.T) {
	prior := xnodeVersion
	xnodeVersion = catalog.ManagementUpdateNodeRelease
	t.Cleanup(func() { xnodeVersion = prior })
	r, err := runManagedBootstrap(t.Context(), managedInput{NodeRelease: "v0.1.7-pm07.16"})
	if err == nil || !strings.Contains(err.Error(), "reserved for managed Node updates") || r.Phase != "verify-assets" || len(r.CompletedActions) != 0 {
		t.Fatalf("management-only candidate reached bootstrap: %+v %v", r, err)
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
