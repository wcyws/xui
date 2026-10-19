//go:build linux

package cert

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestACMEProcessCancellationCollectsShellAndChild(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	path := filepath.Join(t.TempDir(), "child")
	// A local shell process exercises the same production process control.
	// No DNS, CA, fake certificate server, or ACME issuance is involved.
	cmd := exec.CommandContext(ctx, "sh", "-c", `sleep 60 & child=$!; printf '%s' "$child" > "$1"; wait`, "process-proof", path)
	done := make(chan error, 1)
	go func() { _, err := runACMEProcess(ctx, cmd); done <- err }()
	deadline := time.Now().Add(3 * time.Second)
	var pid int
	for time.Now().Before(deadline) {
		raw, err := os.ReadFile(path)
		if err == nil {
			pid, _ = strconv.Atoi(string(raw))
			if pid > 0 {
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	if pid <= 0 {
		t.Fatal("child did not start")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("cancel did not collect shell")
	}
	if err := syscall.Kill(pid, 0); err == nil {
		raw, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
		if err == nil && !strings.Contains(string(raw), ") Z ") {
			t.Fatal("child still running after cancellation")
		}
	}
}
