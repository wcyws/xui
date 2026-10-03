//go:build linux

package main

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/state/core"
)

func TestAgentProcessSignalStopsCanonicalConfig(t *testing.T) {
	if err := exec.Command("sudo", "-n", "true").Run(); err != nil {
		t.Skipf("isolated chroot requires noninteractive sudo: %v", err)
	}
	root := t.TempDir()
	for _, directory := range []string{"etc/xui/agent", "var/lib/xui", "run/xui"} {
		if err := os.MkdirAll(filepath.Join(root, directory), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	config := []byte(`{"state_db_path":"/var/lib/xui/state.db","ipc_socket_path":"/run/xui/agent.sock","core":{"type":"xray","api_address":"127.0.0.1:10085"}}`)
	if err := os.WriteFile(filepath.Join(root, "etc/xui/agent/config.json"), config, 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := core.OpenStateDB(filepath.Join(root, "var/lib/xui/state.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := core.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	if err := core.NewMetaRepository(db).SetMeta(core.NodeIDMetaKey, "node-process-test"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(root, "etc/xui/agent/config.json"), filepath.Join(root, "var/lib/xui"), filepath.Join(root, "var/lib/xui/state.db"), filepath.Join(root, "run/xui")} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("isolated %s mode=%#o uid=%d gid=%d", strings.TrimPrefix(path, root), info.Mode().Perm(), info.Sys().(*syscall.Stat_t).Uid, info.Sys().(*syscall.Stat_t).Gid)
	}

	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(source), "../.."))
	binary := filepath.Join(root, "xnode-agent")
	build := exec.Command("/usr/local/go/bin/go", "build", "-mod=readonly", "-o", binary, "./cmd/xnode-agent")
	build.Dir = repoRoot
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build real Agent binary: %v\n%s", err, output)
	}

	userSpec := fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid())
	process := exec.Command("sudo", "-n", "chroot", "--userspec="+userSpec, root, "/xnode-agent")
	process.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	var diagnostics bytes.Buffer
	process.Stderr = &diagnostics
	if err := process.Start(); err != nil {
		t.Fatal(err)
	}
	stopped := false
	t.Cleanup(func() {
		if !stopped {
			_ = syscall.Kill(-process.Process.Pid, syscall.SIGKILL)
			_ = process.Wait()
		}
	})

	socketPath := filepath.Join(root, "run/xui/agent.sock")
	deadline := time.Now().Add(5 * time.Second)
	for {
		conn, err := net.DialTimeout("unix", socketPath, 100*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("Agent process did not listen: %v; stderr=%s", err, diagnostics.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
	for _, path := range []string{socketPath, socketPath + ".lock"} {
		info, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("isolated %s mode=%#o uid=%d gid=%d", strings.TrimPrefix(path, root), info.Mode().Perm(), info.Sys().(*syscall.Stat_t).Uid, info.Sys().(*syscall.Stat_t).Gid)
	}

	agentPID := findAgentProcess(t, process.Process.Pid, binary)
	if err := syscall.Kill(agentPID, syscall.SIGTERM); err != nil {
		t.Fatalf("signal Agent PID %d: %v", agentPID, err)
	}
	done := make(chan error, 1)
	go func() { done <- process.Wait() }()
	select {
	case err := <-done:
		stopped = true
		if err != nil {
			t.Fatalf("Agent exited after SIGTERM: %v; stderr=%s", err, diagnostics.String())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Agent process did not stop after SIGTERM")
	}
	if _, err := os.Lstat(socketPath); !os.IsNotExist(err) {
		t.Fatalf("Agent socket remains after signal: %v", err)
	}
}

func findAgentProcess(t *testing.T, parent int, binary string) int {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if pid := findProcessExecutable(parent, binary); pid != 0 {
			return pid
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("Agent executable %s not found below PID %d", binary, parent)
	return 0
}

func findProcessExecutable(pid int, binary string) int {
	executable, err := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid))
	if err == nil && executable == binary {
		return pid
	}
	children, err := os.ReadFile(fmt.Sprintf("/proc/%d/task/%d/children", pid, pid))
	if err != nil {
		return 0
	}
	for _, child := range strings.Fields(string(children)) {
		childPID, err := strconv.Atoi(child)
		if err == nil {
			if found := findProcessExecutable(childPID, binary); found != 0 {
				return found
			}
		}
	}
	return 0
}

func TestAgentVersionExitsWithoutConfiguration(t *testing.T) {
	root := t.TempDir()
	binary := filepath.Join(root, "xnode-agent")
	build := exec.Command("go", "build", "-mod=readonly", "-ldflags=-X main.agentVersion=v0.1.0-proof", "-o", binary, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, output)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, "chroot", root, "/xnode-agent", "--version").CombinedOutput()
	if err != nil || string(output) != "xnode-agent v0.1.0-proof\n" {
		t.Fatalf("version without config: %s %v", output, err)
	}
}
