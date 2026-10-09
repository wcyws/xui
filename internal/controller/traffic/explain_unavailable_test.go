package traffic

import "testing"

func TestExplainUnavailableKeepsIndependentKnownAndUnknownLimits(t *testing.T) {
	yes, no := true, false
	positive, zero := int64(100), int64(0)
	base := UnavailabilityInput{BindingPresent: true, BindingEnabled: true, BindingSelected: true, ClientEligible: &yes, NodeQuotaBytes: &positive}
	if r := ExplainUnavailable(base); len(r) != 0 {
		t.Fatal(r)
	}
	base.NodeAllowed = &no
	if r := ExplainUnavailable(base); len(r) != 1 || r[0].Code != "runtime_node_blocked" {
		t.Fatal(r)
	}
	base.NodeAllowed = nil
	base.NodeQuotaBytes = nil
	if r := ExplainUnavailable(base); len(r) != 1 || r[0].Code != "node_policy_missing" {
		t.Fatal(r)
	}
	base.NodeQuotaBytes = &zero
	base.ClientEligible = nil
	if r := ExplainUnavailable(base); len(r) != 2 || r[0].Code != "client_policy_missing" || r[1].Code != "center_node_quota_zero" {
		t.Fatal(r)
	}
}
