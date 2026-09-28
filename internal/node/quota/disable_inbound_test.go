package quota

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type inboundRemoverStub struct {
	calls []string
	err   error
}

func (s *inboundRemoverStub) RemoveInbound(_ context.Context, tag string) error {
	s.calls = append(s.calls, tag)
	return s.err
}

func TestDisableInboundResolvesStableIDAndCallsProviderOnce(t *testing.T) {
	for _, protocol := range []string{"vless", "hysteria"} {
		t.Run(protocol, func(t *testing.T) {
			provider := &inboundRemoverStub{}
			err := DisableInbound(context.Background(), provider, InboundDisableRequest{
				InboundID: "stable-target",
				Plan: EnforcementPlan{Inbounds: []InboundPlan{
					{InboundID: "stable-target", XrayTag: "business-target", Protocol: protocol},
					{InboundID: "stable-control", XrayTag: "business-control", Protocol: "vless"},
				}},
				CompleteConfig: []byte(`{"inbounds":[{"tag":"api","protocol":"dokodemo-door"},{"tag":"business-target","protocol":"` + protocol + `"},{"tag":"business-control","protocol":"vless"}]}`),
			})
			if err != nil {
				t.Fatalf("DisableInbound() error = %v", err)
			}
			if len(provider.calls) != 1 || provider.calls[0] != "business-target" {
				t.Fatalf("provider calls = %v, want [business-target]", provider.calls)
			}
		})
	}
}

func TestDisableInboundRejectsInvalidInputWithoutProviderCall(t *testing.T) {
	base := InboundDisableRequest{
		InboundID:      "stable-target",
		Plan:           EnforcementPlan{Inbounds: []InboundPlan{{InboundID: "stable-target", XrayTag: "business-target", Protocol: "vless"}}},
		CompleteConfig: []byte(`{"inbounds":[{"tag":"business-target","protocol":"vless"}]}`),
	}
	cases := []struct {
		name    string
		request InboundDisableRequest
		want    string
	}{
		{name: "missing plan ID", request: InboundDisableRequest{InboundID: "missing", Plan: base.Plan, CompleteConfig: base.CompleteConfig}, want: "no inbound ID"},
		{name: "duplicate plan ID", request: InboundDisableRequest{InboundID: base.InboundID, Plan: EnforcementPlan{Inbounds: []InboundPlan{{InboundID: base.InboundID, XrayTag: "one", Protocol: "vless"}, {InboundID: base.InboundID, XrayTag: "two", Protocol: "vless"}}}, CompleteConfig: base.CompleteConfig}, want: "duplicate inbound ID"},
		{name: "unsupported API plan", request: InboundDisableRequest{InboundID: base.InboundID, Plan: EnforcementPlan{Inbounds: []InboundPlan{{InboundID: base.InboundID, XrayTag: "api", Protocol: "dokodemo-door"}}}, CompleteConfig: []byte(`{"inbounds":[{"tag":"api","protocol":"dokodemo-door"}]}`)}, want: "unsupported protocol"},
		{name: "tag absent", request: InboundDisableRequest{InboundID: base.InboundID, Plan: base.Plan, CompleteConfig: []byte(`{"inbounds":[{"tag":"other","protocol":"vless"}]}`)}, want: "no inbound tag"},
		{name: "tag duplicated", request: InboundDisableRequest{InboundID: base.InboundID, Plan: base.Plan, CompleteConfig: []byte(`{"inbounds":[{"tag":"business-target","protocol":"vless"},{"tag":"business-target","protocol":"vless"}]}`)}, want: "duplicate inbound tag"},
		{name: "protocol conflict", request: InboundDisableRequest{InboundID: base.InboundID, Plan: base.Plan, CompleteConfig: []byte(`{"inbounds":[{"tag":"business-target","protocol":"hysteria"}]}`)}, want: "conflicts with plan protocol"},
		{name: "invalid JSON", request: InboundDisableRequest{InboundID: base.InboundID, Plan: base.Plan, CompleteConfig: []byte(`{`)}, want: "invalid JSON"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			provider := &inboundRemoverStub{}
			err := DisableInbound(context.Background(), provider, tc.request)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("DisableInbound() error = %v, want substring %q", err, tc.want)
			}
			if len(provider.calls) != 0 {
				t.Fatalf("provider calls = %v, want none", provider.calls)
			}
		})
	}
}

func TestDisableInboundPreservesProviderCauseAndStableContext(t *testing.T) {
	wantCause := errors.New("core handler unavailable")
	provider := &inboundRemoverStub{err: wantCause}
	err := DisableInbound(context.Background(), provider, InboundDisableRequest{
		InboundID:      "stable-target",
		Plan:           EnforcementPlan{Inbounds: []InboundPlan{{InboundID: "stable-target", XrayTag: "business-target", Protocol: "vless"}}},
		CompleteConfig: []byte(`{"inbounds":[{"tag":"business-target","protocol":"vless"}]}`),
	})
	if err == nil || !errors.Is(err, wantCause) {
		t.Fatalf("DisableInbound() error = %v, want wrapped provider cause", err)
	}
	for _, want := range []string{`inbound_id="stable-target"`, `tag="business-target"`, `protocol="vless"`} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("DisableInbound() error = %q, missing %q", err, want)
		}
	}
}

func TestDisableInboundPreservesContextAndRejectsNilContextBeforeProvider(t *testing.T) {
	provider := &inboundRemoverStub{}
	err := DisableInbound(nil, provider, InboundDisableRequest{
		InboundID:      "stable-target",
		Plan:           EnforcementPlan{Inbounds: []InboundPlan{{InboundID: "stable-target", XrayTag: "business-target", Protocol: "vless"}}},
		CompleteConfig: []byte(`{"inbounds":[{"tag":"business-target","protocol":"vless"}]}`),
	})
	if err == nil || !strings.Contains(err.Error(), `tag="business-target"`) {
		t.Fatalf("DisableInbound() error = %v, want stable ID/tag context", err)
	}
	if len(provider.calls) != 0 {
		t.Fatalf("provider calls = %v, want none", provider.calls)
	}
}
