package traffic

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/nodes"
)

type observationBindings struct {
	calls *[]string
	err   error
}

func (b observationBindings) ListClientNodes(context.Context, string) ([]ClientNodeView, error) {
	*b.calls = append(*b.calls, "bindings")
	return []ClientNodeView{{Binding: clients.NodeClientBinding{NodeID: "n", Enabled: false}}}, b.err
}

type observationEligibility struct {
	calls *[]string
	err   error
}

func (e observationEligibility) GetClientEligibility(_ context.Context, id string, at time.Time) (ClientEligibility, error) {
	*e.calls = append(*e.calls, "center")
	return ClientEligibility{ClientID: id, Eligible: true}, e.err
}

type observationNode struct {
	calls *[]string
	err   error
}

func (n observationNode) GetNodeDetail(context.Context, string) (nodes.SavedNodeDetail, error) {
	*n.calls = append(*n.calls, "node")
	return nodes.SavedNodeDetail{ReadAt: time.Now().UTC()}, n.err
}
func TestClientObservationReadOrderAndOriginalCause(t *testing.T) {
	for _, failure := range []string{"", "bindings", "center", "node"} {
		t.Run(failure, func(t *testing.T) {
			calls := []string{}
			cause := errors.New("real reader cause")
			b := observationBindings{calls: &calls}
			e := observationEligibility{calls: &calls}
			n := observationNode{calls: &calls}
			want := []string{"bindings", "center", "node"}
			switch failure {
			case "bindings":
				b.err = cause
				want = want[:1]
			case "center":
				e.err = cause
				want = want[:2]
			case "node":
				n.err = cause
			}
			v, err := NewClientObservationReader(b, e, n).GetClientObservation(context.Background(), "exact")
			if !reflect.DeepEqual(calls, want) {
				t.Fatal(calls)
			}
			if failure != "" {
				if !errors.Is(err, cause) || !reflect.DeepEqual(v, ClientObservation{}) {
					t.Fatal(v, err)
				}
			} else if err != nil || v.Nodes[0].Comparison != "unknown" || v.Nodes[0].BindingEnabled {
				t.Fatal(v, err)
			}
		})
	}
}
func TestObservedClientBUnknownAndExactFields(t *testing.T) {
	at := time.Date(2026, 10, 10, 1, 2, 3, 4, time.UTC)
	expiry := at.Add(time.Hour)
	value := func() *nodes.ObservedConfirmation {
		return &nodes.ObservedConfirmation{Confirmed: true, ObservedAt: at, Limits: &nodes.ObservedLimits{ClientEligibilities: []nodes.ObservedEligibility{{ClientID: "other", Eligible: false, Reason: "disabled"}, {ClientID: "exact", Eligible: true, ExpiresAt: &expiry}}, Decisions: []nodes.ObservedDecision{{Scope: nodes.ObservedScope{Type: "client", ID: "exact"}, Allowed: false, Reason: "node_quota"}}}}
	}
	for _, reason := range []string{"observation_missing", "confirmation_missing", "confirmation_unavailable", "no_live_window", "window_invalid", "limits_unconfirmed", "client_missing", ""} {
		t.Run(reason, func(t *testing.T) {
			v := value()
			o := &nodes.SavedObservationView{ReceivedAt: at.Add(time.Second), RuntimeConfirmation: &nodes.ObservationSection[*nodes.ObservedConfirmation]{Value: v}}
			switch reason {
			case "observation_missing":
				o = nil
			case "confirmation_missing":
				o.RuntimeConfirmation = nil
			case "confirmation_unavailable":
				s := "section_failed"
				o.RuntimeConfirmation.Error = &s
			case "no_live_window", "window_invalid", "limits_unconfirmed":
				v.Confirmed = false
				v.Reason = reason
				v.Limits = nil
			case "client_missing":
				v.Limits.ClientEligibilities = v.Limits.ClientEligibilities[:1]
			}
			b, unknown, observed, received := observedClientB(o, "exact")
			if reason == "" {
				if unknown != nil || !b.Eligible || b.Reason != "" || !b.ExpiresAt.Equal(expiry) {
					t.Fatal(b)
				}
			} else if b != nil || unknown == nil || *unknown != reason {
				t.Fatal(b, unknown)
			}
			if o != nil && (received == nil || !received.Equal(at.Add(time.Second))) {
				t.Fatal(received)
			}
			if reason == "" || reason == "client_missing" || reason == "no_live_window" || reason == "window_invalid" || reason == "limits_unconfirmed" {
				if observed == nil || !observed.Equal(at) {
					t.Fatal(observed)
				}
			} else if observed != nil {
				t.Fatal(observed)
			}
		})
	}
	a := ObservedClientB{Eligible: true, ExpiresAt: &expiry}
	sameInstant := expiry.In(time.FixedZone("other", 3600))
	if !sameClientB(a, ObservedClientB{Eligible: true, ExpiresAt: &sameInstant}) {
		t.Fatal("instant mismatch")
	}
	for _, b := range []ObservedClientB{{Eligible: false, ExpiresAt: &expiry}, {Eligible: true, Reason: "disabled", ExpiresAt: &expiry}, {Eligible: true}, {Eligible: true, ExpiresAt: func() *time.Time { x := expiry.Add(time.Nanosecond); return &x }()}} {
		if sameClientB(a, b) {
			t.Fatal("different field accepted", b)
		}
	}
}
