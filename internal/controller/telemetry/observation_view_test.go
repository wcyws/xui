//go:build linux

package telemetry

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/metrics"
	"github.com/wcyws/xui/internal/node/state/slots"
)

func TestObservationProjectionCompleteLimitsAndSafeFields(t *testing.T) {
	at := time.Date(2021, 2, 3, 4, 5, 6, 0, time.UTC)
	failure := "private stderr /etc/private secret"
	o := NodeObservation{
		RunningConfig:       NodeObservationSection[*slots.RunningConfigState]{Value: &slots.RunningConfigState{SourceRevisionID: "source", RequestedRevisionID: "request", RunningRevisionID: "running", BinaryPath: "/private/binary", ConfigPath: "/private/config"}},
		Certificates:        NodeObservationSection[[]cert.CertificateSnapshot]{Value: []cert.CertificateSnapshot{{ProfileID: "profile", CertificatePath: "/private/certificate", DNSNames: []string{"a.test"}, NotAfter: at, LastResult: cert.InstallationResult{Stage: "install", Outcome: "failed", Time: at, FailureStep: "commit"}}}},
		System:              NodeObservationSection[metrics.SystemMetrics]{Error: &failure},
		RuntimeConfirmation: &NodeObservationSection[metrics.RuntimeConfirmation]{DurationNS: 9007199254740995, Value: metrics.RuntimeConfirmation{NodeID: "node", RevisionID: "old", CoreType: "xray", CoreVersion: "v", CoreBootID: "private-boot", ObservedAt: at, Confirmed: true, Limits: &metrics.RuntimeLimits{NodeUsageMode: trafficpolicy.NodeUsageModeSumInOut, NodeQuotaBytes: 9223372036854775807, NodeCycleUsage: 9007199254741217, ClientEligibilities: []metrics.RuntimeEligibility{{ClientID: "eligible", Eligible: true, ExpiresAt: &at}, {ClientID: "denied", Eligible: false, Reason: "disabled"}}, Decisions: []metrics.RuntimeDecision{{Scope: metrics.RuntimeScope{Type: "node", ID: "node"}, Allowed: true}, {Scope: metrics.RuntimeScope{Type: "client", ID: "denied"}, Allowed: false, Reason: "disabled"}}}}},
	}
	v := projectObservation(o)
	limits := v.RuntimeConfirmation.Value.Limits
	if limits.NodeQuotaBytes != "9223372036854775807" || limits.NodeCycleUsage != "9007199254741217" || v.RuntimeConfirmation.DurationNS != "9007199254740995" || len(limits.ClientEligibilities) != 2 || limits.ClientEligibilities[0].ExpiresAt == nil || limits.ClientEligibilities[1].ExpiresAt != nil || limits.Decisions[0].Scope.Type != "node" || limits.Decisions[1].Scope.ID != "denied" {
		t.Fatal(v)
	}
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"/private/", "private-boot", "private stderr", "binaryPath", "configPath", "certificate_path", "core_boot_id"} {
		if strings.Contains(string(b), secret) {
			t.Fatalf("unsafe field %s in %s", secret, b)
		}
	}
	if v.System.Value.Memory != nil || v.System.Value.Network != nil || v.System.Error == nil || *v.System.Error != "section_failed" || v.Certificates.Value[0].LastResult.FailureStep != "commit" {
		t.Fatal(v)
	}
	o.RuntimeConfirmation.Error = &failure
	v = projectObservation(o)
	if v.RuntimeConfirmation.Value != nil || v.RuntimeConfirmation.Error == nil {
		t.Fatal("failed confirmation was consumable", v)
	}
}
