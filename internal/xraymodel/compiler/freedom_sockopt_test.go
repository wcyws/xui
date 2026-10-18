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

func TestFreedomSockoptUsesCompleteHelperAndIsolatesValues(t *testing.T) {
	full := advanced.SockoptConfig{Mark: -37, TCPFastOpen: -12.5, TProxy: "redirect", AcceptProxyProtocol: true, DomainStrategy: "ForceIPv6v4", DialerProxy: " opaque ", TCPKeepAliveInterval: 42, TCPKeepAliveIdle: 71, TCPCongestion: " cubic ", TCPWindowClamp: 8192, TCPMaxSeg: 1390, Penetrate: true, TCPUserTimeout: 321, V6Only: true, Interface: " test interface ", TCPMPTCP: true, AddressPortStrategy: "TxtAddressOnly", CustomSockopt: []advanced.CustomSockoptConfig{{System: "linux", Network: "tcp", Level: "6", Opt: "18", Value: " 001 ", Type: "int"}, {System: "other", Network: "udp", Level: "", Opt: "9", Value: "", Type: "str"}}, HappyEyeballs: &advanced.HappyEyeballsConfig{PrioritizeIPv6: true, TryDelayMs: 9007199254741069}, TrustedXForwardedFor: []string{"", " same, opaque ", "same", "same"}}
	for _, sockopt := range []advanced.SockoptConfig{{}, {HappyEyeballs: &advanced.HappyEyeballsConfig{}}, full} {
		input := minimalOutbound(ir.ProtocolFreedom)
		input.ID, input.Tag, input.SendThrough = "freedom", "direct", "192.0.2.37"
		input.Sockopt = sockopt
		before, _ := json.Marshal(input)
		got, err := compiler.CompileOutbounds([]outbound.OutboundIR{input})
		if err != nil {
			t.Fatal(err)
		}
		want, err := advanced.RenderSockopt(sockopt)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got[0]["streamSettings"], map[string]any{"sockopt": want}) {
			t.Fatalf("stream=%#v", got[0]["streamSettings"])
		}
		if got[0]["sendThrough"] != input.SendThrough {
			t.Fatal("sendThrough changed")
		}
		base := input
		base.Sockopt = advanced.SockoptConfig{}
		preserved, err := compiler.CompileOutbounds([]outbound.OutboundIR{base})
		if err != nil {
			t.Fatal(err)
		}
		for _, k := range []string{"settings", "mux", "tag", "protocol", "sendThrough"} {
			if !reflect.DeepEqual(got[0][k], preserved[0][k]) {
				t.Fatalf("changed %s", k)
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
			t.Fatal("output aliases input/other compilation")
		}
	}
}

func TestFreedomSockoptOriginalErrorAfterSuccessReturnsNil(t *testing.T) {
	first := minimalOutbound(ir.ProtocolFreedom)
	first.ID, first.Tag = "first", "first"
	bad := first
	bad.ID, bad.Tag = "bad", "bad"
	bad.Sockopt.DomainStrategy = "WorkerUnsupportedStrategy"
	got, err := compiler.CompileOutbounds([]outbound.OutboundIR{first, bad})
	var outer, leaf *derr.DomainError
	if got != nil || !errors.As(err, &outer) || outer.Code != compiler.CodeCompileOutbounds || !strings.Contains(outer.Error(), "outbound_id=bad") {
		t.Fatalf("got=%#v error=%v", got, err)
	}
	if !errors.As(errors.Unwrap(outer), &leaf) || leaf.Code != advanced.CodeRenderSockopt || !strings.Contains(leaf.Error(), "path=config.domainStrategy") || !strings.Contains(leaf.Error(), "validation_code="+advanced.CodeUnsupportedDomainStrategy) {
		t.Fatalf("original helper error lost: %v", err)
	}
}

func TestFreedomSockoptLeavesOtherProtocolStreamsUnchanged(t *testing.T) {
	for _, protocol := range []ir.ProtocolKind{ir.ProtocolVLESS, ir.ProtocolHysteria2, ir.ProtocolSocks, ir.ProtocolHTTP, ir.ProtocolWireGuard, ir.ProtocolBlackhole} {
		input := minimalOutbound(protocol)
		input.ID, input.Tag = "other", "other"
		got, err := compiler.CompileOutbounds([]outbound.OutboundIR{input})
		if err != nil {
			t.Fatal(err)
		}
		if protocol == ir.ProtocolVLESS || protocol == ir.ProtocolHysteria2 {
			s := got[0]["streamSettings"].(map[string]any)
			want, err := advanced.RenderSockopt(input.Sockopt)
			if err != nil || !reflect.DeepEqual(s["sockopt"], want) || s["network"] == nil || s["security"] == nil {
				t.Fatal("original stream changed")
			}
		} else if _, ok := got[0]["streamSettings"]; ok {
			t.Fatalf("added stream to %s", protocol)
		}
	}
}
