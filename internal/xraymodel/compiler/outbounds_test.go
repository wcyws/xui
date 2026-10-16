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
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestCompileOutboundsMapsAllP0Protocols(t *testing.T) {
	protocols := []ir.ProtocolKind{
		ir.ProtocolFreedom,
		ir.ProtocolBlackhole,
		ir.ProtocolVLESS,
		ir.ProtocolHysteria2,
		ir.ProtocolSocks,
		ir.ProtocolHTTP,
		ir.ProtocolWireGuard,
	}
	inputs := make([]outbound.OutboundIR, 0, len(protocols))
	for i, protocol := range protocols {
		input := minimalOutbound(protocol)
		input.ID = "outbound-" + string(rune('a'+i))
		input.Tag = "tag-" + string(rune('a'+i))
		inputs = append(inputs, input)
	}

	compiled, err := compiler.CompileOutbounds(inputs)
	if err != nil {
		t.Fatalf("CompileOutbounds() error = %v", err)
	}
	if len(compiled) != len(inputs) {
		t.Fatalf("compiled length = %d, want %d", len(compiled), len(inputs))
	}
	for i, value := range compiled {
		wantProtocol := string(protocols[i])
		if protocols[i] == ir.ProtocolHysteria2 {
			wantProtocol = "hysteria"
		}
		if got := value["protocol"]; got != wantProtocol {
			t.Errorf("compiled[%d].protocol = %v, want %q", i, got, wantProtocol)
		}
		if got := value["tag"]; got != inputs[i].Tag {
			t.Errorf("compiled[%d].tag = %v, want %q", i, got, inputs[i].Tag)
		}
		mux, ok := value["mux"].(advanced.MuxJSON)
		if !ok {
			t.Errorf("compiled[%d].mux has type %T, want advanced.MuxJSON", i, value["mux"])
		} else if !mux.Enabled || mux.Concurrency != 2 || mux.XudpConcurrency != 3 || mux.XudpProxyUDP443 != "allow" {
			t.Errorf("compiled[%d].mux = %#v, want caller carrier", i, mux)
		}
		settings, ok := value["settings"].(map[string]any)
		if !ok {
			t.Fatalf("compiled[%d].settings has type %T, want map[string]any", i, value["settings"])
		}
		switch protocols[i] {
		case ir.ProtocolFreedom:
			if settings["domainStrategy"] != "UseIPv4" {
				t.Errorf("freedom domainStrategy = %v, want UseIPv4", settings["domainStrategy"])
			}
			fragment := settings["fragment"].(map[string]any)
			if fragment["packets"] != "tlshello" || fragment["maxSplit"] != "2-4" {
				t.Errorf("freedom fragment = %#v", fragment)
			}
			noises := settings["noises"].([]map[string]any)
			if noises[0]["type"] != "rand" || noises[0]["applyTo"] != "tcp" {
				t.Errorf("freedom noises = %#v", noises)
			}
			rules := settings["finalRules"].([]map[string]any)
			if rules[0]["action"] != "proxy" || rules[0]["network"].([]string)[0] != "tcp" {
				t.Errorf("freedom finalRules = %#v", rules)
			}
		case ir.ProtocolBlackhole:
			response, ok := settings["response"].(map[string]any)
			if !ok || response["type"] != string(outbound.BlackholeResponseType("none")) {
				t.Errorf("blackhole response = %#v, want type none", settings["response"])
			}
		case ir.ProtocolVLESS:
			if settings["address"] != "relay.example" || settings["port"] != 443 || settings["id"] != "00000000-0000-4000-8000-000000000001" || settings["encryption"] != "none" || settings["flow"] != "xtls-rprx-vision" {
				t.Errorf("vless settings = %#v", settings)
			}
			if _, ok := value["streamSettings"].(map[string]any); !ok {
				t.Errorf("vless streamSettings has type %T", value["streamSettings"])
			}
			stream := value["streamSettings"].(map[string]any)
			if stream["network"] != "tcp" || stream["security"] != "reality" {
				t.Errorf("vless stream identity = %#v", stream)
			}
			if _, ok := stream["tcpSettings"].(transport.RawSettingsJSON); !ok {
				t.Errorf("vless tcpSettings has type %T", stream["tcpSettings"])
			}
			if _, ok := stream["realitySettings"].(security.RealitySettingsJSON); !ok {
				t.Errorf("vless realitySettings has type %T", stream["realitySettings"])
			}
			sockopt, ok := stream["sockopt"].(advanced.SockoptJSON)
			if !ok || sockopt.Mark != 17 {
				t.Errorf("vless sockopt = %#v, want caller carrier", stream["sockopt"])
			}
		case ir.ProtocolHysteria2:
			if settings["address"] != "hy2.example" || settings["port"] != 443 || settings["version"] != 2 {
				t.Errorf("hysteria2 settings = %#v", settings)
			}
			if _, ok := value["streamSettings"].(map[string]any); !ok {
				t.Errorf("hysteria2 streamSettings has type %T", value["streamSettings"])
			}
			stream := value["streamSettings"].(map[string]any)
			if stream["network"] != "hysteria" || stream["security"] != "tls" {
				t.Errorf("hysteria2 stream identity = %#v", stream)
			}
			if _, ok := stream["hysteriaSettings"].(transport.HysteriaSettingsJSON); !ok {
				t.Errorf("hysteria2 hysteriaSettings has type %T", stream["hysteriaSettings"])
			}
			if _, ok := stream["tlsSettings"].(security.TLSSettingsJSON); !ok {
				t.Errorf("hysteria2 tlsSettings has type %T", stream["tlsSettings"])
			}
		case ir.ProtocolSocks:
			if settings["address"] != "socks.example" || settings["port"] != 1080 || settings["level"] != uint32(1) || settings["user"] != "user" || settings["pass"] != "pass" {
				t.Errorf("socks settings = %#v", settings)
			}
		case ir.ProtocolHTTP:
			if settings["address"] != "http.example" || settings["port"] != 8080 || settings["level"] != uint32(2) || settings["user"] != "user" || settings["pass"] != "pass" {
				t.Errorf("http settings = %#v", settings)
			}
		case ir.ProtocolWireGuard:
			if settings["secretKey"] != "private-key" || settings["address"].([]string)[0] != "10.0.0.2/32" || settings["mtu"] != int32(1420) {
				t.Errorf("wireguard settings = %#v", settings)
			}
			peers := settings["peers"].([]map[string]any)
			if peers[0]["endpoint"] != "wg.example:51820" || peers[0]["publicKey"] != "public-key" || peers[0]["preSharedKey"] != "pre-shared-key" {
				t.Errorf("wireguard peers = %#v", peers)
			}
			if !reflect.DeepEqual(settings["reserved"], []byte{1, 2, 3}) {
				t.Errorf("wireguard reserved = %#v", settings["reserved"])
			}
		}
	}
	canonical, err := compiler.RenderCanonicalJSON(compiled)
	if err != nil {
		t.Fatalf("RenderCanonicalJSON() error = %v", err)
	}
	if !strings.Contains(string(canonical), `"encryption":"none"`) || !strings.Contains(string(canonical), `"flow":"xtls-rprx-vision"`) || !strings.Contains(string(canonical), `"mark":17`) || !strings.Contains(string(canonical), `"xudpProxyUDP443":"allow"`) {
		t.Fatalf("carrier final JSON = %s", canonical)
	}
}

func TestCompileOutboundsPreservesOrderAndRejectsDuplicateIDsAndTags(t *testing.T) {
	inputs := []outbound.OutboundIR{
		{ID: "first", Tag: "first-tag", Protocol: ir.ProtocolFreedom},
		{ID: "second", Tag: "second-tag", Protocol: ir.ProtocolBlackhole, Blackhole: &outbound.BlackholeConfig{Response: outbound.BlackholeResponse{Type: "none"}}},
	}
	compiled, err := compiler.CompileOutbounds(inputs)
	if err != nil {
		t.Fatalf("CompileOutbounds() error = %v", err)
	}
	if compiled[0]["tag"] != "first-tag" || compiled[1]["tag"] != "second-tag" {
		t.Fatalf("compiled order = %#v", []any{compiled[0]["tag"], compiled[1]["tag"]})
	}

	inputs[1].Tag = inputs[0].Tag
	compiled, err = compiler.CompileOutbounds(inputs)
	if compiled != nil {
		t.Fatalf("duplicate tag compiled output = %#v, want nil", compiled)
	}
	if err == nil || !strings.Contains(err.Error(), "second") {
		t.Fatalf("duplicate tag error = %v, want outbound id", err)
	}

	emptyID := minimalOutbound(ir.ProtocolFreedom)
	emptyID.Tag = "empty-id"
	compiled, err = compiler.CompileOutbounds([]outbound.OutboundIR{emptyID})
	if compiled != nil || err == nil || !strings.Contains(err.Error(), "outbound_id=") {
		t.Fatalf("empty id result = %#v, %v; want typed outbound_id error", compiled, err)
	}

	first := minimalOutbound(ir.ProtocolFreedom)
	first.ID = "same-id"
	first.Tag = "first"
	second := minimalOutbound(ir.ProtocolBlackhole)
	second.ID = first.ID
	second.Tag = "second"
	compiled, err = compiler.CompileOutbounds([]outbound.OutboundIR{first, second})
	if compiled != nil || err == nil || !strings.Contains(err.Error(), "outbound_id=same-id") {
		t.Fatalf("duplicate id result = %#v, %v; want typed outbound_id error", compiled, err)
	}
}

func TestCompileOutboundsRendererFailureIncludesOutboundID(t *testing.T) {
	input := minimalOutbound(ir.ProtocolVLESS)
	input.ID = "broken-vless"
	input.VLESS.FinalMask.TCP = []advanced.TCPMask{{Type: "unsupported"}}

	compiled, err := compiler.CompileOutbounds([]outbound.OutboundIR{input})
	if compiled != nil {
		t.Fatalf("renderer failure compiled output = %#v, want nil", compiled)
	}
	if err == nil || !strings.Contains(err.Error(), input.ID) {
		t.Fatalf("renderer failure error = %v, want outbound id", err)
	}
	if !errors.Is(err, compiler.ErrCompileOutbounds) {
		t.Fatalf("renderer failure error = %v, want ErrCompileOutbounds", err)
	}
	if code, ok := derr.CodeOf(err); !ok || code != compiler.CodeCompileOutbounds {
		t.Fatalf("renderer failure code = %q, want %q", code, compiler.CodeCompileOutbounds)
	}
}

func TestCompileOutboundsRejectsMissingVLESSEncryption(t *testing.T) {
	input := minimalOutbound(ir.ProtocolVLESS)
	input.ID = "missing-encryption"
	input.VLESS.Encryption = ""

	compiled, err := compiler.CompileOutbounds([]outbound.OutboundIR{input})
	if compiled != nil {
		t.Fatalf("missing encryption compiled output = %#v, want nil", compiled)
	}
	if err == nil || !strings.Contains(err.Error(), "outbound_id=missing-encryption") || !strings.Contains(err.Error(), "encryption") {
		t.Fatalf("missing encryption error = %v, want outbound_id and encryption", err)
	}
}

func TestCompileOutboundsRendersXHTTPXMUXCarrier(t *testing.T) {
	input := minimalOutbound(ir.ProtocolVLESS)
	input.ID = "xhttp-xmux"
	// This direct IR fixture exercises the compiler's XHTTP carrier path;
	// PM05's builder still owns the P0 VLESS + RAW + REALITY restriction.
	input.VLESS.Security = security.SecurityConfig{Kind: security.KindNone}
	input.VLESS.Transport = transport.Config{
		Kind:  transport.KindXHTTP,
		XHTTP: &transport.XHTTPSettings{Mode: "stream-up"},
	}
	input.XMUX = advanced.XMUXConfig{MaxConnections: "3-5"}

	compiled, err := compiler.CompileOutbounds([]outbound.OutboundIR{input})
	if err != nil {
		t.Fatalf("CompileOutbounds() error = %v", err)
	}
	stream := compiled[0]["streamSettings"].(map[string]any)
	xhttp := stream["xhttpSettings"].(map[string]any)
	if xhttp["mode"] != "stream-up" {
		t.Fatalf("xhttp mode = %#v, want stream-up", xhttp["mode"])
	}
	xmux, ok := xhttp["xmux"].(advanced.XMUXJSON)
	if !ok || xmux.MaxConnections != "3-5" {
		t.Fatalf("xhttp xmux = %#v, want caller carrier", xhttp["xmux"])
	}
	canonical, err := compiler.RenderCanonicalJSON(compiled)
	if err != nil {
		t.Fatalf("RenderCanonicalJSON() error = %v", err)
	}
	if !strings.Contains(string(canonical), `"maxConnections":"3-5"`) {
		t.Fatalf("xhttp xmux final JSON = %s", canonical)
	}
}

func TestCompileOutboundsLaterFailureDoesNotExposePartial(t *testing.T) {
	broken := minimalOutbound(ir.ProtocolVLESS)
	broken.ID = "later-broken"
	broken.VLESS.FinalMask.TCP = []advanced.TCPMask{{Type: "unsupported"}}

	compiled, err := compiler.CompileOutbounds([]outbound.OutboundIR{
		{ID: "first", Tag: "first", Protocol: ir.ProtocolFreedom},
		broken,
	})
	if compiled != nil {
		t.Fatalf("later failure compiled output = %#v, want nil", compiled)
	}
	if err == nil || !strings.Contains(err.Error(), broken.ID) {
		t.Fatalf("later failure error = %v, want outbound id", err)
	}
}

func TestCompileOutboundsDoesNotMutateOrAliasInput(t *testing.T) {
	input := minimalOutbound(ir.ProtocolWireGuard)
	input.ID = "wireguard-isolation"
	input.Tag = "wireguard"
	want := input

	compiled, err := compiler.CompileOutbounds([]outbound.OutboundIR{input})
	if err != nil {
		t.Fatalf("CompileOutbounds() error = %v", err)
	}
	if !reflect.DeepEqual(input, want) {
		t.Fatalf("input changed: got %#v, want %#v", input, want)
	}

	settings := compiled[0]["settings"].(map[string]any)
	settings["address"].([]string)[0] = "changed.example"
	settings["reserved"].([]byte)[0] = 9
	settings["peers"].([]map[string]any)[0]["endpoint"] = "changed:1"
	if !reflect.DeepEqual(input, want) {
		t.Fatalf("compiled output aliases input: got %#v, want %#v", input, want)
	}
}

func TestCompileOutboundsDoesNotAliasRendererOutputs(t *testing.T) {
	raw := json.RawMessage(`{"mode":"prefix"}`)
	input := minimalOutbound(ir.ProtocolVLESS)
	input.ID = "vless-renderer-isolation"
	input.VLESS.Transport = transport.Config{
		Kind: transport.KindWS,
		WS:   &transport.WSSettings{Headers: map[string]string{"Host": "relay.example"}},
	}
	input.VLESS.Security = security.SecurityConfig{
		Kind: security.KindTLS,
		TLS:  &security.TLSSettings{ALPN: []string{"h2"}},
	}
	input.VLESS.FinalMask = advanced.FinalMaskConfig{
		TCP: []advanced.TCPMask{{Type: "header-custom", Settings: &raw}},
	}
	input.Sockopt = advanced.SockoptConfig{
		Mark:                 17,
		CustomSockopt:        []advanced.CustomSockoptConfig{{System: "linux"}},
		TrustedXForwardedFor: []string{"10.0.0.1"},
	}
	want := input

	compiled, err := compiler.CompileOutbounds([]outbound.OutboundIR{input})
	if err != nil {
		t.Fatalf("CompileOutbounds() error = %v", err)
	}
	stream := compiled[0]["streamSettings"].(map[string]any)
	ws := stream["wsSettings"].(transport.WebSocketSettingsJSON)
	ws.Headers["Host"] = "changed.example"
	tls := stream["tlsSettings"].(security.TLSSettingsJSON)
	tls.ALPN[0] = "http/1.1"
	sockopt := stream["sockopt"].(advanced.SockoptJSON)
	sockopt.CustomSockopt[0].System = "changed"
	sockopt.TrustedXForwardedFor[0] = "192.0.2.1"
	finalMask := stream["finalmask"].(advanced.FinalMaskJSON)
	finalMask.TCP[0].Type = "changed"
	(*finalMask.TCP[0].Settings)[0] = 'X'

	if !reflect.DeepEqual(input, want) {
		t.Fatalf("renderer output aliases input: got %#v, want %#v", input, want)
	}
}

func minimalOutbound(protocol ir.ProtocolKind) outbound.OutboundIR {
	input := outbound.OutboundIR{
		Protocol: protocol,
		Mux: advanced.MuxConfig{
			Enabled:         true,
			Concurrency:     2,
			XudpConcurrency: 3,
			XudpProxyUDP443: "allow",
		},
	}
	switch protocol {
	case ir.ProtocolFreedom:
		input.Freedom.DomainStrategy = "UseIPv4"
		input.Freedom.Fragment = &outbound.FreedomFragment{
			Packets:  "tlshello",
			Length:   &outbound.FreedomRange{From: 1, To: 2},
			Interval: &outbound.FreedomRange{From: 3, To: 4},
			MaxSplit: &outbound.FreedomRange{From: 2, To: 4},
		}
		input.Freedom.Noises = []outbound.FreedomNoise{{Type: "rand", Packet: "4-8", ApplyTo: "tcp"}}
		input.Freedom.FinalRules = []outbound.FreedomFinalRule{{Action: "proxy", Network: []string{"tcp"}}}
	case ir.ProtocolBlackhole:
		input.Blackhole = &outbound.BlackholeConfig{Response: outbound.BlackholeResponse{Type: "none"}}
	case ir.ProtocolVLESS:
		input.VLESS = &outbound.VLESSConfig{
			Address:     "relay.example",
			Port:        443,
			ServiceUUID: "00000000-0000-4000-8000-000000000001",
			Encryption:  "none",
			Flow:        "xtls-rprx-vision",
			Transport:   transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
			Security: security.SecurityConfig{
				Kind:    security.KindReality,
				Reality: &security.RealitySettings{ServerName: "relay.example", PublicKey: "public-key"},
			},
		}
		input.Sockopt = advanced.SockoptConfig{Mark: 17}
	case ir.ProtocolHysteria2:
		input.Hysteria2 = &outbound.Hysteria2Config{
			Version:   2,
			Address:   "hy2.example",
			Port:      443,
			Transport: transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2}},
			Security:  security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{}},
		}
	case ir.ProtocolSocks:
		input.Socks = &outbound.SocksConfig{Address: "socks.example", Port: 1080, Username: "user", Password: "pass", UserLevel: 1}
	case ir.ProtocolHTTP:
		input.HTTP = &outbound.HTTPConfig{Address: "http.example", Port: 8080, Username: "user", Password: "pass", UserLevel: 2}
	case ir.ProtocolWireGuard:
		input.WireGuard = &outbound.WireGuardConfig{
			PrivateKey: "private-key",
			Addresses:  []string{"10.0.0.2/32"},
			Peers: []outbound.WireGuardPeerConfig{{
				Endpoint:     "wg.example:51820",
				PublicKey:    "public-key",
				PreSharedKey: "pre-shared-key",
			}},
			Reserved: []byte{1, 2, 3},
			MTU:      1420,
		}
	}
	return input
}

func TestCompileOrdinaryVLESSExactAccountAndSources(t *testing.T) {
	id := "Upstream.Short.Account"
	zero, max := uint32(0), ^uint32(0)
	for _, kind := range []transport.Kind{transport.KindRaw, transport.KindXHTTP, transport.KindWS, transport.KindGRPC} {
		for _, level := range []*uint32{nil, &zero, &max} {
			input := minimalOutbound(ir.ProtocolVLESS)
			input.ID, input.Tag = "ordinary", "ordinary"
			input.VLESS.ID, input.VLESS.Level, input.VLESS.ServiceUUID = &id, level, ""
			input.VLESS.Flow = ""
			input.VLESS.Transport = transport.Config{Kind: kind}
			switch kind {
			case transport.KindRaw:
				input.VLESS.Transport.Raw = &transport.RawSettings{}
			case transport.KindXHTTP:
				input.VLESS.Transport.XHTTP = &transport.XHTTPSettings{}
			case transport.KindWS:
				input.VLESS.Transport.WS = &transport.WSSettings{Path: "/ordinary"}
			case transport.KindGRPC:
				input.VLESS.Transport.GRPC = &transport.GRPCSettings{ServiceName: "ordinary"}
			}
			input.VLESS.Security = security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ServerName: "ordinary.example.test", ALPN: []string{"h2"}}}
			before, _ := json.Marshal(input)
			got, err := compiler.CompileOutbounds([]outbound.OutboundIR{input})
			if err != nil {
				t.Fatal(err)
			}
			settings := got[0]["settings"].(map[string]any)
			want := map[string]any{"address": input.VLESS.Address, "port": input.VLESS.Port, "id": id, "encryption": "none"}
			if level != nil {
				want["level"] = *level
			}
			if !reflect.DeepEqual(settings, want) {
				t.Fatalf("settings = %#v, want %#v", settings, want)
			}
			after, _ := json.Marshal(input)
			if string(before) != string(after) {
				t.Fatal("compiler mutated input")
			}
		}
	}
	for _, mode := range []string{"missing", "both", "empty", "whitespace", "internal level"} {
		t.Run(mode, func(t *testing.T) {
			input := minimalOutbound(ir.ProtocolVLESS)
			input.ID, input.Tag = "ordinary", "ordinary"
			switch mode {
			case "missing":
				input.VLESS.ServiceUUID = ""
			case "both":
				input.VLESS.ID = &id
			case "empty":
				empty := ""
				input.VLESS.ID = &empty
				input.VLESS.ServiceUUID = ""
			case "whitespace":
				bad := " upstream "
				input.VLESS.ID = &bad
				input.VLESS.ServiceUUID = ""
			case "internal level":
				input.VLESS.Level = &zero
			}
			first := minimalOutbound(ir.ProtocolFreedom)
			first.ID, first.Tag = "first", "first"
			got, err := compiler.CompileOutbounds([]outbound.OutboundIR{first, input})
			var d *derr.DomainError
			if got != nil || !errors.As(err, &d) || d.Code != compiler.CodeCompileOutbounds {
				t.Fatalf("failure = %#v %v", got, err)
			}
			if strings.Contains(err.Error(), id) || strings.Contains(err.Error(), input.VLESS.Address) {
				t.Fatal("diagnostic leaks credential/endpoint")
			}
		})
	}
}
