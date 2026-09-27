package traffic_test

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

type wrongEligibilityIdentity struct{}

func (wrongEligibilityIdentity) GetClientEligibility(_ context.Context, _ string, _ time.Time) (controllertraffic.ClientEligibility, error) {
	return controllertraffic.ClientEligibility{ClientID: "wrong-id", Eligible: true}, nil
}

func TestBuildTrafficPolicyRequiresMatchedClientIdentity(t *testing.T) {
	compiled := compiler.CompiledNode{
		NodeID:           "node-a",
		ClientIdentities: []compiler.ClientIdentity{{ClientID: "client-a", CoreEmail: "core-a"}},
		InboundBindings:  []compiler.InboundBinding{{InboundID: "in-a", Tag: "tag-a", Protocol: "vless", ClientIDs: []string{"client-a"}}},
	}
	got, err := controllertraffic.BuildTrafficPolicy(context.Background(), controllertraffic.NodeQuotaPolicy{
		NodeID: "node-a", QuotaBytes: 10, Mode: trafficpolicy.NodeUsageModeSumInOut,
	}, compiled, wrongEligibilityIdentity{}, time.Now())
	if err == nil || !strings.Contains(err.Error(), "wrong-id") || !reflect.DeepEqual(got, trafficpolicy.TrafficPolicyDocument{}) {
		t.Fatalf("mismatched eligibility = %#v, %v", got, err)
	}
}

func TestBuildTrafficPolicyEmptyCompiledMapsEmitFullSevenFields(t *testing.T) {
	db := openClientEligibilityDB(t)
	reader := controllertraffic.NewClientEligibilityService(storetraffic.NewRepository(db), storetraffic.NewContributionRepository(db))
	got, err := controllertraffic.BuildTrafficPolicy(context.Background(), controllertraffic.NodeQuotaPolicy{
		NodeID: "node-empty", QuotaBytes: 0, Mode: trafficpolicy.NodeUsageModeOutboundOnly,
	}, compiler.CompiledNode{NodeID: "node-empty"}, reader, time.Now())
	if err != nil || got.ValidateFull() != nil {
		t.Fatalf("empty full policy = %#v, %v", got, err)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil || len(fields) != 7 || string(fields["client_eligibilities"]) != "[]" || string(fields["inbound_memberships"]) != "[]" || string(fields["node_quota_bytes"]) != "0" {
		t.Fatalf("empty matched wire = %s, %v", encoded, err)
	}
}
