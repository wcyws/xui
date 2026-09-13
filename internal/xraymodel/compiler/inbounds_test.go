package compiler_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const compilerTestUUID = "11111111-1111-4111-8111-111111111111"

func TestCompileInboundsVLESSUsesTypedFinalPlacement(t *testing.T) {
	input := vlessInbound(transport.Config{
		Kind:  transport.KindXHTTP,
		XHTTP: &transport.XHTTPSettings{Mode: "stream-up"},
	}, security.SecurityConfig{
		Kind: security.KindReality,
		Reality: &security.RealitySettings{
			Target:      "example.test:443",
			ServerNames: []string{"example.test"},
			PrivateKey:  "private-key",
			ShortIDs:    []string{"0123456789abcdef"},
		},
	})
	input.Decryption = "none"
	input.Clients = []inbound.ClientIR{
		{ID: "client-1", UUID: compilerTestUUID, Email: "one@example.test", Flow: "xtls-rprx-vision"},
		{ID: "client-2", UUID: "22222222-2222-4222-8222-222222222222"},
	}
	input.XMUX = advanced.XMUXConfig{MaxConnections: "3-5"}

	got, err := compiler.CompileInbounds([]inbound.InboundIR{input}, []compiler.ClientStatIdentity{
		{ClientID: "client-1", XrayUserStatIdentity: "client-1-stat"},
		{ClientID: "client-2", XrayUserStatIdentity: "client-2-stat"},
	})
	if err != nil {
		t.Fatalf("CompileInbounds() error = %v", err)
	}
	if len(got.JSON) != 1 {
		t.Fatalf("len(output) = %d, want 1", len(got.JSON))
	}
	if got.JSON[0]["protocol"] != "vless" || got.JSON[0]["tag"] != input.Tag || got.JSON[0]["listen"] != input.Listen {
		t.Fatalf("identity/protocol = %#v, want VLESS inbound identity", got.JSON[0])
	}

	settings := got.JSON[0]["settings"].(map[string]any)
	clients := settings["clients"].([]map[string]any)
	if settings["decryption"] != "none" || clients[0]["id"] != compilerTestUUID || clients[0]["flow"] != "xtls-rprx-vision" || clients[1]["id"] != "22222222-2222-4222-8222-222222222222" {
		t.Fatalf("VLESS settings = %#v, want typed clients/decryption", settings)
	}

	stream := got.JSON[0]["streamSettings"].(map[string]any)
	if stream["network"] != "splithttp" || stream["security"] != "reality" {
		t.Fatalf("stream identity = %#v, want splithttp/reality", stream)
	}
	if _, ok := stream["realitySettings"].(security.RealitySettingsJSON); !ok {
		t.Fatalf("realitySettings type = %T, want typed renderer output", stream["realitySettings"])
	}
	xhttp, ok := stream["xhttpSettings"].(map[string]any)
	if !ok {
		t.Fatalf("xhttpSettings type = %T, want map", stream["xhttpSettings"])
	}
	if xhttp["mode"] != "stream-up" {
		t.Fatalf("xhttp mode = %#v, want stream-up", xhttp["mode"])
	}
	if xmux, ok := xhttp["xmux"].(advanced.XMUXJSON); !ok || xmux.MaxConnections != "3-5" {
		t.Fatalf("xhttp xmux = %#v, want typed XMUX", xhttp["xmux"])
	}
	if _, ok := stream["sockopt"].(advanced.SockoptJSON); !ok {
		t.Fatalf("sockopt type = %T, want typed renderer output", stream["sockopt"])
	}
	if _, ok := stream["finalmask"].(advanced.FinalMaskJSON); !ok {
		t.Fatalf("finalmask type = %T, want typed renderer output", stream["finalmask"])
	}

	canonical, err := compiler.RenderCanonicalJSON(got.JSON)
	if err != nil {
		t.Fatalf("RenderCanonicalJSON() error = %v", err)
	}
	if !strings.Contains(string(canonical), `"xhttpSettings"`) || strings.Contains(string(canonical), `"xmux":null`) {
		t.Fatalf("final JSON placement = %s", canonical)
	}
}

func TestCompileInboundsHysteria2UsesTypedAuthAndTransport(t *testing.T) {
	input := hysteria2Inbound()
	input.Clients = []inbound.ClientIR{
		{ID: "client-2", Hysteria2Auth: "auth-two", Email: "two@example.test"},
		{ID: "client-1", Hysteria2Auth: "auth-one"},
	}

	got, err := compiler.CompileInbounds([]inbound.InboundIR{input}, []compiler.ClientStatIdentity{
		{ClientID: "client-1", XrayUserStatIdentity: "client-1-stat"},
		{ClientID: "client-2", XrayUserStatIdentity: "client-2-stat"},
	})
	if err != nil {
		t.Fatalf("CompileInbounds() error = %v", err)
	}
	settings := got.JSON[0]["settings"].(map[string]any)
	clients := settings["clients"].([]map[string]any)
	if got.JSON[0]["protocol"] != "hysteria" || settings["version"] != 2 {
		t.Fatalf("HY2 protocol/settings = %#v/%#v, want hysteria/version 2", got.JSON[0]["protocol"], settings)
	}
	if clients[0]["auth"] != "auth-two" || clients[0]["email"] != "client-2-stat" || clients[1]["auth"] != "auth-one" || clients[1]["email"] != "client-1-stat" {
		t.Fatalf("HY2 clients = %#v, want auth/email in caller order", clients)
	}
	stream := got.JSON[0]["streamSettings"].(map[string]any)
	if stream["network"] != "hysteria" || stream["security"] != "tls" {
		t.Fatalf("HY2 stream identity = %#v, want hysteria/tls", stream)
	}
	transportSettings, ok := stream["hysteriaSettings"].(transport.HysteriaSettingsJSON)
	if !ok || transportSettings.Version != 2 || transportSettings.UDPIdleTimeout != 60 {
		t.Fatalf("hysteriaSettings = %#v, want typed version/timeout", stream["hysteriaSettings"])
	}
}

func TestCompileInboundsPreservesInboundOrder(t *testing.T) {
	first := vlessInbound(transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, security.SecurityConfig{Kind: security.KindNone})
	first.ID, first.Tag = "first", "first-tag"
	second := hysteria2Inbound()
	second.ID, second.Tag = "second", "second-tag"

	got, err := compiler.CompileInbounds([]inbound.InboundIR{first, second}, nil)
	if err != nil {
		t.Fatalf("CompileInbounds() error = %v", err)
	}
	if got.JSON[0]["tag"] != "first-tag" || got.JSON[1]["tag"] != "second-tag" {
		t.Fatalf("output tags = %#v/%#v, want caller order", got.JSON[0]["tag"], got.JSON[1]["tag"])
	}
}

func TestCompileInboundsRendererFailuresStopWithInboundID(t *testing.T) {
	base := func() inbound.InboundIR {
		return vlessInbound(transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, security.SecurityConfig{Kind: security.KindNone})
	}
	tests := []struct {
		name   string
		input  func() inbound.InboundIR
		wantID string
	}{
		{
			name:   "raw transport",
			wantID: "inbound-1",
			input: func() inbound.InboundIR {
				input := base()
				input.Transport = transport.Config{Kind: transport.KindRaw}
				return input
			},
		},
		{
			name:   "xhttp transport",
			wantID: "inbound-1",
			input: func() inbound.InboundIR {
				input := base()
				input.Transport = transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Mode: "invalid"}}
				return input
			},
		},
		{
			name:   "websocket transport",
			wantID: "inbound-1",
			input: func() inbound.InboundIR {
				input := base()
				input.Transport = transport.Config{Kind: transport.KindWS}
				return input
			},
		},
		{
			name:   "grpc transport",
			wantID: "inbound-1",
			input: func() inbound.InboundIR {
				input := base()
				input.Transport = transport.Config{Kind: transport.KindGRPC}
				return input
			},
		},
		{
			name:   "hysteria transport",
			wantID: "hysteria2-1",
			input: func() inbound.InboundIR {
				input := hysteria2Inbound()
				input.Transport = transport.Config{Kind: transport.KindHysteria}
				return input
			},
		},
		{
			name:   "tls security",
			wantID: "inbound-1",
			input: func() inbound.InboundIR {
				input := base()
				input.Security = security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{AllowInsecure: true}}
				return input
			},
		},
		{
			name:   "reality security",
			wantID: "inbound-1",
			input: func() inbound.InboundIR {
				input := base()
				input.Security = security.SecurityConfig{Kind: security.KindReality}
				return input
			},
		},
		{
			name:   "sockopt",
			wantID: "inbound-1",
			input: func() inbound.InboundIR {
				input := base()
				input.Sockopt.TCPFastOpen = "invalid"
				return input
			},
		},
		{
			name:   "finalmask",
			wantID: "inbound-1",
			input: func() inbound.InboundIR {
				input := base()
				input.FinalMask.TCP = []advanced.TCPMask{{Type: "invalid"}}
				return input
			},
		},
		{
			name:   "xmux",
			wantID: "inbound-1",
			input: func() inbound.InboundIR {
				input := base()
				input.XMUX = advanced.XMUXConfig{MaxConcurrency: "1-2", MaxConnections: "3-4"}
				return input
			},
		},
		{
			name:   "vless protocol",
			wantID: "inbound-1",
			input: func() inbound.InboundIR {
				input := base()
				input.Clients = []inbound.ClientIR{{ID: "client-1", UUID: "not-a-uuid"}}
				return input
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := compiler.CompileInbounds([]inbound.InboundIR{test.input()}, []compiler.ClientStatIdentity{
				{ClientID: "client-1", XrayUserStatIdentity: "client-1-stat"},
			})
			if !reflect.DeepEqual(got, compiler.CompiledInbounds{}) {
				t.Fatalf("output = %#v, want zero output", got)
			}
			if err == nil || !strings.Contains(err.Error(), "inbound_id="+test.wantID) {
				t.Fatalf("error = %v, want inbound_id=%s", err, test.wantID)
			}
		})
	}
}

func TestCompileInboundsRejectsInvalidAndDuplicateInbounds(t *testing.T) {
	base := func() inbound.InboundIR {
		return vlessInbound(transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, security.SecurityConfig{Kind: security.KindNone})
	}
	tests := []struct {
		name  string
		input []inbound.InboundIR
	}{
		{
			name: "unsupported protocol",
			input: []inbound.InboundIR{func() inbound.InboundIR {
				input := base()
				input.Protocol = ir.ProtocolKind("trojan")
				return input
			}()},
		},
		{
			name: "duplicate id",
			input: func() []inbound.InboundIR {
				first := base()
				second := base()
				second.Tag = "other-tag"
				return []inbound.InboundIR{first, second}
			}(),
		},
		{
			name: "duplicate tag",
			input: func() []inbound.InboundIR {
				first := base()
				second := base()
				second.ID = "other-id"
				return []inbound.InboundIR{first, second}
			}(),
		},
		{
			name: "later failure drops earlier output",
			input: func() []inbound.InboundIR {
				first := base()
				second := base()
				second.ID = "second-id"
				second.Transport = transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Mode: "invalid"}}
				return []inbound.InboundIR{first, second}
			}(),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := compiler.CompileInbounds(test.input, nil)
			if !reflect.DeepEqual(got, compiler.CompiledInbounds{}) || err == nil {
				t.Fatalf("CompileInbounds() = %#v, %v; want zero output and error", got, err)
			}
			if !strings.Contains(err.Error(), "inbound_id=") {
				t.Fatalf("error = %v, want inbound_id", err)
			}
		})
	}
}

func TestCompileInboundsDoesNotMutateOrAliasInput(t *testing.T) {
	input := vlessInbound(transport.Config{
		Kind: transport.KindWS,
		WS:   &transport.WSSettings{Headers: map[string]string{"Host": "example.test"}},
	}, security.SecurityConfig{Kind: security.KindNone})
	input.Sockopt = advanced.SockoptConfig{
		CustomSockopt:        []advanced.CustomSockoptConfig{{System: "linux"}},
		TrustedXForwardedFor: []string{"10.0.0.1"},
	}
	raw := json.RawMessage(`{"mode":"prefix"}`)
	input.FinalMask = advanced.FinalMaskConfig{TCP: []advanced.TCPMask{{Type: "header-custom", Settings: &raw}}}
	inputBytes, err := json.Marshal(input)
	if err != nil {
		t.Fatalf("json.Marshal(input) error = %v", err)
	}

	got, err := compiler.CompileInbounds([]inbound.InboundIR{input}, nil)
	if err != nil {
		t.Fatalf("CompileInbounds() error = %v", err)
	}
	stream := got.JSON[0]["streamSettings"].(map[string]any)
	ws := stream["wsSettings"].(transport.WebSocketSettingsJSON)
	ws.Headers["Host"] = "changed.example"
	sockopt := stream["sockopt"].(advanced.SockoptJSON)
	sockopt.CustomSockopt[0].System = "changed"
	sockopt.TrustedXForwardedFor[0] = "192.0.2.1"
	finalMask := stream["finalmask"].(advanced.FinalMaskJSON)
	finalMask.TCP[0].Type = "changed"
	(*finalMask.TCP[0].Settings)[0] = 'X'

	afterBytes, err := json.Marshal(input)
	if err != nil {
		t.Fatalf("json.Marshal(input after) error = %v", err)
	}
	if !reflect.DeepEqual(inputBytes, afterBytes) {
		t.Fatalf("CompileInbounds() mutated or aliased input: before=%s after=%s", inputBytes, afterBytes)
	}
}

func vlessInbound(transportConfig transport.Config, securityConfig security.SecurityConfig) inbound.InboundIR {
	return inbound.InboundIR{
		ID:        "inbound-1",
		Tag:       "vless-in",
		Protocol:  ir.ProtocolVLESS,
		Listen:    "127.0.0.1",
		Port:      443,
		Transport: transportConfig,
		Security:  securityConfig,
	}
}

func hysteria2Inbound() inbound.InboundIR {
	return inbound.InboundIR{
		ID:               "hysteria2-1",
		Tag:              "hysteria2-in",
		Protocol:         ir.ProtocolHysteria2,
		Listen:           "127.0.0.1",
		Port:             8443,
		Hysteria2Version: 2,
		Transport: transport.Config{
			Kind:     transport.KindHysteria,
			Hysteria: &transport.HysteriaSettings{Version: 2, UDPIdleTimeout: 60},
		},
		Security: security.SecurityConfig{
			Kind: security.KindTLS,
			TLS:  &security.TLSSettings{},
		},
	}
}
