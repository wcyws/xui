package traffic

import trafficpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"

// NodeUsageMode aliases the PM10-owned shared policy type.
type NodeUsageMode = trafficpolicy.NodeUsageMode

const (
	NodeUsageModeMaxInOut     = trafficpolicy.NodeUsageModeMaxInOut
	NodeUsageModeSumInOut     = trafficpolicy.NodeUsageModeSumInOut
	NodeUsageModeOutboundOnly = trafficpolicy.NodeUsageModeOutboundOnly

	// NodeUsageModeInboundOutbound is retained as a compatibility alias for SUM.
	NodeUsageModeInboundOutbound = NodeUsageModeSumInOut
)

// NodeUsageDeltas contains the inbound and outbound traffic deltas for a node.
type NodeUsageDeltas struct {
	Inbound  int64
	Outbound int64
}

// ComputeNodeUsage returns node usage according to the selected metering mode.
func ComputeNodeUsage(mode NodeUsageMode, deltas NodeUsageDeltas) int64 {
	switch mode {
	case NodeUsageModeMaxInOut:
		if deltas.Inbound > deltas.Outbound {
			return deltas.Inbound
		}

		return deltas.Outbound
	case NodeUsageModeOutboundOnly:
		return deltas.Outbound
	case NodeUsageModeSumInOut:
		return deltas.Inbound + deltas.Outbound
	default:
		// Policy readers own user-facing configuration validation and error
		// reporting; fail fast here so an invalid direct call cannot silently
		// meter with a fallback mode.
		panic("invalid node usage mode")
	}
}
