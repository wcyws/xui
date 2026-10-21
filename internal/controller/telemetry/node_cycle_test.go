//go:build linux

package telemetry

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
)

func TestNodeCycleOptionalSectionAndTarget(t *testing.T) {
	section := func(v any) any { return map[string]any{"value": v, "duration_ns": 1, "error": nil} }
	fields := map[string]any{"schema_version": SnapshotSchemaVersion, "system": section(map[string]any{}), "xray": section(map[string]any{}), "running_config": section(nil), "traffic": section(map[string]any{"node_id": "n"}), "certificates": section(nil)}
	encode := func() []byte {
		b, e := json.Marshal(map[string]any{"type": "response", "request_id": "proof", "ok": true, "data": fields})
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	raw := encode()
	var envelope map[string]any
	_ = json.Unmarshal(raw, &envelope)
	envelope["type"] = command.ResponseType
	build := func() []byte { envelope["data"] = fields; b, _ := json.Marshal(envelope); return b }
	old, e := ParseNodeSnapshot(build())
	if e != nil || old.NodeACycle != nil {
		t.Fatalf("%+v %v", old, e)
	}
	fields["node_a_cycle"] = map[string]any{"value": map[string]any{"node_id": "n"}, "duration_ns": 1, "error": nil}
	bad, e := ParseNodeSnapshot(build())
	if e != nil || bad.NodeACycle == nil || bad.NodeACycle.Error == nil || bad.Traffic.Value.NodeID != "n" {
		t.Fatalf("%+v %v", bad, e)
	}
	now := time.Date(2026, 10, 14, 12, 0, 0, 0, time.UTC)
	fields["node_a_cycle"] = section(policy.NodeACycleObservation{NodeID: "other", ObservedAt: now})
	mismatched, e := ParseNodeSnapshot(build())
	if e != nil || mismatched.NodeACycle.Error != nil {
		t.Fatal(e)
	}
	if observationTargetMatches("n", mismatched) == nil {
		t.Fatal("accepted wrong target")
	}
	fields["node_a_cycle"] = section(policy.NodeACycleObservation{NodeID: "n", ObservedAt: now})
	good, e := ParseNodeSnapshot(build())
	if e != nil || observationTargetMatches("n", good) != nil {
		t.Fatal(e)
	}
	safe := projectObservation(good)
	if safe.NodeACycle == nil || safe.NodeACycle.Value.NodeID != "n" {
		t.Fatal(safe)
	}
	for _, kind := range []string{"daily", "weekly", "monthly", "fixed"} {
		p := &policy.FixedResetPolicy{Kind: kind, FirstResetAt: now}
		if kind == "fixed" {
			p.IntervalSeconds = 61
		}
		id := p.ID()
		fields["node_a_cycle"] = section(policy.NodeACycleObservation{NodeID: "n", ObservedAt: now, ResetPolicy: p, PlanID: &id, NextResetAt: &now})
		parsed, err := ParseNodeSnapshot(build())
		if err != nil || parsed.NodeACycle.Error != nil {
			t.Fatal(parsed, err)
		}
		v := projectObservation(parsed)
		raw, err := json.Marshal(v.NodeACycle.Value.ResetPolicy)
		if err != nil {
			t.Fatal(err)
		}
		var keys map[string]json.RawMessage
		json.Unmarshal(raw, &keys)
		if kind == "fixed" {
			if string(keys["interval_seconds"]) != `"61"` || len(keys) != 3 {
				t.Fatal(string(raw))
			}
		} else if len(keys) != 2 || keys["interval_seconds"] != nil {
			t.Fatal(string(raw))
		}
	}
}
