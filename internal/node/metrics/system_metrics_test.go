//go:build linux

package metrics_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/node/metrics"
)

func TestSystemMetricsReadsAllLinuxSections(t *testing.T) {
	got := metrics.CollectSystemMetrics()

	if got.CPU == nil {
		t.Fatal("CPU section is nil")
	}
	if got.CPU.SampleIntervalMS != 100 {
		t.Fatalf("CPU sample interval = %d ms, want 100 ms", got.CPU.SampleIntervalMS)
	}
	if got.CPU.UsagePercent < 0 || got.CPU.UsagePercent > 100 {
		t.Fatalf("CPU usage = %v, want a value in [0, 100]", got.CPU.UsagePercent)
	}

	if got.Load == nil {
		t.Fatal("load section is nil")
	}
	if got.Load.Load1 < 0 || got.Load.Load5 < 0 || got.Load.Load15 < 0 {
		t.Fatalf("load = %#v, want non-negative values", got.Load)
	}

	if got.Memory == nil {
		t.Fatal("memory section is nil")
	}
	if got.Memory.AvailableBytes > got.Memory.TotalBytes {
		t.Fatalf("memory available = %d exceeds total = %d", got.Memory.AvailableBytes, got.Memory.TotalBytes)
	}
	if got.Memory.UsedBytes != got.Memory.TotalBytes-got.Memory.AvailableBytes {
		t.Fatalf("memory used = %d, want total - available = %d", got.Memory.UsedBytes, got.Memory.TotalBytes-got.Memory.AvailableBytes)
	}

	if got.Swap == nil {
		t.Fatal("swap section is nil")
	}
	if got.Swap.FreeBytes > got.Swap.TotalBytes {
		t.Fatalf("swap free = %d exceeds total = %d", got.Swap.FreeBytes, got.Swap.TotalBytes)
	}
	if got.Swap.UsedBytes != got.Swap.TotalBytes-got.Swap.FreeBytes {
		t.Fatalf("swap used = %d, want total - free = %d", got.Swap.UsedBytes, got.Swap.TotalBytes-got.Swap.FreeBytes)
	}

	if got.Disk == nil {
		t.Fatal("disk section is nil")
	}
	if got.Disk.Path != "/" {
		t.Fatalf("disk path = %q, want /", got.Disk.Path)
	}

	if got.Network == nil {
		t.Fatal("network section is nil")
	}
	if len(*got.Network) == 0 {
		t.Fatal("network section is empty on Linux")
	}

	if got.Uptime == nil || got.Uptime.Seconds == 0 {
		t.Fatalf("uptime = %#v, want a positive value", got.Uptime)
	}
	if got.Kernel == nil || got.Kernel.Release == "" {
		t.Fatalf("kernel = %#v, want a release", got.Kernel)
	}
	if len(got.Unavailable) != 0 {
		t.Fatalf("Unavailable = %#v, want no failures", got.Unavailable)
	}
	t.Logf("real Linux metrics: cpu=%.2f%% load=(%.2f,%.2f,%.2f) memory=(%d/%d/%d bytes) swap=(%d/%d/%d bytes) disk=(%d/%d/%d bytes) network_interfaces=%d uptime=%ds kernel=%s", got.CPU.UsagePercent, got.Load.Load1, got.Load.Load5, got.Load.Load15, got.Memory.UsedBytes, got.Memory.AvailableBytes, got.Memory.TotalBytes, got.Swap.UsedBytes, got.Swap.FreeBytes, got.Swap.TotalBytes, got.Disk.UsedBytes, got.Disk.FreeBytes, got.Disk.TotalBytes, len(*got.Network), got.Uptime.Seconds, got.Kernel.Release)
}

func TestSystemMetricsKeepsOtherSectionsWhenProcReadFails(t *testing.T) {
	t.Setenv("HOST_PROC", filepath.Join(t.TempDir(), "missing-proc"))

	got := metrics.CollectSystemMetrics()

	if got.Memory != nil {
		t.Fatalf("memory section = %#v, want nil after HOST_PROC read failure", got.Memory)
	}
	reason := got.Unavailable["memory"]
	if reason == "" || !strings.Contains(reason, "no such file") {
		t.Fatalf("memory unavailable reason = %q, want the file-read cause", reason)
	}
	t.Logf("HOST_PROC read failure retained: memory=%q; disk/uptime/kernel preserved", reason)
	if got.Disk == nil || got.Uptime == nil || got.Kernel == nil {
		t.Fatalf("successful sections were lost after one source failure: disk=%#v uptime=%#v kernel=%#v", got.Disk, got.Uptime, got.Kernel)
	}
}
