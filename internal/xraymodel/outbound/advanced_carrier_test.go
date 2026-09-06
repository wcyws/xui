package outbound

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestOutboundBuildersCarryAndCloneTypedAdvancedCarriers(t *testing.T) {
	for _, tc := range outboundCarrierBuilders() {
		t.Run(tc.name, func(t *testing.T) {
			input := newOutboundCarrierInput(tc.protocol)
			wantCustomSockopt := append([]advanced.CustomSockoptConfig(nil), input.Sockopt.CustomSockopt...)
			wantHappyEyeballs := *input.Sockopt.HappyEyeballs
			wantTrustedXForwardedFor := append([]string(nil), input.Sockopt.TrustedXForwardedFor...)
			wantXMUX := input.XMUX
			wantMux := input.Mux

			got, err := tc.build(input)
			if err != nil {
				t.Fatalf("build() error = %v", err)
			}
			if !reflect.DeepEqual(got.Sockopt, input.Sockopt) || got.XMUX != input.XMUX || got.Mux != input.Mux {
				t.Fatalf("typed carriers = %#v/%#v/%#v, want %#v/%#v/%#v", got.Sockopt, got.XMUX, got.Mux, input.Sockopt, input.XMUX, input.Mux)
			}
			if got.Sockopt.HappyEyeballs == input.Sockopt.HappyEyeballs ||
				&got.Sockopt.CustomSockopt[0] == &input.Sockopt.CustomSockopt[0] ||
				&got.Sockopt.TrustedXForwardedFor[0] == &input.Sockopt.TrustedXForwardedFor[0] {
				t.Fatal("typed carrier contains an input alias")
			}

			got.Sockopt.CustomSockopt[0].System = "changed"
			got.Sockopt.HappyEyeballs.TryDelayMs = 99
			got.Sockopt.TrustedXForwardedFor[0] = "changed.example"
			got.XMUX.MaxConcurrency = "changed"
			got.Mux.XudpProxyUDP443 = "changed"
			if !reflect.DeepEqual(input.Sockopt.CustomSockopt, wantCustomSockopt) ||
				!reflect.DeepEqual(*input.Sockopt.HappyEyeballs, wantHappyEyeballs) ||
				!reflect.DeepEqual(input.Sockopt.TrustedXForwardedFor, wantTrustedXForwardedFor) ||
				input.XMUX != wantXMUX || input.Mux != wantMux {
				t.Fatalf("mutating output changed input carriers: got %#v/%#v/%#v", input.Sockopt, input.XMUX, input.Mux)
			}

			if tc.protocol == ir.ProtocolVLESS {
				if got.VLESS == nil || got.VLESS.Encryption != input.VLESS.Encryption || got.VLESS.Flow != input.VLESS.Flow {
					t.Fatalf("VLESS encryption/flow = %#v, want %#v", got.VLESS, input.VLESS)
				}
			}
		})
	}
}

func TestOutboundBuildersPreserveCarrierNilAndEmptySlices(t *testing.T) {
	for _, tc := range outboundCarrierBuilders() {
		t.Run(tc.name, func(t *testing.T) {
			for _, empty := range []bool{false, true} {
				input := newOutboundCarrierInput(tc.protocol)
				if empty {
					input.Sockopt.CustomSockopt = []advanced.CustomSockoptConfig{}
					input.Sockopt.TrustedXForwardedFor = []string{}
				} else {
					input.Sockopt.CustomSockopt = nil
					input.Sockopt.TrustedXForwardedFor = nil
				}
				input.Sockopt.HappyEyeballs = nil

				got, err := tc.build(input)
				if err != nil {
					t.Fatalf("build() error = %v", err)
				}
				if (got.Sockopt.CustomSockopt == nil) != (input.Sockopt.CustomSockopt == nil) ||
					(got.Sockopt.TrustedXForwardedFor == nil) != (input.Sockopt.TrustedXForwardedFor == nil) ||
					got.Sockopt.HappyEyeballs != nil {
					t.Fatalf("carrier nil/empty state = %#v, want %#v", got.Sockopt, input.Sockopt)
				}
			}
		})
	}
}

func TestOutboundIRSerializesTypedCarriersWithNeutralKeys(t *testing.T) {
	input := newOutboundCarrierInput(ir.ProtocolFreedom)

	got, err := BuildFreedomOutboundIR(input)
	if err != nil {
		t.Fatalf("build() error = %v", err)
	}

	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	for _, carrier := range []struct {
		name  string
		value any
	}{
		{name: "sockopt", value: input.Sockopt},
		{name: "xmux", value: input.XMUX},
		{name: "mux", value: input.Mux},
	} {
		want, err := json.Marshal(carrier.value)
		if err != nil {
			t.Fatalf("json.Marshal(%s) error = %v", carrier.name, err)
		}
		if !bytes.Equal(fields[carrier.name], want) {
			t.Fatalf("JSON %s = %s, want exact typed carrier %s", carrier.name, fields[carrier.name], want)
		}
	}
	for _, finalAlias := range []string{"streamSettings", "stream_settings", "sockoptSettings", "xmuxSettings", "muxSettings"} {
		if _, ok := fields[finalAlias]; ok {
			t.Fatalf("JSON = %s, contains rendered/inferred final alias %q", encoded, finalAlias)
		}
	}
}

func TestBuildVLESSOutboundIRRejectsMissingEncryptionWithoutLeak(t *testing.T) {
	input := newOutboundCarrierInput(ir.ProtocolVLESS)
	input.VLESS.Encryption = ""
	input.VLESS.Flow = "flow-secret"
	input.VLESS.Address = "endpoint-secret"
	input.VLESS.ServiceUUID = "uuid-secret"

	got, err := BuildVLESSOutboundIR(input)
	if !reflect.DeepEqual(got, OutboundIR{}) {
		t.Fatalf("output = %#v, want zero OutboundIR", got)
	}
	if err == nil || !errors.Is(err, ErrBuildVLESSOutboundIR) {
		t.Fatalf("error = %v, want typed VLESS error", err)
	}
	if code, ok := derr.CodeOf(err); !ok || code != CodeBuildVLESSOutbound {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", code, ok, CodeBuildVLESSOutbound)
	}
	if !strings.Contains(err.Error(), "outbound_id=outbound-vless") ||
		!strings.Contains(err.Error(), "path=vless.encryption") ||
		!strings.Contains(err.Error(), "validation_code="+codeVLESSEncryptionInvalid) {
		t.Fatalf("error = %v, want stable path/code context", err)
	}
	for _, secret := range []string{"flow-secret", "endpoint-secret", "uuid-secret"} {
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("error leaks secret %q: %v", secret, err)
		}
	}
}

type outboundCarrierBuilder struct {
	name     string
	protocol ir.ProtocolKind
	build    func(ResolvedOutbound) (OutboundIR, error)
}

func outboundCarrierBuilders() []outboundCarrierBuilder {
	return []outboundCarrierBuilder{
		{name: "freedom", protocol: ir.ProtocolFreedom, build: BuildFreedomOutboundIR},
		{name: "vless", protocol: ir.ProtocolVLESS, build: BuildVLESSOutboundIR},
		{name: "hysteria2", protocol: ir.ProtocolHysteria2, build: BuildHysteria2OutboundIR},
		{name: "wireguard", protocol: ir.ProtocolWireGuard, build: BuildWireGuardOutboundIR},
		{name: "socks", protocol: ir.ProtocolSocks, build: BuildSocksOutboundIR},
		{name: "http", protocol: ir.ProtocolHTTP, build: BuildHTTPOutboundIR},
		{name: "blackhole", protocol: ir.ProtocolBlackhole, build: BuildBlackholeOutboundIR},
	}
}

func newOutboundCarrierInput(protocol ir.ProtocolKind) ResolvedOutbound {
	input := ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: ir.OutboundConfig{
				ID:       "outbound-" + string(protocol),
				Tag:      "tag-" + string(protocol),
				Protocol: protocol,
			},
		},
	}
	input.Sockopt, input.XMUX, input.Mux = outboundCarrierFixture()

	switch protocol {
	case ir.ProtocolVLESS:
		input.VLESS = VLESSConfig{
			Address:     "relay.example",
			Port:        443,
			ServiceUUID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
			Encryption:  "none",
			Flow:        "xtls-rprx-vision",
			Transport: transport.Config{
				Kind: transport.KindRaw,
				Raw:  &transport.RawSettings{},
			},
			Security: security.SecurityConfig{
				Kind:    security.KindReality,
				Reality: &security.RealitySettings{},
			},
		}
	case ir.ProtocolHysteria2:
		input.Hysteria2 = Hysteria2Config{
			Version:   2,
			Address:   "hy2.example",
			Port:      443,
			Transport: transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2}},
			Security:  security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{}},
		}
	case ir.ProtocolWireGuard:
		input.WireGuard = WireGuardConfig{
			PrivateKey: "private-key",
			Addresses:  []string{"10.0.0.2/32"},
			Peers:      []WireGuardPeerConfig{{Endpoint: "peer.example:51820", PublicKey: "peer-public-key"}},
		}
	case ir.ProtocolSocks:
		input.Socks = SocksConfig{Address: "socks.example", Port: 1080}
	case ir.ProtocolHTTP:
		input.HTTP = HTTPConfig{Address: "http.example", Port: 8080}
	case ir.ProtocolBlackhole:
		input.Blackhole = BlackholeConfig{Response: BlackholeResponse{Type: BlackholeResponseNone}}
	}
	return input
}

func outboundCarrierFixture() (advanced.SockoptConfig, advanced.XMUXConfig, advanced.MuxConfig) {
	return advanced.SockoptConfig{
			Mark:        7,
			TCPFastOpen: float64(256),
			CustomSockopt: []advanced.CustomSockoptConfig{{
				System:  "linux",
				Network: "tcp",
				Level:   "socket",
				Opt:     "reuseaddr",
				Value:   "1",
				Type:    "int",
			}},
			HappyEyeballs:        &advanced.HappyEyeballsConfig{TryDelayMs: 12, Interleave: 2, MaxConcurrentTry: 3},
			TrustedXForwardedFor: []string{"198.51.100.1"},
		}, advanced.XMUXConfig{
			MaxConcurrency:   "1-2",
			CMaxReuseTimes:   "3",
			HMaxRequestTimes: "4-5",
			HMaxReusableSecs: "6",
			HKeepAlivePeriod: 7,
		}, advanced.MuxConfig{
			Enabled:         true,
			Concurrency:     8,
			XudpConcurrency: 4,
			XudpProxyUDP443: "skip",
		}
}
