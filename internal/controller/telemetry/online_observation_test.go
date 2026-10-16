//go:build linux

package telemetry

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/metrics"
)

type onlineSaved struct{ raw []byte }

func (r onlineSaved) GetObservation(context.Context, string) (*SavedNodeObservation, error) {
	return &SavedNodeObservation{NodeID: "n", ReceivedAt: time.Date(2026, 10, 16, 1, 0, 0, 0, time.UTC), Raw: r.raw}, nil
}

func TestOnlineOptionalWireSavedTargetAndProjection(t *testing.T) {
	section := func(v any) map[string]any { return map[string]any{"value": v, "duration_ns": 1, "error": nil} }
	fields := map[string]any{"schema_version": SnapshotSchemaVersion, "system": section(map[string]any{}), "xray": section(map[string]any{}), "running_config": section(nil), "traffic": section(map[string]any{"node_id": "n"}), "certificates": section([]any{})}
	build := func() []byte {
		b, e := json.Marshal(map[string]any{"type": "response", "request_id": "online-proof", "ok": true, "data": fields})
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	old, e := ParseNodeSnapshot(build())
	if e != nil || old.XrayOnline != nil {
		t.Fatal(e, old)
	}
	value := metrics.XrayOnline{NodeID: "n", Source: metrics.XrayOnlineSource, RevisionID: "r", CoreType: "xray", CoreVersion: "26.7.28", ObservedAt: time.Date(2026, 10, 16, 0, 0, 0, 0, time.UTC), ClientIDs: []string{}}
	fields["xray_online"] = section(value)
	raw := build()
	view, e := NewSavedObservationViewReader(onlineSaved{raw})(context.Background(), "n")
	if e != nil || view.XrayOnline == nil || view.XrayOnline.Error != nil || view.XrayOnline.Value.ClientIDs == nil || len(view.XrayOnline.Value.ClientIDs) != 0 {
		t.Fatal(e, view)
	}
	value.NodeID = "other"
	fields["xray_online"] = section(value)
	wrong, e := ParseNodeSnapshot(build())
	if e != nil {
		t.Fatal(e)
	}
	if observationTargetMatches("n", wrong) == nil {
		t.Fatal("complete storage accepted wrong target")
	}
	if _, e := NewSavedObservationViewReader(onlineSaved{build()})(context.Background(), "n"); e == nil {
		t.Fatal("safe GET accepted wrong target")
	}
	fields["xray_online"] = section(map[string]any{"node_id": "n"})
	broken, e := ParseNodeSnapshot(build())
	if e != nil || broken.XrayOnline.Error == nil || broken.Traffic.Value.NodeID != "n" {
		t.Fatal(e, broken)
	}
	fields["xray_online"] = map[string]any{"value": value, "duration_ns": 1, "error": "private /etc/config credential"}
	failed, e := ParseNodeSnapshot(build())
	if e != nil {
		t.Fatal(e)
	}
	safe := projectObservation(failed)
	b, _ := json.Marshal(safe)
	if safe.XrayOnline.Value != nil || *safe.XrayOnline.Error != "xray_online.read_failed" || strings.Contains(string(b), "private") {
		t.Fatal(string(b))
	}
}
