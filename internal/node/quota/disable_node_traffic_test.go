package quota

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

type nodeTrafficRemoverStub struct {
	calls  []string
	failAt int
	cause  error
}

func (s *nodeTrafficRemoverStub) RemoveInbound(_ context.Context, tag string) error {
	s.calls = append(s.calls, tag)
	if len(s.calls) == s.failAt {
		return s.cause
	}
	return nil
}

func nodeTrafficRequest() NodeTrafficDisableRequest {
	return NodeTrafficDisableRequest{
		Plan: EnforcementPlan{
			Node: Decision{Allowed: false, Reason: "node_quota"},
			Inbounds: []InboundPlan{
				{InboundID: " hy-stable ", XrayTag: "hy", Protocol: "hysteria"},
				{InboundID: "vless-stable", XrayTag: "vl", Protocol: "vless", Members: []MemberPlan{{ClientID: "client"}}},
			},
		},
		CompleteConfig: []byte(`{"inbounds":[{"tag":"api","protocol":"dokodemo-door"},{"tag":"vl","protocol":"vless"},{"tag":"hy","protocol":"hysteria","settings":{"clients":[]}}]}`),
	}
}

func TestDisableNodeTrafficUsesPlanOrderAndStableIDs(t *testing.T) {
	provider := &nodeTrafficRemoverStub{}
	ids, err := DisableNodeTraffic(context.Background(), provider, nodeTrafficRequest())
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{" hy-stable ", "vless-stable"}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("successful IDs = %#v, want %#v", ids, want)
	}
	if want := []string{"hy", "vl"}; !reflect.DeepEqual(provider.calls, want) {
		t.Fatalf("provider calls = %#v, want %#v", provider.calls, want)
	}
}

func TestDisableNodeTrafficRejectsIncompleteTargetsBeforeRPC(t *testing.T) {
	base := nodeTrafficRequest()
	checks := []struct {
		name string
		edit func(*NodeTrafficDisableRequest)
	}{
		{"allowed node", func(r *NodeTrafficDisableRequest) { r.Plan.Node = Decision{Allowed: true} }},
		{"zero decision", func(r *NodeTrafficDisableRequest) { r.Plan.Node = Decision{} }},
		{"empty plan", func(r *NodeTrafficDisableRequest) { r.Plan.Inbounds = nil }},
		{"empty business config", func(r *NodeTrafficDisableRequest) {
			r.CompleteConfig = []byte(`{"inbounds":[{"tag":"api","protocol":"dokodemo-door"}]}`)
		}},
		{"extra business config", func(r *NodeTrafficDisableRequest) {
			r.CompleteConfig = []byte(`{"inbounds":[{"tag":"api","protocol":"dokodemo-door"},{"tag":"vl","protocol":"vless"},{"tag":"hy","protocol":"hysteria"},{"tag":"unplanned","protocol":"vless"}]}`)
		}},
		{"plan target absent", func(r *NodeTrafficDisableRequest) { r.Plan.Inbounds = r.Plan.Inbounds[:1] }},
		{"duplicate plan ID", func(r *NodeTrafficDisableRequest) { r.Plan.Inbounds[1].InboundID = r.Plan.Inbounds[0].InboundID }},
		{"duplicate plan tag", func(r *NodeTrafficDisableRequest) { r.Plan.Inbounds[1].XrayTag = r.Plan.Inbounds[0].XrayTag }},
		{"protocol conflict", func(r *NodeTrafficDisableRequest) { r.Plan.Inbounds[1].Protocol = "hysteria" }},
		{"API as target", func(r *NodeTrafficDisableRequest) {
			r.Plan.Inbounds[0] = InboundPlan{InboundID: "api-id", XrayTag: "api", Protocol: "dokodemo-door"}
		}},
		{"bad JSON", func(r *NodeTrafficDisableRequest) { r.CompleteConfig = []byte(`{`) }},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			request := base
			request.Plan.Inbounds = append([]InboundPlan(nil), base.Plan.Inbounds...)
			check.edit(&request)
			provider := &nodeTrafficRemoverStub{}
			ids, err := DisableNodeTraffic(context.Background(), provider, request)
			if err == nil || ids != nil || len(provider.calls) != 0 {
				t.Fatalf("ids=%#v error=%v calls=%#v, want nil IDs, error, zero calls", ids, err, provider.calls)
			}
		})
	}
	provider := &nodeTrafficRemoverStub{}
	if ids, err := DisableNodeTraffic(nil, provider, base); err == nil || ids != nil || len(provider.calls) != 0 {
		t.Fatalf("nil context: ids=%#v error=%v calls=%#v", ids, err, provider.calls)
	}
	if ids, err := DisableNodeTraffic(context.Background(), nil, base); err == nil || ids != nil {
		t.Fatalf("nil provider: ids=%#v error=%v", ids, err)
	}
}

func TestDisableNodeTrafficStopsOnFirstErrorAndPreservesCause(t *testing.T) {
	request := nodeTrafficRequest()
	request.Plan.Inbounds = append(request.Plan.Inbounds, InboundPlan{InboundID: "later", XrayTag: "later", Protocol: "vless"})
	request.CompleteConfig = []byte(`{"inbounds":[{"tag":"hy","protocol":"hysteria"},{"tag":"vl","protocol":"vless"},{"tag":"later","protocol":"vless"}]}`)
	cause := errors.New("Core handler missing")
	provider := &nodeTrafficRemoverStub{failAt: 2, cause: cause}
	ids, err := DisableNodeTraffic(context.Background(), provider, request)
	if !errors.Is(err, cause) || !strings.Contains(err.Error(), `inbound_id="vless-stable"`) || !strings.Contains(err.Error(), `tag="vl"`) {
		t.Fatalf("error = %v, want wrapped cause and failed ID/tag", err)
	}
	if want := []string{" hy-stable "}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("successful IDs = %#v, want %#v", ids, want)
	}
	if want := []string{"hy", "vl"}; !reflect.DeepEqual(provider.calls, want) {
		t.Fatalf("provider calls = %#v, want %#v", provider.calls, want)
	}
}

func TestDisableNodeTrafficPreservesCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	provider := &nodeTrafficRemoverStub{}
	ids, err := DisableNodeTraffic(ctx, provider, nodeTrafficRequest())
	if !errors.Is(err, context.Canceled) || ids != nil || len(provider.calls) != 0 {
		t.Fatalf("ids=%#v error=%v calls=%#v, want canceled cause and no calls", ids, err, provider.calls)
	}
}
