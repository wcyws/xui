// Package traffic defines shared traffic contribution contracts.
package traffic

import (
	"errors"
	"math"
	"time"
)

// TrafficContributionSnapshot is the persisted Node traffic contribution
// exported for later consumers. It contains only committed counter values;
// Source identifies persistence origin and does not claim complete collection
// or freshness.
type TrafficContributionSnapshot struct {
	NodeID    string                          `json:"node_id"`
	Source    string                          `json:"source"` // Persistence origin, not collection completeness or freshness.
	Node      *NodeTrafficObservation         `json:"node"`
	Clients   []DirectionalTrafficObservation `json:"clients"`
	Inbounds  []DirectionalTrafficObservation `json:"inbounds"`
	Outbounds []DirectionalTrafficObservation `json:"outbounds"`
	Recovery  *NodeRecoveryBasis              `json:"recovery,omitempty"`
}

// NodeRecoveryBasis is created only by an explicit, centrally coordinated Node
// restore. It describes contribution coordinates, never measured counters.
// Keeping the complete previous basis on the Node also lets an older restored
// Controller consume this evidence through its ordinary contribution ingest.
type NodeRecoveryBasis struct {
	Kind          string                `json:"kind"`
	NodeID        string                `json:"node_id"`
	RestoreID     string                `json:"restore_id"`
	PackageSHA256 string                `json:"package_sha256"`
	EstablishedAt time.Time             `json:"established_at"`
	Clients       []RecoveryClientBasis `json:"clients"`
	Previous      *NodeRecoveryBasis    `json:"previous,omitempty"`
}

type RecoveryClientBasis struct {
	ClientID       string `json:"client_id"`
	StartUplink    int64  `json:"start_uplink"`
	StartDownlink  int64  `json:"start_downlink"`
	BookedUplink   int64  `json:"booked_uplink"`
	BookedDownlink int64  `json:"booked_downlink"`
}

// NodeTrafficObservation is the persisted Node counter observation. The two
// totals retain the Node counter's inbound-total and outbound-total lanes.
// UpdatedAt is only this row's persisted write time, not a unified collection
// timestamp.
type NodeTrafficObservation struct {
	InboundTotal  int64     `json:"inbound_total"`
	OutboundTotal int64     `json:"outbound_total"`
	CycleUsage    int64     `json:"cycle_usage"`
	UpdatedAt     time.Time `json:"updated_at"` // This row's persisted write time.
}

// DirectionalTrafficObservation is one persisted client, inbound, or
// outbound counter observation. For clients, lifetime totals are independent
// of the local cycle and the center B cycle; CycleUsage remains the persisted
// local cycle value. UpdatedAt is only this row's persisted write time.
type DirectionalTrafficObservation struct {
	ScopeID       string    `json:"scope_id"`
	UplinkTotal   int64     `json:"uplink_total"`
	DownlinkTotal int64     `json:"downlink_total"`
	CycleUsage    int64     `json:"cycle_usage"`
	UpdatedAt     time.Time `json:"updated_at"` // This row's persisted write time.
}

const ExplicitNodeRestore = "explicit_node_restore"

// ContributionCoordinates projects measured S into the already-established
// contribution coordinate E=S+(H-S0). The caller still uses the original
// positive-directional-delta transaction; this never changes S or its time.
func ContributionCoordinates(s TrafficContributionSnapshot, c DirectionalTrafficObservation) (int64, int64, error) {
	if s.Recovery == nil {
		return c.UplinkTotal, c.DownlinkTotal, nil
	}
	r := s.Recovery
	if r.Kind != ExplicitNodeRestore || r.NodeID != s.NodeID || r.RestoreID == "" || len(r.PackageSHA256) != 64 || r.EstablishedAt.IsZero() {
		return 0, 0, errors.New("invalid explicit Node recovery basis")
	}
	for _, b := range r.Clients {
		if b.ClientID != c.ScopeID {
			continue
		}
		if b.StartUplink < 0 || b.StartDownlink < 0 || b.BookedUplink < b.StartUplink || b.BookedDownlink < b.StartDownlink || c.UplinkTotal < b.StartUplink || c.DownlinkTotal < b.StartDownlink {
			return 0, 0, errors.New("Node recovery counter precedes its explicit baseline")
		}
		up, down := b.BookedUplink-b.StartUplink, b.BookedDownlink-b.StartDownlink
		if c.UplinkTotal > math.MaxInt64-up || c.DownlinkTotal > math.MaxInt64-down {
			return 0, 0, errors.New("Node recovery contribution overflows int64")
		}
		return c.UplinkTotal + up, c.DownlinkTotal + down, nil
	}
	// New Clients created after this restore retain their normal coordinate.
	return c.UplinkTotal, c.DownlinkTotal, nil
}
