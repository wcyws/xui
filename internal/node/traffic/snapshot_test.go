package traffic

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/node/state/counters"
)

func TestTrafficSnapshotterMapsCountersInListOrder(t *testing.T) {
	clientBTime := time.Date(2026, 9, 20, 10, 11, 12, 123456789, time.UTC)
	clientATime := time.Date(2026, 9, 20, 10, 11, 13, 987654321, time.UTC)
	inboundZTime := time.Date(2026, 9, 20, 10, 11, 14, 0, time.UTC)
	inboundATime := time.Date(2026, 9, 20, 10, 11, 15, 1, time.UTC)
	outboundBTime := time.Date(2026, 9, 20, 10, 11, 16, 2, time.UTC)
	outboundATime := time.Date(2026, 9, 20, 10, 11, 17, 3, time.UTC)
	nodeTime := time.Date(2026, 9, 20, 10, 11, 18, 4, time.UTC)
	lister := &snapshotCounterLister{items: []counters.TrafficCounter{
		{Scope: counters.TrafficScope{Type: "client", ID: "client-b"}, UplinkTotal: 2, DownlinkTotal: 3, CycleUsage: 4, UpdatedAt: clientBTime},
		{Scope: counters.TrafficScope{Type: "inbound", ID: "inbound-z"}, UplinkTotal: 5, DownlinkTotal: 6, CycleUsage: 7, UpdatedAt: inboundZTime},
		{Scope: counters.TrafficScope{Type: "client", ID: "client-a"}, UplinkTotal: 8, DownlinkTotal: 9, CycleUsage: 10, UpdatedAt: clientATime},
		{Scope: counters.TrafficScope{Type: "outbound", ID: "outbound-b"}, UplinkTotal: 11, DownlinkTotal: 12, CycleUsage: 13, UpdatedAt: outboundBTime},
		{Scope: counters.TrafficScope{Type: "node", ID: "node-a"}, UplinkTotal: 14, DownlinkTotal: 15, CycleUsage: 16, UpdatedAt: nodeTime},
		{Scope: counters.TrafficScope{Type: "inbound", ID: "inbound-a"}, UplinkTotal: 17, DownlinkTotal: 18, CycleUsage: 19, UpdatedAt: inboundATime},
		{Scope: counters.TrafficScope{Type: "outbound", ID: "outbound-a"}, UplinkTotal: 20, DownlinkTotal: 21, CycleUsage: 22, UpdatedAt: outboundATime},
	}}

	got, err := NewTrafficSnapshotter("node-a", lister).SnapshotTraffic()
	if err != nil {
		t.Fatalf("SnapshotTraffic() error = %v", err)
	}
	want := trafficcontract.TrafficContributionSnapshot{
		NodeID: "node-a",
		Source: "persisted_node_counters",
		Node: &trafficcontract.NodeTrafficObservation{
			InboundTotal: 14, OutboundTotal: 15, CycleUsage: 16, UpdatedAt: nodeTime,
		},
		Clients: []trafficcontract.DirectionalTrafficObservation{
			{ScopeID: "client-b", UplinkTotal: 2, DownlinkTotal: 3, CycleUsage: 4, UpdatedAt: clientBTime},
			{ScopeID: "client-a", UplinkTotal: 8, DownlinkTotal: 9, CycleUsage: 10, UpdatedAt: clientATime},
		},
		Inbounds: []trafficcontract.DirectionalTrafficObservation{
			{ScopeID: "inbound-z", UplinkTotal: 5, DownlinkTotal: 6, CycleUsage: 7, UpdatedAt: inboundZTime},
			{ScopeID: "inbound-a", UplinkTotal: 17, DownlinkTotal: 18, CycleUsage: 19, UpdatedAt: inboundATime},
		},
		Outbounds: []trafficcontract.DirectionalTrafficObservation{
			{ScopeID: "outbound-b", UplinkTotal: 11, DownlinkTotal: 12, CycleUsage: 13, UpdatedAt: outboundBTime},
			{ScopeID: "outbound-a", UplinkTotal: 20, DownlinkTotal: 21, CycleUsage: 22, UpdatedAt: outboundATime},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SnapshotTraffic() = %#v, want %#v", got, want)
	}
	if !reflect.DeepEqual(lister.filters, []counters.CounterFilter{{}}) {
		t.Fatalf("List() filters = %#v, want one unrestricted filter", lister.filters)
	}

	wire, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal(snapshot) error = %v", err)
	}
	if string(wire) != `{"node_id":"node-a","source":"persisted_node_counters","node":{"inbound_total":14,"outbound_total":15,"cycle_usage":16,"updated_at":"2026-09-20T10:11:18.000000004Z"},"clients":[{"scope_id":"client-b","uplink_total":2,"downlink_total":3,"cycle_usage":4,"updated_at":"2026-09-20T10:11:12.123456789Z"},{"scope_id":"client-a","uplink_total":8,"downlink_total":9,"cycle_usage":10,"updated_at":"2026-09-20T10:11:13.987654321Z"}],"inbounds":[{"scope_id":"inbound-z","uplink_total":5,"downlink_total":6,"cycle_usage":7,"updated_at":"2026-09-20T10:11:14Z"},{"scope_id":"inbound-a","uplink_total":17,"downlink_total":18,"cycle_usage":19,"updated_at":"2026-09-20T10:11:15.000000001Z"}],"outbounds":[{"scope_id":"outbound-b","uplink_total":11,"downlink_total":12,"cycle_usage":13,"updated_at":"2026-09-20T10:11:16.000000002Z"},{"scope_id":"outbound-a","uplink_total":20,"downlink_total":21,"cycle_usage":22,"updated_at":"2026-09-20T10:11:17.000000003Z"}]}` {
		t.Fatalf("snapshot JSON = %s, want frozen wire shape", wire)
	}
}

func TestTrafficSnapshotterReturnsEmptySnapshotWithoutNode(t *testing.T) {
	lister := &snapshotCounterLister{items: []counters.TrafficCounter{{
		Scope:       counters.TrafficScope{Type: "client", ID: "client-a"},
		UplinkTotal: 100, DownlinkTotal: 60, CycleUsage: 20,
		UpdatedAt: time.Date(2026, 9, 20, 12, 0, 0, 0, time.UTC),
	}}}

	got, err := NewTrafficSnapshotter("node-a", lister).SnapshotTraffic()
	if err != nil {
		t.Fatalf("SnapshotTraffic() error = %v", err)
	}
	if got.Node != nil || len(got.Clients) != 1 || len(got.Inbounds) != 0 || len(got.Outbounds) != 0 {
		t.Fatalf("SnapshotTraffic() = %#v, want client-only snapshot with nil node", got)
	}
	if got.Clients == nil || got.Inbounds == nil || got.Outbounds == nil {
		t.Fatalf("empty snapshot lists = clients=%#v inbounds=%#v outbounds=%#v, want non-nil empty lists", got.Clients, got.Inbounds, got.Outbounds)
	}

	empty, err := NewTrafficSnapshotter("node-a", &snapshotCounterLister{}).SnapshotTraffic()
	if err != nil {
		t.Fatalf("empty SnapshotTraffic() error = %v", err)
	}
	if empty.Node != nil || len(empty.Clients) != 0 || len(empty.Inbounds) != 0 || len(empty.Outbounds) != 0 {
		t.Fatalf("empty SnapshotTraffic() = %#v, want nil node and three empty lists", empty)
	}
	wire, err := json.Marshal(empty)
	if err != nil {
		t.Fatalf("json.Marshal(empty snapshot) error = %v", err)
	}
	if string(wire) != `{"node_id":"node-a","source":"persisted_node_counters","node":null,"clients":[],"inbounds":[],"outbounds":[]}` {
		t.Fatalf("empty snapshot JSON = %s, want node:null and empty arrays", wire)
	}
}

func TestTrafficSnapshotterPreservesListCauseAndRejectsInvalidScopeIdentity(t *testing.T) {
	listCause := errors.New("list failed")
	lister := &snapshotCounterLister{err: listCause}
	got, err := NewTrafficSnapshotter("node-a", lister).SnapshotTraffic()
	if err == nil || !errors.Is(err, listCause) {
		t.Fatalf("List error = %v, want wrapped cause", err)
	}
	if !reflect.DeepEqual(got, trafficcontract.TrafficContributionSnapshot{}) {
		t.Fatalf("List error snapshot = %#v, want zero DTO", got)
	}

	for _, test := range []struct {
		name  string
		items []counters.TrafficCounter
		want  string
	}{
		{
			name:  "node identity",
			items: []counters.TrafficCounter{{Scope: counters.TrafficScope{Type: "node", ID: "other-node"}}},
			want:  "node counter scope id",
		},
		{
			name:  "unsupported scope",
			items: []counters.TrafficCounter{{Scope: counters.TrafficScope{Type: "raw", ID: "raw-a"}}},
			want:  "unsupported counter scope type",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := NewTrafficSnapshotter("node-a", &snapshotCounterLister{items: test.items}).SnapshotTraffic()
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("SnapshotTraffic() error = %v, want %q", err, test.want)
			}
			if !reflect.DeepEqual(got, trafficcontract.TrafficContributionSnapshot{}) {
				t.Fatalf("invalid snapshot = %#v, want zero DTO", got)
			}
		})
	}
}

func TestTrafficSnapshotterRejectsMissingDependencies(t *testing.T) {
	for _, test := range []struct {
		name        string
		snapshotter *TrafficSnapshotter
	}{
		{name: "nil receiver", snapshotter: nil},
		{name: "empty node id", snapshotter: NewTrafficSnapshotter("", &snapshotCounterLister{})},
		{name: "nil lister", snapshotter: NewTrafficSnapshotter("node-a", nil)},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := test.snapshotter.SnapshotTraffic()
			if err == nil {
				t.Fatal("SnapshotTraffic() error = nil, want dependency error")
			}
			if !reflect.DeepEqual(got, trafficcontract.TrafficContributionSnapshot{}) {
				t.Fatalf("dependency error snapshot = %#v, want zero DTO", got)
			}
		})
	}
}

type snapshotCounterLister struct {
	items   []counters.TrafficCounter
	err     error
	filters []counters.CounterFilter
}

func (l *snapshotCounterLister) List(filter counters.CounterFilter) ([]counters.TrafficCounter, error) {
	l.filters = append(l.filters, filter)
	return l.items, l.err
}
