package systemops

// The calc_bdp and calc_buf_max arithmetic is ported from tcpfit
// 38fbf5af30daf87735f2ffbc5e0905033ee2b86e, tcpfit.sh lines 709–752.
// Copyright (c) 2026 Kylin010. See route_tuning_tcpfit.LICENSE.
func routeBDP(mbps, rttMillis float64) int64 {
	bytes := mbps * rttMillis * 125
	if bytes > maxRouteInteger {
		return -1
	}
	return int64(bytes)
}

func routeBufferMax(link RouteTuningLink, memoryMiB int64) RouteTuningBuffer {
	const minBuffer, maxBuffer int64 = 4194304, 268435456
	requested := 2*link.BDPBytes + 2097152
	memoryCap := min(memoryMiB, maxBuffer/32768) * 32768
	buffer := RouteTuningBuffer{Link: link.Direction, BDPBytes: link.BDPBytes, MaxBytes: requested, Limit: "bdp"}
	if memoryCap < buffer.MaxBytes {
		buffer.MaxBytes, buffer.Limit = memoryCap, "memory"
		if memoryCap == maxBuffer {
			buffer.Limit = "maximum"
		}
	}
	if buffer.MaxBytes < minBuffer {
		buffer.MaxBytes, buffer.Limit = minBuffer, "minimum"
	}
	return buffer
}
