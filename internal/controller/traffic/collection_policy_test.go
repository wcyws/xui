package traffic_test

import (
	"reflect"
	"strings"
	"testing"

	trafficpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

func TestBuildCollectionPolicyRejectsInvalidInputsWithoutChangingMaps(t *testing.T) {
	quota := controllertraffic.NodeQuotaPolicy{NodeID: "node-a", Mode: trafficpolicy.NodeUsageModeSumInOut}
	compiled := compiler.CompiledNode{
		NodeID:             "node-a",
		ClientIdentities:   []compiler.ClientIdentity{{ClientID: "client-a", CoreEmail: "stat@example.test"}},
		InboundBindings:    []compiler.InboundBinding{{InboundID: "in-a", Tag: "tag-a"}},
		OutboundIdentities: []compiler.OutboundIdentity{{OutboundID: "out-a", Tag: "tag-b"}},
	}
	tests := []struct {
		name     string
		quota    controllertraffic.NodeQuotaPolicy
		compiled compiler.CompiledNode
		cause    string
	}{
		{"missing quota node", controllertraffic.NodeQuotaPolicy{Mode: quota.Mode}, compiled, "node IDs"},
		{"missing compiled node", quota, compiler.CompiledNode{}, "node IDs"},
		{"wrong node", quota, compiler.CompiledNode{NodeID: "node-b"}, "node-b"},
		{"missing mode", controllertraffic.NodeQuotaPolicy{NodeID: quota.NodeID}, compiled, "node_usage_mode is required"},
		{"invalid mode", controllertraffic.NodeQuotaPolicy{NodeID: quota.NodeID, Mode: "bad"}, compiled, "node_usage_mode \"bad\" is unknown"},
		{"empty client identity", quota, compiler.CompiledNode{NodeID: quota.NodeID, ClientIdentities: []compiler.ClientIdentity{{ClientID: "client-a"}}}, "client_identities[0]"},
		{"duplicate client identity", quota, compiler.CompiledNode{NodeID: quota.NodeID, ClientIdentities: []compiler.ClientIdentity{{ClientID: "client-a", CoreEmail: "stat@example.test"}, {ClientID: "client-b", CoreEmail: "stat@example.test"}}}, "client_identities[1]"},
		{"duplicate inbound ID", quota, compiler.CompiledNode{NodeID: quota.NodeID, InboundBindings: []compiler.InboundBinding{{InboundID: "in-a", Tag: "tag-a"}, {InboundID: "in-a", Tag: "tag-b"}}}, "inbound_identities[1]"},
		{"duplicate outbound tag", quota, compiler.CompiledNode{NodeID: quota.NodeID, OutboundIdentities: []compiler.OutboundIdentity{{OutboundID: "out-a", Tag: "tag-a"}, {OutboundID: "out-b", Tag: "tag-a"}}}, "outbound_identities[1]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			beforeQuota, beforeCompiled := tt.quota, tt.compiled
			beforeCompiled.ClientIdentities = append([]compiler.ClientIdentity(nil), tt.compiled.ClientIdentities...)
			beforeCompiled.InboundBindings = append([]compiler.InboundBinding(nil), tt.compiled.InboundBindings...)
			beforeCompiled.OutboundIdentities = append([]compiler.OutboundIdentity(nil), tt.compiled.OutboundIdentities...)
			got, err := controllertraffic.BuildCollectionPolicy(tt.quota, tt.compiled)
			if !reflect.DeepEqual(got, trafficpolicy.TrafficPolicyDocument{}) || err == nil || !strings.Contains(err.Error(), tt.cause) {
				t.Fatalf("BuildCollectionPolicy() = %#v, %v; want zero document and cause %q", got, err, tt.cause)
			}
			if !reflect.DeepEqual(tt.quota, beforeQuota) || !reflect.DeepEqual(tt.compiled, beforeCompiled) {
				t.Fatal("BuildCollectionPolicy changed its inputs")
			}
		})
	}
}
