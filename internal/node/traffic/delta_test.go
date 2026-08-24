package traffic_test

import (
	"testing"

	"github.com/wcyws/xui/internal/node/traffic"
)

func TestComputeDelta(t *testing.T) {
	tests := []struct {
		name        string
		lastRaw     int64
		currentRaw  int64
		bootChanged bool
		want        int64
	}{
		{
			name:       "counter increases",
			lastRaw:    100,
			currentRaw: 175,
			want:       75,
		},
		{
			name:       "counter is unchanged",
			lastRaw:    100,
			currentRaw: 100,
			want:       0,
		},
		{
			name:        "boot changed",
			lastRaw:     100,
			currentRaw:  35,
			bootChanged: true,
			want:        35,
		},
		{
			name:       "counter reset during same boot",
			lastRaw:    100,
			currentRaw: 35,
			want:       35,
		},
		{
			name:       "reset counter is zero",
			lastRaw:    100,
			currentRaw: 0,
			want:       0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := traffic.ComputeDelta(tt.lastRaw, tt.currentRaw, tt.bootChanged); got != tt.want {
				t.Fatalf("ComputeDelta(%d, %d, %t) = %d, want %d", tt.lastRaw, tt.currentRaw, tt.bootChanged, got, tt.want)
			}
		})
	}
}
