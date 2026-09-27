package quota

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/state/counters"
)

type failedFullPolicyReader struct{ cause error }

func (r failedFullPolicyReader) CurrentTrafficPolicy(context.Context) (trafficpolicy.TrafficPolicyDocument, error) {
	return trafficpolicy.TrafficPolicyDocument{}, r.cause
}

type unexpectedCounterReader struct{ t *testing.T }

func (r unexpectedCounterReader) Get(counters.TrafficScope) (counters.TrafficCounter, error) {
	r.t.Fatal("counter read must not follow a failed complete policy read")
	return counters.TrafficCounter{}, nil
}

func TestEvaluateAllPoliciesStopsOnPolicyReadError(t *testing.T) {
	cause := errors.New("policy read failed")
	got, err := EvaluateAllPolicies(context.Background(), "node-a", failedFullPolicyReader{cause}, unexpectedCounterReader{t}, time.Time{})
	if !reflect.DeepEqual(got, EnforcementPlan{}) || !errors.Is(err, cause) {
		t.Fatalf("EvaluateAllPolicies() = %#v, %v; want zero plan and original cause", got, err)
	}
}

func TestEvaluateAllPoliciesClientPairingErrorBoundary(t *testing.T) {
	binding := trafficpolicy.InboundMembership{InboundID: "in-a", Protocol: "vless", ClientIDs: []string{"client-a"}}
	got, err := EvaluateClientPolicy(binding, trafficpolicy.ClientEligibility{ClientID: "client-b", Eligible: true}, Decision{Allowed: true}, time.Time{})
	if got != (Decision{}) || err == nil {
		t.Fatalf("mismatched F04 input = %#v, %v; want zero decision and error", got, err)
	}
}
