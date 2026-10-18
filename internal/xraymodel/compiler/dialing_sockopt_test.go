package compiler_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
)

func TestDialingSockoptCompleteHelperAndIsolation(t *testing.T) {
	full := advanced.SockoptConfig{Mark: -83, TCPFastOpen: -23.75, TProxy: "redirect", AcceptProxyProtocol: true, DomainStrategy: "ForceIPv4v6", DialerProxy: " opaque ", TCPKeepAliveInterval: 67, TCPKeepAliveIdle: -19, TCPCongestion: " cubic ", TCPWindowClamp: 12288, TCPMaxSeg: 1376, Penetrate: true, TCPUserTimeout: 583, V6Only: true, Interface: " socket only ", TCPMPTCP: true, AddressPortStrategy: "TxtPortAndAddress", CustomSockopt: []advanced.CustomSockoptConfig{{System: "one", Network: "tcp", Level: " 6 ", Opt: "18", Value: " 0083 ", Type: "int"}, {System: "two", Network: "udp", Level: "", Opt: "9", Value: "", Type: "str"}}, HappyEyeballs: &advanced.HappyEyeballsConfig{PrioritizeIPv6: true, TryDelayMs: 9007199254741669}, TrustedXForwardedFor: []string{"", " same ", " same "}}
	for _, protocol := range []ir.ProtocolKind{ir.ProtocolSocks, ir.ProtocolHTTP, ir.ProtocolWireGuard} {
		t.Run(string(protocol), func(t *testing.T) {
			for _, so := range []advanced.SockoptConfig{{}, {HappyEyeballs: &advanced.HappyEyeballsConfig{}, CustomSockopt: []advanced.CustomSockoptConfig{}, TrustedXForwardedFor: []string{}}, full} {
				input := minimalOutbound(protocol)
				input.ID, input.Tag, input.SendThrough = "target", "target", "192.0.2.83"
				input.Sockopt = so
				if input.WireGuard != nil {
					input.WireGuard.Interface = "neutral hint"
					input.WireGuard.Workers = 5
				}
				before, _ := json.Marshal(input)
				got, err := compiler.CompileOutbounds([]outbound.OutboundIR{input})
				if err != nil {
					t.Fatal(err)
				}
				want, err := advanced.RenderSockopt(so)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got[0]["streamSettings"], map[string]any{"sockopt": want}) {
					t.Fatalf("stream=%#v", got[0]["streamSettings"])
				}
				base := input
				base.Sockopt = advanced.SockoptConfig{}
				old, err := compiler.CompileOutbounds([]outbound.OutboundIR{base})
				if err != nil {
					t.Fatal(err)
				}
				for _, k := range []string{"settings", "mux", "tag", "protocol", "sendThrough"} {
					if !reflect.DeepEqual(got[0][k], old[0][k]) {
						t.Fatalf("changed %s", k)
					}
				}
				if input.WireGuard != nil {
					settings := got[0]["settings"].(map[string]any)
					for _, k := range []string{"interface", "workers", "noKernelTun"} {
						if _, ok := settings[k]; ok {
							t.Fatalf("mapped neutral %s", k)
						}
					}
				}
				rendered := got[0]["streamSettings"].(map[string]any)["sockopt"].(advanced.SockoptJSON)
				if rendered.HappyEyeballs != nil {
					rendered.HappyEyeballs.TryDelayMs = 1
					rendered.HappyEyeballs.Interleave = 99
				}
				if len(rendered.CustomSockopt) > 0 {
					rendered.CustomSockopt[0].Value = "mutated"
					rendered.TrustedXForwardedFor[0] = "mutated"
				}
				after, _ := json.Marshal(input)
				if string(before) != string(after) {
					t.Fatal("input changed")
				}
				again, err := compiler.CompileOutbounds([]outbound.OutboundIR{input})
				if err != nil || !reflect.DeepEqual(again[0]["streamSettings"], map[string]any{"sockopt": want}) {
					t.Fatal("outputs alias")
				}
			}
		})
	}
}

func TestDialingSavedSockoptOriginalErrorAndNoPartial(t *testing.T) {
	for _, protocol := range []ir.ProtocolKind{ir.ProtocolSocks, ir.ProtocolHTTP, ir.ProtocolWireGuard} {
		t.Run(string(protocol), func(t *testing.T) {
			bad := minimalOutbound(protocol)
			bad.ID, bad.Tag = "bad", "bad"
			bad.Sockopt.DomainStrategy = "Worker2105Unsupported"
			good := minimalOutbound(ir.ProtocolFreedom)
			good.ID, good.Tag = "first", "first"
			for _, inputs := range [][]outbound.OutboundIR{{bad}, {good, bad}} {
				got, err := compiler.CompileOutbounds(inputs)
				var outer, leaf *derr.DomainError
				if got != nil || !errors.As(err, &outer) || outer.Code != compiler.CodeCompileOutbounds || !strings.Contains(outer.Error(), "outbound_id=bad") {
					t.Fatalf("got=%#v err=%v", got, err)
				}
				if !errors.As(errors.Unwrap(outer), &leaf) || leaf.Code != advanced.CodeRenderSockopt || !strings.Contains(leaf.Error(), "path=config.domainStrategy") || !strings.Contains(leaf.Error(), "validation_code="+advanced.CodeUnsupportedDomainStrategy) {
					t.Fatalf("cause lost: %v", err)
				}
			}
		})
	}
	blackhole := minimalOutbound(ir.ProtocolBlackhole)
	blackhole.ID, blackhole.Tag = "block", "block"
	blackhole.Sockopt.DomainStrategy = "ignored"
	got, err := compiler.CompileOutbounds([]outbound.OutboundIR{blackhole})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got[0]["streamSettings"]; ok {
		t.Fatal("Blackhole got stream")
	}
}
