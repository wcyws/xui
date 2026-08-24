package trafficpolicy

import (
	"encoding/json"
	"testing"
)

func TestTrafficPolicyDocumentStrictJSONContract(t *testing.T) {
	tests := []struct {
		name string
		data string
		want NodeUsageMode
		fail bool
	}{
		{name: "max", data: `{"node_usage_mode":"max_in_out"}`, want: NodeUsageModeMaxInOut},
		{name: "sum", data: `{"node_usage_mode":"sum_in_out"}`, want: NodeUsageModeSumInOut},
		{name: "outbound", data: `{"node_usage_mode":"outbound_only"}`, want: NodeUsageModeOutboundOnly},
		{name: "missing", data: `{}`, fail: true},
		{name: "unknown value", data: `{"node_usage_mode":"inbound_only"}`, fail: true},
		{name: "unknown field", data: `{"node_usage_mode":"sum_in_out","extra":true}`, fail: true},
		{name: "wrong field case", data: `{"Node_Usage_Mode":"sum_in_out"}`, fail: true},
		{name: "duplicate field", data: `{"node_usage_mode":"sum_in_out","node_usage_mode":"max_in_out"}`, fail: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got TrafficPolicyDocument
			err := json.Unmarshal([]byte(tt.data), &got)
			if tt.fail {
				if err == nil {
					t.Fatalf("json.Unmarshal(%s) error = nil, want failure", tt.data)
				}
				return
			}
			if err != nil {
				t.Fatalf("json.Unmarshal(%s) error = %v", tt.data, err)
			}
			if got.NodeUsageMode != tt.want {
				t.Fatalf("NodeUsageMode = %q, want %q", got.NodeUsageMode, tt.want)
			}
		})
	}
}

func TestTrafficPolicyDocumentMarshalUsesRequiredWireField(t *testing.T) {
	data, err := json.Marshal(TrafficPolicyDocument{NodeUsageMode: NodeUsageModeSumInOut})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if got, want := string(data), `{"node_usage_mode":"sum_in_out"}`; got != want {
		t.Fatalf("json.Marshal() = %s, want %s", got, want)
	}
}

func TestNodeUsageModeValid(t *testing.T) {
	for _, mode := range []NodeUsageMode{
		NodeUsageModeMaxInOut,
		NodeUsageModeSumInOut,
		NodeUsageModeOutboundOnly,
	} {
		if !mode.Valid() {
			t.Errorf("NodeUsageMode(%q).Valid() = false, want true", mode)
		}
	}
	if NodeUsageMode("invalid").Valid() {
		t.Fatal(`NodeUsageMode("invalid").Valid() = true, want false`)
	}
}
