package quota

import (
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
)

func TestEvaluateInboundPolicy(t *testing.T) {
	tests := []struct {
		name    string
		binding trafficpolicy.InboundMembership
		parent  Decision
		want    Decision
	}{
		{"parent allows members", trafficpolicy.InboundMembership{InboundID: "in-a", ClientIDs: []string{"client-a"}}, Decision{Allowed: true}, Decision{Allowed: true}},
		{"parent rejects members", trafficpolicy.InboundMembership{InboundID: "in-a", ClientIDs: []string{"client-a"}}, Decision{Reason: "node_quota"}, Decision{Reason: "parent_disabled"}},
		{"parent rejects empty membership first", trafficpolicy.InboundMembership{InboundID: "in-a", ClientIDs: []string{}}, Decision{Reason: "node_quota"}, Decision{Reason: "parent_disabled"}},
		{"parent allows empty membership", trafficpolicy.InboundMembership{InboundID: "in-a", ClientIDs: []string{}}, Decision{Allowed: true}, Decision{Reason: "no_members"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := trafficpolicy.InboundMembership{InboundID: tt.binding.InboundID, Protocol: tt.binding.Protocol, ClientIDs: append([]string{}, tt.binding.ClientIDs...)}
			got := EvaluateInboundPolicy(tt.binding, tt.parent)
			if got != tt.want || !reflect.DeepEqual(tt.binding, before) {
				t.Fatalf("EvaluateInboundPolicy() = %#v, binding after = %#v; want %#v, binding %#v", got, tt.binding, tt.want, before)
			}
		})
	}
}
