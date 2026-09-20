//go:build linux

package metrics

// SystemMetrics is a single read-only observation of the Linux system.
// Individual sections are nil when their source could not be read; the
// corresponding reason is retained in Unavailable.
type SystemMetrics struct {
	CPU         *CPUMetrics       `json:"cpu,omitempty"`
	Load        *LoadMetrics      `json:"load,omitempty"`
	Memory      *MemoryMetrics    `json:"memory,omitempty"`
	Swap        *SwapMetrics      `json:"swap,omitempty"`
	Disk        *DiskMetrics      `json:"disk,omitempty"`
	Network     *NetworkMetrics   `json:"network,omitempty"`
	Uptime      *UptimeMetrics    `json:"uptime,omitempty"`
	Kernel      *KernelMetrics    `json:"kernel,omitempty"`
	Unavailable map[string]string `json:"unavailable,omitempty"`
}

// CPUMetrics reports aggregate CPU utilization from one 100 ms sample.
type CPUMetrics struct {
	UsagePercent     float64 `json:"usage_percent"`
	SampleIntervalMS int     `json:"sample_interval_ms"`
}

// LoadMetrics reports the Linux 1, 5, and 15 minute load averages.
type LoadMetrics struct {
	Load1  float64 `json:"load1"`
	Load5  float64 `json:"load5"`
	Load15 float64 `json:"load15"`
}

// MemoryMetrics reports physical memory in bytes.
type MemoryMetrics struct {
	TotalBytes     uint64 `json:"total_bytes"`
	AvailableBytes uint64 `json:"available_bytes"`
	UsedBytes      uint64 `json:"used_bytes"`
}

// SwapMetrics reports swap space in bytes.
type SwapMetrics struct {
	TotalBytes uint64 `json:"total_bytes"`
	FreeBytes  uint64 `json:"free_bytes"`
	UsedBytes  uint64 `json:"used_bytes"`
}

// DiskMetrics reports usage for the root filesystem in bytes.
type DiskMetrics struct {
	Path       string `json:"path"`
	TotalBytes uint64 `json:"total_bytes"`
	FreeBytes  uint64 `json:"free_bytes"`
	UsedBytes  uint64 `json:"used_bytes"`
}

// NetworkMetrics contains one cumulative counter entry per system interface.
// It is a named slice so a non-nil pointer to an empty slice represents a
// successful empty read rather than an unavailable section.
type NetworkMetrics []NetworkInterfaceMetrics

// NetworkInterfaceMetrics reports cumulative kernel counters for one
// interface.
type NetworkInterfaceMetrics struct {
	Name          string `json:"name"`
	ReceivedBytes uint64 `json:"received_bytes"`
	SentBytes     uint64 `json:"sent_bytes"`
}

// UptimeMetrics reports Linux uptime in seconds.
type UptimeMetrics struct {
	Seconds uint64 `json:"seconds"`
}

// KernelMetrics reports the Linux kernel release returned by uname.
type KernelMetrics struct {
	Release string `json:"release"`
}

// CollectSystemMetrics reads the eight independent system metric sections
// once and retains any section-specific read failures in the result.
func CollectSystemMetrics() SystemMetrics {
	return collectSystemMetrics()
}
