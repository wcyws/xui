//go:build linux

package metrics

import (
	"errors"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	gopsutilmem "github.com/shirou/gopsutil/v4/mem"
	gopsutilnet "github.com/shirou/gopsutil/v4/net"
	"golang.org/x/sys/unix"
)

const (
	systemMetricsCPUInterval   = 100 * time.Millisecond
	systemMetricsCPUIntervalMS = 100
	systemMetricsLoadShift     = 16
)

func collectSystemMetrics() SystemMetrics {
	metrics := SystemMetrics{Unavailable: make(map[string]string)}

	collectCPU(&metrics)
	collectSystemInfo(&metrics)
	collectMemory(&metrics)
	collectDisk(&metrics)
	collectNetwork(&metrics)
	collectKernel(&metrics)

	return metrics
}

func collectCPU(metrics *SystemMetrics) {
	usage, err := cpu.Percent(systemMetricsCPUInterval, false)
	if err != nil {
		markUnavailable(metrics, "cpu", err)
		return
	}
	if len(usage) == 0 {
		markUnavailable(metrics, "cpu", errors.New("cpu percent returned no samples"))
		return
	}

	metrics.CPU = &CPUMetrics{
		UsagePercent:     usage[0],
		SampleIntervalMS: systemMetricsCPUIntervalMS,
	}
}

func collectSystemInfo(metrics *SystemMetrics) {
	var info unix.Sysinfo_t
	if err := unix.Sysinfo(&info); err != nil {
		markUnavailable(metrics, "load", err)
		markUnavailable(metrics, "swap", err)
		markUnavailable(metrics, "uptime", err)
		return
	}

	metrics.Load = &LoadMetrics{
		Load1:  float64(info.Loads[0]) / float64(1<<systemMetricsLoadShift),
		Load5:  float64(info.Loads[1]) / float64(1<<systemMetricsLoadShift),
		Load15: float64(info.Loads[2]) / float64(1<<systemMetricsLoadShift),
	}

	swapTotal := uint64(info.Totalswap) * uint64(info.Unit)
	swapFree := uint64(info.Freeswap) * uint64(info.Unit)
	metrics.Swap = &SwapMetrics{
		TotalBytes: swapTotal,
		FreeBytes:  swapFree,
		UsedBytes:  swapTotal - swapFree,
	}

	metrics.Uptime = &UptimeMetrics{Seconds: uint64(info.Uptime)}
}

func collectMemory(metrics *SystemMetrics) {
	info, err := gopsutilmem.VirtualMemory()
	if err != nil {
		markUnavailable(metrics, "memory", err)
		return
	}

	metrics.Memory = &MemoryMetrics{
		TotalBytes:     info.Total,
		AvailableBytes: info.Available,
		UsedBytes:      info.Total - info.Available,
	}
}

func collectDisk(metrics *SystemMetrics) {
	info, err := disk.Usage("/")
	if err != nil {
		markUnavailable(metrics, "disk", err)
		return
	}

	metrics.Disk = &DiskMetrics{
		Path:       "/",
		TotalBytes: info.Total,
		FreeBytes:  info.Free,
		UsedBytes:  info.Used,
	}
}

func collectNetwork(metrics *SystemMetrics) {
	interfaces, err := gopsutilnet.IOCounters(true)
	if err != nil {
		markUnavailable(metrics, "network", err)
		return
	}

	observations := make(NetworkMetrics, 0, len(interfaces))
	for _, iface := range interfaces {
		observations = append(observations, NetworkInterfaceMetrics{
			Name:          iface.Name,
			ReceivedBytes: iface.BytesRecv,
			SentBytes:     iface.BytesSent,
		})
	}
	metrics.Network = &observations
}

func collectKernel(metrics *SystemMetrics) {
	var info unix.Utsname
	if err := unix.Uname(&info); err != nil {
		markUnavailable(metrics, "kernel", err)
		return
	}

	metrics.Kernel = &KernelMetrics{Release: unix.ByteSliceToString(info.Release[:])}
}

func markUnavailable(metrics *SystemMetrics, segment string, err error) {
	metrics.Unavailable[segment] = err.Error()
}
