package traffic

import (
	"context"
	"errors"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/nodes"
)

type NodeObservationReader interface {
	GetNodeDetail(context.Context, string) (nodes.SavedNodeDetail, error)
}

type ObservedClientB struct {
	Eligible  bool       `json:"eligible"`
	Reason    string     `json:"reason"`
	ExpiresAt *time.Time `json:"expires_at"`
}
type CenterBObservation struct {
	Value         *ObservedClientB `json:"value"`
	UnknownReason *string          `json:"unknown_reason"`
	ReadAt        time.Time        `json:"read_at"`
}
type ClientNodeObservation struct {
	NodeID         string           `json:"node_id"`
	NodeAlias      string           `json:"node_alias"`
	BindingEnabled bool             `json:"binding_enabled"`
	Value          *ObservedClientB `json:"value"`
	UnknownReason  *string          `json:"unknown_reason"`
	ObservedAt     *time.Time       `json:"observed_at"`
	ReceivedAt     *time.Time       `json:"received_at"`
	ReadAt         time.Time        `json:"read_at"`
	Comparison     string           `json:"comparison"`
}
type ClientObservation struct {
	ClientID string                  `json:"client_id"`
	CenterB  CenterBObservation      `json:"center_b"`
	Nodes    []ClientNodeObservation `json:"nodes"`
}

// ClientObservationReader compares one current center read with each current
// binding's historical observation. These reads are not an atomic snapshot.
type ClientObservationReader struct {
	bindings    EligibilityNodeReader
	eligibility ClientEligibilityReader
	nodes       NodeObservationReader
}

func NewClientObservationReader(bindings EligibilityNodeReader, eligibility ClientEligibilityReader, nodes NodeObservationReader) *ClientObservationReader {
	return &ClientObservationReader{bindings: bindings, eligibility: eligibility, nodes: nodes}
}
func (r *ClientObservationReader) GetClientObservation(ctx context.Context, id string) (ClientObservation, error) {
	if id == "" {
		return ClientObservation{}, derrors.Invalid("client id is required", "traffic.GetClientObservation")
	}
	if r == nil || r.bindings == nil || r.eligibility == nil || r.nodes == nil {
		return ClientObservation{}, derrors.Unavailable("client observation reader is unavailable", "traffic.GetClientObservation")
	}
	bindings, err := r.bindings.ListClientNodes(ctx, id)
	if err != nil {
		return ClientObservation{}, err
	}
	now := time.Now().UTC()
	result := ClientObservation{ClientID: id, CenterB: CenterBObservation{ReadAt: now}, Nodes: make([]ClientNodeObservation, 0, len(bindings))}
	e, err := r.eligibility.GetClientEligibility(ctx, id, now)
	if err != nil {
		if !errors.Is(err, derrors.ErrNotFound) {
			return ClientObservation{}, err
		}
		result.CenterB.UnknownReason = observationReason("client_policy_missing")
	} else {
		result.CenterB.Value = clientB(e.Eligible, string(e.Reason), e.ExpiresAt)
	}
	for _, b := range bindings {
		detail, err := r.nodes.GetNodeDetail(ctx, b.Binding.NodeID)
		if err != nil {
			return ClientObservation{}, err
		}
		n := ClientNodeObservation{NodeID: b.Binding.NodeID, NodeAlias: detail.Node.Alias, BindingEnabled: b.Binding.Enabled, ReadAt: detail.ReadAt, Comparison: "unknown"}
		n.Value, n.UnknownReason, n.ObservedAt, n.ReceivedAt = observedClientB(detail.Observation, id)
		if n.Value != nil && result.CenterB.Value != nil {
			n.Comparison = "different"
			if sameClientB(*n.Value, *result.CenterB.Value) {
				n.Comparison = "same"
			}
		}
		result.Nodes = append(result.Nodes, n)
	}
	return result, nil
}
func observationReason(reason string) *string { return &reason }
func clientB(eligible bool, reason string, expiry *time.Time) *ObservedClientB {
	var utc *time.Time
	if expiry != nil {
		t := expiry.UTC()
		utc = &t
	}
	return &ObservedClientB{Eligible: eligible, Reason: reason, ExpiresAt: utc}
}
func observedClientB(o *nodes.SavedObservationView, id string) (*ObservedClientB, *string, *time.Time, *time.Time) {
	if o == nil {
		return nil, observationReason("observation_missing"), nil, nil
	}
	received := o.ReceivedAt.UTC()
	c := o.RuntimeConfirmation
	if c == nil {
		return nil, observationReason("confirmation_missing"), nil, &received
	}
	if c.Error != nil || c.Value == nil {
		return nil, observationReason("confirmation_unavailable"), nil, &received
	}
	v := c.Value
	var observed *time.Time
	if !v.ObservedAt.IsZero() {
		t := v.ObservedAt.UTC()
		observed = &t
	}
	if !v.Confirmed {
		return nil, observationReason(v.Reason), observed, &received
	}
	if v.Limits == nil {
		return nil, observationReason("confirmation_unavailable"), observed, &received
	}
	for _, e := range v.Limits.ClientEligibilities {
		if e.ClientID == id {
			return clientB(e.Eligible, e.Reason, e.ExpiresAt), nil, observed, &received
		}
	}
	return nil, observationReason("client_missing"), observed, &received
}
func sameClientB(a, b ObservedClientB) bool {
	if a.Eligible != b.Eligible || a.Reason != b.Reason {
		return false
	}
	if a.ExpiresAt == nil || b.ExpiresAt == nil {
		return a.ExpiresAt == nil && b.ExpiresAt == nil
	}
	return a.ExpiresAt.Equal(*b.ExpiresAt)
}
