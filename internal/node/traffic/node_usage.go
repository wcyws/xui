package traffic

// NodeUsageMode selects which traffic directions contribute to node usage.
type NodeUsageMode bool

const (
	NodeUsageModeInboundOutbound NodeUsageMode = false
	NodeUsageModeOutboundOnly    NodeUsageMode = true
)

// NodeUsageDeltas contains the inbound and outbound traffic deltas for a node.
type NodeUsageDeltas struct {
	Inbound  int64
	Outbound int64
}

// ComputeNodeUsage returns node usage according to the selected metering mode.
func ComputeNodeUsage(mode NodeUsageMode, deltas NodeUsageDeltas) int64 {
	if mode == NodeUsageModeOutboundOnly {
		return deltas.Outbound
	}

	return deltas.Inbound + deltas.Outbound
}
