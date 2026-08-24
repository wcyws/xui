package traffic_test

import (
	"testing"

	"github.com/wcyws/xui/internal/node/traffic"
)

func TestParseXrayStatName(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		want       traffic.ParsedXrayStatName
		recognized bool
	}{
		{
			name:  "user uplink",
			input: "user>>>alice>>>traffic>>>uplink",
			want: traffic.ParsedXrayStatName{
				Scope:     traffic.ScopeUser,
				Direction: traffic.DirectionUplink,
				ID:        "alice",
			},
			recognized: true,
		},
		{
			name:  "user downlink",
			input: "user>>>alice>>>traffic>>>downlink",
			want: traffic.ParsedXrayStatName{
				Scope:     traffic.ScopeUser,
				Direction: traffic.DirectionDownlink,
				ID:        "alice",
			},
			recognized: true,
		},
		{
			name:  "inbound uplink",
			input: "inbound>>>in-tag>>>traffic>>>uplink",
			want: traffic.ParsedXrayStatName{
				Scope:     traffic.ScopeInbound,
				Direction: traffic.DirectionUplink,
				ID:        "in-tag",
			},
			recognized: true,
		},
		{
			name:  "inbound downlink",
			input: "inbound>>>in-tag>>>traffic>>>downlink",
			want: traffic.ParsedXrayStatName{
				Scope:     traffic.ScopeInbound,
				Direction: traffic.DirectionDownlink,
				ID:        "in-tag",
			},
			recognized: true,
		},
		{
			name:  "outbound uplink",
			input: "outbound>>>out-tag>>>traffic>>>uplink",
			want: traffic.ParsedXrayStatName{
				Scope:     traffic.ScopeOutbound,
				Direction: traffic.DirectionUplink,
				ID:        "out-tag",
			},
			recognized: true,
		},
		{
			name:  "outbound downlink",
			input: "outbound>>>out-tag>>>traffic>>>downlink",
			want: traffic.ParsedXrayStatName{
				Scope:     traffic.ScopeOutbound,
				Direction: traffic.DirectionDownlink,
				ID:        "out-tag",
			},
			recognized: true,
		},
		{
			name:  "identifier preserves delimiter",
			input: "user>>>alice>>>segment>>>traffic>>>uplink",
			want: traffic.ParsedXrayStatName{
				Scope:     traffic.ScopeUser,
				Direction: traffic.DirectionUplink,
				ID:        "alice>>>segment",
			},
			recognized: true,
		},
		{
			name:       "unknown scope",
			input:      "client>>>alice>>>traffic>>>uplink",
			want:       traffic.ParsedXrayStatName{},
			recognized: false,
		},
		{
			name:       "missing traffic segment",
			input:      "user>>>alice>>>uplink",
			want:       traffic.ParsedXrayStatName{},
			recognized: false,
		},
		{
			name:       "overlapping prefix and suffix",
			input:      "user>>>traffic>>>uplink",
			want:       traffic.ParsedXrayStatName{},
			recognized: false,
		},
		{
			name:       "non-traffic stat",
			input:      "user>>>alice>>>online",
			want:       traffic.ParsedXrayStatName{},
			recognized: false,
		},
		{
			name:       "empty identifier",
			input:      "inbound>>>>>>traffic>>>downlink",
			want:       traffic.ParsedXrayStatName{},
			recognized: false,
		},
		{
			name:       "unknown direction",
			input:      "outbound>>>out-tag>>>traffic>>>total",
			want:       traffic.ParsedXrayStatName{},
			recognized: false,
		},
		{
			name:       "empty name",
			input:      "",
			want:       traffic.ParsedXrayStatName{},
			recognized: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, recognized := traffic.ParseXrayStatName(tt.input)
			if recognized != tt.recognized {
				t.Fatalf("ParseXrayStatName(%q) recognized = %t, want %t", tt.input, recognized, tt.recognized)
			}
			if got != tt.want {
				t.Fatalf("ParseXrayStatName(%q) = %#v, want %#v", tt.input, got, tt.want)
			}
		})
	}
}
