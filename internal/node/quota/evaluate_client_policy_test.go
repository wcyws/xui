package quota

import (
	"reflect"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
)

func TestEvaluateClientPolicy(t *testing.T) {
	expiresAt := time.Date(2030, 1, 1, 0, 0, 0, 123, time.UTC)
	binding := trafficpolicy.InboundMembership{InboundID: "in-a", Protocol: "vless", ClientIDs: []string{"client-a", "client-b"}}
	tests := []struct {
		name     string
		binding  trafficpolicy.InboundMembership
		received trafficpolicy.ClientEligibility
		parent   Decision
		now      time.Time
		want     Decision
		wantErr  bool
	}{
		{"eligible without expiry", binding, trafficpolicy.ClientEligibility{ClientID: "client-a", Eligible: true}, Decision{Allowed: true}, expiresAt, Decision{Allowed: true}, false},
		{"disabled stays rejected", binding, trafficpolicy.ClientEligibility{ClientID: "client-a", Reason: "disabled"}, Decision{Allowed: true}, expiresAt, Decision{Reason: "disabled"}, false},
		{"quota stays rejected after expiry", binding, trafficpolicy.ClientEligibility{ClientID: "client-a", Reason: "quota_exhausted", ExpiresAt: &expiresAt}, Decision{Allowed: true}, expiresAt.Add(time.Nanosecond), Decision{Reason: "quota_exhausted"}, false},
		{"before expiry by one nanosecond", binding, trafficpolicy.ClientEligibility{ClientID: "client-a", Eligible: true, ExpiresAt: &expiresAt}, Decision{Allowed: true}, expiresAt.Add(-time.Nanosecond), Decision{Allowed: true}, false},
		{"equal expiry", binding, trafficpolicy.ClientEligibility{ClientID: "client-a", Eligible: true, ExpiresAt: &expiresAt}, Decision{Allowed: true}, expiresAt, Decision{Reason: "expired"}, false},
		{"after expiry by one nanosecond", binding, trafficpolicy.ClientEligibility{ClientID: "client-a", Eligible: true, ExpiresAt: &expiresAt}, Decision{Allowed: true}, expiresAt.Add(time.Nanosecond), Decision{Reason: "expired"}, false},
		{"parent precedes received rejection and expiry", binding, trafficpolicy.ClientEligibility{ClientID: "client-a", Reason: "quota_exhausted", ExpiresAt: &expiresAt}, Decision{Reason: "parent_disabled"}, expiresAt, Decision{Reason: "parent_disabled"}, false},
		{"other member cannot use this eligibility", trafficpolicy.InboundMembership{InboundID: "in-b", Protocol: "vless", ClientIDs: []string{"client-b"}}, trafficpolicy.ClientEligibility{ClientID: "client-a", Eligible: true}, Decision{Allowed: true}, expiresAt, Decision{}, true},
		{"empty membership rejects eligibility", trafficpolicy.InboundMembership{InboundID: "in-c", Protocol: "vless", ClientIDs: []string{}}, trafficpolicy.ClientEligibility{ClientID: "client-a", Eligible: true}, Decision{Reason: "no_members"}, expiresAt, Decision{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			beforeBinding := tt.binding
			beforeBinding.ClientIDs = append([]string{}, tt.binding.ClientIDs...)
			beforeReceived := tt.received
			if tt.received.ExpiresAt != nil {
				value := *tt.received.ExpiresAt
				beforeReceived.ExpiresAt = &value
			}
			got, err := EvaluateClientPolicy(tt.binding, tt.received, tt.parent, tt.now)
			if got != tt.want || (err != nil) != tt.wantErr {
				t.Fatalf("EvaluateClientPolicy() = %#v, %v; want %#v, error=%v", got, err, tt.want, tt.wantErr)
			}
			if !reflect.DeepEqual(tt.binding, beforeBinding) || !reflect.DeepEqual(tt.received, beforeReceived) {
				t.Fatalf("inputs changed: binding %#v, received %#v", tt.binding, tt.received)
			}
		})
	}
}
