package compiler_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func wireBuildInput() xraymodel.NodeBuildInput {
	draft := ir.NodeDraft{NodeID: "wire-node", SchemaVersion: ir.SchemaVersionV1,
		Inbounds:  []ir.InboundConfig{{ID: "wire-entry", Tag: "wire-entry", Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: 11011, ClientRefs: []ir.ClientRef{{ClientID: compileNodeClientID}}, DefaultOutboundID: "wire-up", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`)}},
		Outbounds: []ir.OutboundConfig{{ID: "wire-up", Tag: "wire-up", Protocol: ir.ProtocolVLESS}},
	}
	id := "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	mask := func(interval advanced.Int32Range, ports ...advanced.PortRange) advanced.FinalMaskConfig {
		return advanced.FinalMaskConfig{QuicParams: &advanced.QuicParamsConfig{Congestion: "ReNo", UdpHop: advanced.UdpHop{Interval: interval, PortList: advanced.PortList{Range: ports}}}}
	}
	return xraymodel.NodeBuildInput{Draft: draft,
		Inbounds: []inbound.ResolvedInbound{{ResolvedInbound: ir.ResolvedInbound{InboundConfig: draft.Inbounds[0], Clients: []ir.GlobalClient{{ID: compileNodeClientID, Identity: json.RawMessage(`{"uuid":"` + compileNodeUUID + `"}`)}}}, Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindNone}, FinalMask: mask(advanced.Int32Range{From: 0, To: 9})}},
		Outbounds: []outbound.ResolvedOutbound{{ResolvedOutbound: ir.ResolvedOutbound{OutboundConfig: draft.Outbounds[0]}, VLESS: outbound.VLESSConfig{ID: &id, Address: "upload.test", Port: 80, Encryption: "none", Transport: transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Mode: "packet-up"}}, Security: security.SecurityConfig{Kind: security.KindNone}, FinalMask: mask(advanced.Int32Range{From: 19, To: 19}, advanced.PortRange{From: 42071, To: 42071}), DownloadSettings: &outbound.XHTTPDownloadSettings{Address: "download.test", Port: 80, Transport: transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Mode: "stream-one"}}, Security: security.SecurityConfig{Kind: security.KindNone}, FinalMask: func() *advanced.FinalMaskConfig {
			m := mask(advanced.Int32Range{From: 31, To: 13}, advanced.PortRange{From: 45241, To: 45243}, advanced.PortRange{From: 45317, To: 45317}, advanced.PortRange{From: 45241, To: 45243}, advanced.PortRange{})
			return &m
		}()}}}},
	}
}

func TestFinalMaskWireThroughThreeCompileCallers(t *testing.T) {
	input := wireBuildInput()
	before := mustMarshalCompileNodeJSON(t, input)
	node, err := xraymodel.BuildNodeIR(input)
	if err != nil {
		t.Fatal(err)
	}
	nodeBefore := mustMarshalCompileNodeJSON(t, node)
	compile := func() compiler.CompiledNode {
		got, err := compiler.CompileNode(compiler.CompileInput{Node: node, ClientStatIdentities: []compiler.ClientStatIdentity{{ClientID: compileNodeClientID, XrayUserStatIdentity: compileNodeEmail}}, CoreType: "xray", TargetVersion: "26.7.28", APIAddress: "127.0.0.1:11012"})
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	first, second := compile(), compile()
	in := first.Config["inbounds"].([]any)[1].(map[string]any)["streamSettings"].(map[string]any)
	out := first.Config["outbounds"].([]any)[0].(map[string]any)["streamSettings"].(map[string]any)
	download := out["xhttpSettings"].(map[string]any)["downloadSettings"].(map[string]any)
	const prefix = `{"quicParams":{"congestion":"ReNo","debug":false,"bbrProfile":"","brutalUp":"","brutalDown":"","initStreamReceiveWindow":0,"maxStreamReceiveWindow":0,"initConnectionReceiveWindow":0,"maxConnectionReceiveWindow":0,"maxIdleTimeout":0,"keepAlivePeriod":0,"disablePathMTUDiscovery":false,"maxIncomingStreams":0,"udpHop":`
	for n, tt := range []struct {
		stream map[string]any
		want   string
	}{{in, `{"ports":"","interval":"0-9"}`}, {out, `{"ports":"42071","interval":"19"}`}, {download, `{"ports":"45241-45243,45317,45241-45243,0","interval":"31-13"}`}} {
		actual := mustMarshalCompileNodeJSON(t, tt.stream["finalmask"])
		var want, got any
		if err := json.Unmarshal([]byte(prefix+tt.want+`}}`), &want); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(actual, &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("caller %d mask %s", n, actual)
		}
	}
	if string(before) != string(mustMarshalCompileNodeJSON(t, input)) || string(nodeBefore) != string(mustMarshalCompileNodeJSON(t, node)) {
		t.Fatal("typed source changed")
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatal("non-deterministic compile")
	}
	in["finalmask"].(map[string]any)["quicParams"].(map[string]any)["udpHop"].(map[string]any)["ports"] = "changed"
	if string(nodeBefore) != string(mustMarshalCompileNodeJSON(t, node)) || strings.Contains(string(second.JSON), "changed") {
		t.Fatal("outputs alias")
	}
}

func TestFinalMaskWireOriginalFailureAndNoPartial(t *testing.T) {
	input := wireBuildInput()
	// Inbound/top outbound defer QUIC validation to the original renderer.
	for _, side := range []string{"inbound", "outbound"} {
		t.Run(side, func(t *testing.T) {
			bad := wireBuildInput()
			if side == "inbound" {
				bad.Inbounds[0].FinalMask.QuicParams.UdpHop.Interval.From = 1
			} else {
				bad.Outbounds[0].VLESS.FinalMask.QuicParams.UdpHop.Interval.From = 1
			}
			node, err := xraymodel.BuildNodeIR(bad)
			if err != nil {
				t.Fatal(err)
			}
			before := mustMarshalCompileNodeJSON(t, node)
			got, err := compiler.CompileNode(compiler.CompileInput{Node: node, ClientStatIdentities: []compiler.ClientStatIdentity{{ClientID: compileNodeClientID, XrayUserStatIdentity: compileNodeEmail}}, CoreType: "xray", TargetVersion: "26.7.28", APIAddress: "127.0.0.1:11012"})
			if !reflect.DeepEqual(got, compiler.CompiledNode{}) || !errors.Is(err, advanced.ErrRenderFinalMask) || !strings.Contains(err.Error(), advanced.CodeInvalidUDPHopInterval) {
				t.Fatal(got, err)
			}
			if string(before) != string(mustMarshalCompileNodeJSON(t, node)) {
				t.Fatal("failure mutated input")
			}
		})
	}
	input.Outbounds[0].VLESS.DownloadSettings.FinalMask.QuicParams.UdpHop.Interval.From = 1
	before := mustMarshalCompileNodeJSON(t, input)
	node, err := xraymodel.BuildNodeIR(input)
	if err == nil || !reflect.DeepEqual(node, xraymodel.NodeIR{}) || !strings.Contains(err.Error(), "download_settings.final_mask.quicParams.udpHop.interval.from") {
		t.Fatal(node, err)
	}
	if string(before) != string(mustMarshalCompileNodeJSON(t, input)) {
		t.Fatal("builder failure mutated input")
	}
	// Real C17-F03 caller must discard an earlier successful outbound too.
	valid, err := xraymodel.BuildNodeIR(wireBuildInput())
	if err != nil {
		t.Fatal(err)
	}
	bad := valid.Outbounds[0]
	bad.VLESS.DownloadSettings.FinalMask.QuicParams.UdpHop.Interval.From = 1
	result, err := compiler.CompileOutbounds([]outbound.OutboundIR{{ID: "earlier", Tag: "earlier", Protocol: ir.ProtocolFreedom}, bad})
	if result != nil || err == nil || !strings.Contains(err.Error(), "download_settings") {
		t.Fatal(result, err)
	}
}
