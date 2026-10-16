//go:build linux

package telemetry_test

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/telemetry"
)

func TestProjectScopeSampleOriginalRowsAndAvailability(t *testing.T) {
	raw := completeRaw("scope-node", 9007199254741217, nil, nil)
	sample := telemetry.TrafficSample{SampleID: 9007199254740993, SavedNodeObservation: telemetry.SavedNodeObservation{NodeID: "scope-node", ReceivedAt: time.Now(), Raw: raw}}
	for _, c := range []struct {
		scope, state string
		rows         int
	}{{"client", "available", 1}, {"inbound", "available", 0}, {"outbound", "scope_unavailable", 0}} {
		v, err := telemetry.ProjectScopeSample(sample, c.scope)
		if err != nil || v.State != c.state || len(v.Rows) != c.rows || v.Source == nil {
			t.Fatal(v, err)
		}
		if c.scope == "client" && (v.Rows[0].UplinkTotal != "9007199254741217" || v.Rows[0].ScopeID != "complete-client" || v.SampleID != "9007199254740993" || v.Rows[0].UpdatedAt.Format(time.RFC3339) != "2021-04-05T06:07:08Z") {
			t.Fatal(v)
		}
		if c.scope == "inbound" && v.Rows == nil {
			t.Fatal("successful empty became null")
		}
		if c.scope == "outbound" && v.Rows != nil {
			t.Fatal("unavailable became empty")
		}
	}
	for _, c := range []struct {
		raw   []byte
		state string
	}{
		{completeRaw("scope-node", 0, "private path", nil), "traffic_error"},
		{bytes.Replace(raw, []byte(`"persisted_node_counters"`), []byte(`"other"`), 1), "source_mismatch"},
		{bytes.Replace(raw, []byte(`"node_id":"scope-node"`), []byte(`"node_id":""`), 1), "source_mismatch"},
	} {
		sample.Raw = c.raw
		v, err := telemetry.ProjectScopeSample(sample, "client")
		if err != nil || v.State != c.state || v.Rows != nil || v.Source != nil {
			t.Fatal(v, err)
		}
	}
	sample.Raw = completeRaw("scope-node", 0, nil, nil)
	v, err := telemetry.ProjectScopeSample(sample, "client")
	if err != nil || v.Rows[0].UplinkTotal != "0" {
		t.Fatal(v, err)
	}
	// The complete parser and successful related targets gate the whole projection.
	confirmation := map[string]any{"node_id": "wrong", "revision_id": "", "core_type": "", "core_version": "", "core_boot_id": "", "observed_at": "2026-10-16T00:00:00Z", "confirmed": false, "reason": "no_live_window", "limits": nil}
	for _, broken := range [][]byte{[]byte("bad raw private"), completeRaw("wrong", 1, nil, nil), completeRaw("scope-node", 1, nil, confirmation), bytes.Replace(raw, []byte(`"system":{`), []byte(`"system":null,"discard":{`), 1)} {
		sample.Raw = broken
		if v, err := telemetry.ProjectScopeSample(sample, "client"); err == nil {
			t.Fatal("accepted bad complete observation", v, string(broken))
		}
	}
	// A syntactically valid successful Node A extension must match too.
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatal(err)
	}
	var data map[string]json.RawMessage
	if err := json.Unmarshal(envelope["data"], &data); err != nil {
		t.Fatal(err)
	}
	data["node_a_cycle"] = json.RawMessage(`{"value":{"node_id":"wrong","reset_policy":null,"plan_id":null,"next_reset_at":null,"last_reset_at":null,"last_committed_at":null,"execution":null,"failure_phase":null,"observed_at":"2026-10-16T00:00:00Z"},"duration_ns":1,"error":null}`)
	envelope["data"], _ = json.Marshal(data)
	sample.Raw, _ = json.Marshal(envelope)
	if _, err := telemetry.ProjectScopeSample(sample, "client"); err == nil {
		t.Fatal("accepted mismatched successful Node A target")
	}
	// No private raw/errors, unrelated Node/system data or default values escape.
	sample.Raw = raw
	v, _ = telemetry.ProjectScopeSample(sample, "client")
	b, _ := json.Marshal(v)
	for _, private := range []string{"private", "memory", "node_id", "inbound_total"} {
		if bytes.Contains(b, []byte(private)) {
			t.Fatal(string(b))
		}
	}
}
