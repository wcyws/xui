package traffic

// ComputeDelta returns the traffic added since the previous Xray raw counter
// reading. A new boot or an unexpected same-boot counter reset starts a new
// delta from the current raw reading.
func ComputeDelta(lastRaw, currentRaw int64, bootChanged bool) int64 {
	if bootChanged || currentRaw < lastRaw {
		return currentRaw
	}

	return currentRaw - lastRaw
}
