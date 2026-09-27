package quota

import (
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
)

func TestEvaluateNodePolicy(t *testing.T) {
	tests := []struct {
		name    string
		policy  trafficpolicy.TrafficPolicyDocument
		usage   int64
		want    Decision
		wantErr string
	}{
		{name: "below quota", policy: fullNodePolicy(5), usage: 4, want: Decision{Allowed: true}},
		{name: "at quota", policy: fullNodePolicy(5), usage: 5, want: Decision{Reason: "node_quota"}},
		{name: "above quota", policy: fullNodePolicy(5), usage: 6, want: Decision{Reason: "node_quota"}},
		{name: "explicit zero quota and usage", policy: fullNodePolicy(0), usage: 0, want: Decision{Reason: "node_quota"}},
		{name: "four field policy", policy: trafficpolicy.TrafficPolicyDocument{NodeUsageMode: trafficpolicy.NodeUsageModeSumInOut}, usage: 0, wantErr: "required together"},
		{name: "incomplete seven fields", policy: missingEligibilityPolicy(), usage: 0, wantErr: "required together"},
		{name: "invalid policy", policy: fullNodePolicy(-1), usage: 0, wantErr: "node_quota_bytes must not be negative"},
		{name: "negative cycle usage", policy: fullNodePolicy(5), usage: -1, wantErr: "node cycle usage must not be negative"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := EvaluateNodePolicy(tt.policy, tt.usage)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) || got != (Decision{}) {
					t.Fatalf("EvaluateNodePolicy() = %#v, %v; want zero decision and error containing %q", got, err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("EvaluateNodePolicy() = %#v, %v; want %#v, nil", got, err, tt.want)
			}
		})
	}
}

func fullNodePolicy(quota int64) trafficpolicy.TrafficPolicyDocument {
	return trafficpolicy.TrafficPolicyDocument{
		NodeUsageMode: trafficpolicy.NodeUsageModeSumInOut,
		ClientIdentities: []trafficpolicy.ClientTrafficIdentity{{
			ClientID: "client-a", XrayUserStatIdentity: "xui-client:client-a",
		}},
		InboundIdentities: []trafficpolicy.TaggedTrafficIdentity{{
			ObjectID: "inbound-a", XrayTag: "inbound-tag-a",
		}},
		OutboundIdentities: []trafficpolicy.TaggedTrafficIdentity{{
			ObjectID: "outbound-a", XrayTag: "outbound-tag-a",
		}},
		NodeQuotaBytes: &quota,
		ClientEligibilities: []trafficpolicy.ClientEligibility{{
			ClientID: "client-a", Eligible: true,
		}},
		InboundMemberships: []trafficpolicy.InboundMembership{{
			InboundID: "inbound-a", Protocol: "vless", ClientIDs: []string{"client-a"},
		}},
	}
}

func missingEligibilityPolicy() trafficpolicy.TrafficPolicyDocument {
	policy := fullNodePolicy(5)
	policy.ClientEligibilities = nil
	return policy
}
