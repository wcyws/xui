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
			name: "max inbound and outbound",
			mode: traffic.NodeUsageModeMaxInOut,
			deltas: traffic.NodeUsageDeltas{
				Inbound:  40,
				Outbound: 30,
			},
			want: 40,
		},
		{
			name: "sum inbound and outbound",
			mode: traffic.NodeUsageModeSumInOut,
			deltas: traffic.NodeUsageDeltas{
				Inbound:  40,
				Outbound: 30,
			},
			want: 70,
		},
		{
			name: "outbound only",
			mode: traffic.NodeUsageModeOutboundOnly,
			deltas: traffic.NodeUsageDeltas{
				Inbound:  40,
				Outbound: 30,
			},
			want: 30,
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
