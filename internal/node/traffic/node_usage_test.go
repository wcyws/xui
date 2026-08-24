package traffic_test

import (
	"testing"

	"github.com/wcyws/xui/internal/node/traffic"
)

func TestComputeNodeUsage(t *testing.T) {
	tests := []struct {
		name   string
		mode   traffic.NodeUsageMode
		deltas traffic.NodeUsageDeltas
		want   int64
	}{
		{
			name: "inbound and outbound",
			mode: traffic.NodeUsageModeInboundOutbound,
			deltas: traffic.NodeUsageDeltas{
				Inbound:  12,
				Outbound: 30,
			},
			want: 42,
		},
		{
			name: "outbound only",
			mode: traffic.NodeUsageModeOutboundOnly,
			deltas: traffic.NodeUsageDeltas{
				Inbound:  12,
				Outbound: 30,
			},
			want: 30,
		},
		{
			name: "zero deltas",
			mode: traffic.NodeUsageModeInboundOutbound,
			deltas: traffic.NodeUsageDeltas{
				Inbound:  0,
				Outbound: 0,
			},
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := traffic.ComputeNodeUsage(tt.mode, tt.deltas); got != tt.want {
				t.Fatalf("ComputeNodeUsage(%v, %#v) = %d, want %d", tt.mode, tt.deltas, got, tt.want)
			}
		})
	}
}
