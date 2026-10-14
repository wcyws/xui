package trafficpolicy

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestFixedPlanAndLegacyWire(t *testing.T) {
	var p FixedResetPolicy
	if err := json.Unmarshal([]byte(`{"kind":"fixed","first_reset_at":"2026-10-14T12:30:00+00:00","interval_seconds":149}`), &p); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{`{"kind":"fixed","first_reset_at":"2026-10-14T12:30:00Z","interval_seconds":1.5}`, `{"kind":"fixed","first_reset_at":null,"interval_seconds":149}`, `{"kind":"fixed","first_reset_at":"2026-10-14T12:30:00Z","interval_seconds":149,"kind":"fixed"}`, `{"kind":"fixed","first_reset_at":"2026-10-14T12:30:00Z","interval_seconds":149,"extra":1}`} {
		if json.Unmarshal([]byte(raw), &FixedResetPolicy{}) == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
	mode := NodeUsageModeOutboundOnly
	old := NodeQuotaRequest{NodeID: "node", ReceivedNodeQuota: ReceivedNodeQuota{PolicyID: NodeQuotaContentID(5, mode), NodeQuotaBytes: 5, NodeUsageMode: mode}}
	raw, _ := json.Marshal(old)
	if strings.Contains(string(raw), "reset_policy") {
		t.Fatal(string(raw))
	}
	got, err := DecodeNodeQuotaRequest(raw)
	if err != nil || got.ResetPolicyPresent {
		t.Fatalf("%+v %v", got, err)
	}
	old.ResetPolicy = &p
	old.ResetPolicyPresent = true
	old.PolicyID = NodeQuotaContentID(5, mode, &p)
	raw, _ = json.Marshal(old)
	got, err = DecodeNodeQuotaRequest(raw)
	if err != nil || !got.ResetPolicyPresent || !SameResetPolicy(got.ResetPolicy, &p) {
		t.Fatalf("%s %+v %v", raw, got, err)
	}
	old.ResetPolicy = nil
	old.PolicyID = NodeQuotaContentID(5, mode, nil)
	raw, _ = json.Marshal(old)
	if !strings.Contains(string(raw), `"reset_policy":null`) {
		t.Fatal(string(raw))
	}
	if _, err = DecodeNodeQuotaRequest(raw); err != nil {
		t.Fatal(err)
	}
	due, ok := p.LatestDue(p.FirstResetAt.Add(4*149*time.Second + time.Second))
	if !ok || !due.Equal(p.FirstResetAt.Add(4*149*time.Second)) {
		t.Fatal(due)
	}
}
