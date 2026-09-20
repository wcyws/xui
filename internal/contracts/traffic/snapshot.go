// Package traffic defines shared traffic contribution contracts.
package traffic

import "time"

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
