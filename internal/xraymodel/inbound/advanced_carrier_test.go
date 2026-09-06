package inbound

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestBuildVLESSInboundIRCarriesAndClonesAdvancedStreamConfig(t *testing.T) {
	inbound := newVLESSInboundForAdvancedCarrier()
	inbound.Sockopt, inbound.FinalMask, inbound.XMUX = advancedCarrierFixture()
	clients := []ir.GlobalClient{{
		ID:       "client-1",
		Identity: json.RawMessage(`{"uuid":"` + vlessUUIDOne + `"}`),
	}}

	assertAdvancedCarrierCopied(t, inbound, clients, BuildVLESSInboundIR)
}

func TestBuildHysteria2InboundIRCarriesAndClonesAdvancedStreamConfig(t *testing.T) {
	inbound := newHysteria2InboundForAdvancedCarrier()
	inbound.Sockopt, inbound.FinalMask, inbound.XMUX = advancedCarrierFixture()
	clients := []ir.GlobalClient{{
		ID:       "client-1",
		Identity: json.RawMessage(`{"hy2_auth":"auth-1"}`),
	}}

	assertAdvancedCarrierCopied(t, inbound, clients, BuildHysteria2InboundIR)
}

func TestBuildInboundIRKeepsZeroAdvancedStreamConfigZero(t *testing.T) {
	vless, err := BuildVLESSInboundIR(newVLESSInboundForAdvancedCarrier(), nil)
	if err != nil {
		t.Fatalf("BuildVLESSInboundIR() error = %v", err)
	}
	if !reflect.DeepEqual(vless.Sockopt, advanced.SockoptConfig{}) ||
		!reflect.DeepEqual(vless.FinalMask, advanced.FinalMaskConfig{}) ||
		!reflect.DeepEqual(vless.XMUX, advanced.XMUXConfig{}) {
		t.Fatalf("VLESS advanced carrier = %#v/%#v/%#v, want zero values", vless.Sockopt, vless.FinalMask, vless.XMUX)
	}

	hysteria2, err := BuildHysteria2InboundIR(newHysteria2InboundForAdvancedCarrier(), nil)
	if err != nil {
		t.Fatalf("BuildHysteria2InboundIR() error = %v", err)
	}
	if !reflect.DeepEqual(hysteria2.Sockopt, advanced.SockoptConfig{}) ||
		!reflect.DeepEqual(hysteria2.FinalMask, advanced.FinalMaskConfig{}) ||
		!reflect.DeepEqual(hysteria2.XMUX, advanced.XMUXConfig{}) {
		t.Fatalf("Hysteria2 advanced carrier = %#v/%#v/%#v, want zero values", hysteria2.Sockopt, hysteria2.FinalMask, hysteria2.XMUX)
	}
}

func TestBuildInboundIRPreservesRawMessageNilVsEmpty(t *testing.T) {
	tests := []struct {
		name    string
		inbound func() ResolvedInbound
		build   func(ResolvedInbound, []ir.GlobalClient) (InboundIR, error)
	}{
		{name: "vless", inbound: newVLESSInboundForAdvancedCarrier, build: BuildVLESSInboundIR},
		{name: "hysteria2", inbound: newHysteria2InboundForAdvancedCarrier, build: BuildHysteria2InboundIR},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			nilRaw := json.RawMessage(nil)
			emptyRaw := json.RawMessage{}
			if emptyRaw == nil {
				t.Fatal("test fixture must distinguish empty from nil raw message")
			}

			inbound := tc.inbound()
			inbound.FinalMask = advanced.FinalMaskConfig{
				TCP: []advanced.TCPMask{
					{Settings: &nilRaw},
					{Settings: &emptyRaw},
				},
			}

			got, err := tc.build(inbound, nil)
			if err != nil {
				t.Fatalf("build() error = %v", err)
			}
			for i, want := range []*json.RawMessage{&nilRaw, &emptyRaw} {
				settings := got.FinalMask.TCP[i].Settings
				if settings == nil || settings == inbound.FinalMask.TCP[i].Settings {
					t.Fatalf("TCP[%d].Settings pointer = %p, want distinct non-nil pointer", i, settings)
				}
				if !reflect.DeepEqual(*settings, *want) {
					t.Fatalf("TCP[%d].Settings = %#v, want %#v", i, *settings, *want)
				}
			}
		})
	}
}

func assertAdvancedCarrierCopied(
	t *testing.T,
	inbound ResolvedInbound,
	clients []ir.GlobalClient,
	build func(ResolvedInbound, []ir.GlobalClient) (InboundIR, error),
) {
	t.Helper()
	wantCustomSockopt := append([]advanced.CustomSockoptConfig(nil), inbound.Sockopt.CustomSockopt...)
	wantHappyEyeballs := *inbound.Sockopt.HappyEyeballs
	wantTrustedXForwardedFor := append([]string(nil), inbound.Sockopt.TrustedXForwardedFor...)
	wantTCPSettings := append(json.RawMessage(nil), (*inbound.FinalMask.TCP[0].Settings)...)
	wantUDPSettings := append(json.RawMessage(nil), (*inbound.FinalMask.UDP[0].Settings)...)
	wantTCPType := inbound.FinalMask.TCP[0].Type
	wantUDPType := inbound.FinalMask.UDP[0].Type
	wantPortRange := append([]advanced.PortRange(nil), inbound.FinalMask.QuicParams.UdpHop.PortList.Range...)
	wantXMUX := inbound.XMUX

	first, err := build(inbound, clients)
	if err != nil {
		t.Fatalf("build() error = %v", err)
	}
	second, err := build(inbound, clients)
	if err != nil {
		t.Fatalf("repeated build() error = %v", err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated result differs: first=%#v second=%#v", first, second)
	}
	if !reflect.DeepEqual(first.Sockopt, inbound.Sockopt) ||
		!reflect.DeepEqual(first.FinalMask, inbound.FinalMask) ||
		!reflect.DeepEqual(first.XMUX, inbound.XMUX) {
		t.Fatalf("advanced carrier was not preserved: got=%#v/%#v/%#v want=%#v/%#v/%#v", first.Sockopt, first.FinalMask, first.XMUX, inbound.Sockopt, inbound.FinalMask, inbound.XMUX)
	}

	first.Sockopt.CustomSockopt[0].System = "changed"
	first.Sockopt.HappyEyeballs.TryDelayMs = 99
	first.Sockopt.TrustedXForwardedFor[0] = "changed.example"
	first.FinalMask.TCP[0].Type = "changed"
	first.FinalMask.UDP[0].Type = "changed"
	(*first.FinalMask.TCP[0].Settings)[0] = 'x'
	(*first.FinalMask.UDP[0].Settings)[0] = 'x'
	first.FinalMask.QuicParams.UdpHop.PortList.Range[0].From = 9999
	first.XMUX.MaxConcurrency = "changed"

	if !reflect.DeepEqual(inbound.Sockopt.CustomSockopt, wantCustomSockopt) ||
		!reflect.DeepEqual(*inbound.Sockopt.HappyEyeballs, wantHappyEyeballs) ||
		!reflect.DeepEqual(inbound.Sockopt.TrustedXForwardedFor, wantTrustedXForwardedFor) ||
		inbound.FinalMask.TCP[0].Type != wantTCPType ||
		inbound.FinalMask.UDP[0].Type != wantUDPType ||
		!reflect.DeepEqual(*inbound.FinalMask.TCP[0].Settings, wantTCPSettings) ||
		!reflect.DeepEqual(*inbound.FinalMask.UDP[0].Settings, wantUDPSettings) ||
		!reflect.DeepEqual(inbound.FinalMask.QuicParams.UdpHop.PortList.Range, wantPortRange) ||
		inbound.XMUX != wantXMUX {
		t.Fatalf("input mutated through output carrier: got=%#v/%#v/%#v want=%#v/%#v/%#v", inbound.Sockopt, inbound.FinalMask, inbound.XMUX, wantCustomSockopt, wantTCPSettings, wantXMUX)
	}
}

func advancedCarrierFixture() (advanced.SockoptConfig, advanced.FinalMaskConfig, advanced.XMUXConfig) {
	tcpSettings := json.RawMessage(`{"tcp":"settings"}`)
	udpSettings := json.RawMessage(`{"udp":"settings"}`)
	return advanced.SockoptConfig{
			Mark:                 7,
			TCPFastOpen:          true,
			CustomSockopt:        []advanced.CustomSockoptConfig{{System: "linux", Network: "tcp", Level: "socket", Opt: "reuseaddr", Value: "1", Type: "int"}},
			HappyEyeballs:        &advanced.HappyEyeballsConfig{TryDelayMs: 12, Interleave: 2, MaxConcurrentTry: 3},
			TrustedXForwardedFor: []string{"198.51.100.1"},
		}, advanced.FinalMaskConfig{
			TCP: []advanced.TCPMask{{Type: "http", Settings: &tcpSettings}},
			UDP: []advanced.UDPMask{{Type: "quic", Settings: &udpSettings}},
			QuicParams: &advanced.QuicParamsConfig{
				UdpHop: advanced.UdpHop{PortList: advanced.PortList{Range: []advanced.PortRange{{From: 1000, To: 2000}}}},
			},
		}, advanced.XMUXConfig{
			MaxConcurrency:   "1-2",
			MaxConnections:   "",
			CMaxReuseTimes:   "3",
			HMaxRequestTimes: "4-5",
			HMaxReusableSecs: "6",
			HKeepAlivePeriod: 7,
		}
}

func newVLESSInboundForAdvancedCarrier() ResolvedInbound {
	return newVLESSInbound(
		transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
		security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{}},
		json.RawMessage(`{"decryption":"none"}`),
	)
}

func newHysteria2InboundForAdvancedCarrier() ResolvedInbound {
	return newHysteria2Inbound(
		transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2}},
		security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{}},
		json.RawMessage(`{"version":2}`),
	)
}
