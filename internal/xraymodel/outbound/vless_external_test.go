package outbound_test

import (
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestBuildVLESSOutboundIRUsesExportedCallerShape(t *testing.T) {
	input := outbound.ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: ir.OutboundConfig{
				ID:       "outbound-vless",
				Tag:      "vless-out",
				Protocol: ir.ProtocolVLESS,
			},
		},
		VLESS: outbound.VLESSConfig{
			Address:     "relay.example",
			Port:        443,
			ServiceUUID: "11111111-1111-4111-8111-111111111111",
			Encryption:  "none",
			Transport: transport.Config{
				Kind: transport.KindRaw,
			},
			Security: security.SecurityConfig{
				Kind: security.KindReality,
			},
		},
	}

	got, err := outbound.BuildVLESSOutboundIR(input)
	if err != nil {
		t.Fatalf("BuildVLESSOutboundIR() error = %v", err)
	}
	if got.VLESS == nil {
		t.Fatal("BuildVLESSOutboundIR() returned nil VLESS arm")
	}
	if got.VLESS.Address != input.VLESS.Address ||
		got.VLESS.Port != input.VLESS.Port ||
		got.VLESS.ServiceUUID != input.VLESS.ServiceUUID {
		t.Fatalf("VLESS = %#v, want endpoint %s:%d and service UUID", got.VLESS, input.VLESS.Address, input.VLESS.Port)
	}
}

func TestOrdinaryVLESSExportedBuilderCompilerChain(t *testing.T) {
	id := "Upstream.CaseSensitive"
	zero, max := uint32(0), ^uint32(0)
	for _, kind := range []transport.Kind{transport.KindRaw, transport.KindXHTTP, transport.KindWS, transport.KindGRPC} {
		for _, level := range []*uint32{nil, &zero, &max} {
			input := outbound.ResolvedOutbound{
				ResolvedOutbound: ir.ResolvedOutbound{OutboundConfig: ir.OutboundConfig{ID: "ordinary", Tag: "ordinary", Protocol: ir.ProtocolVLESS}},
				VLESS: outbound.VLESSConfig{Address: "upstream.example.test", Port: 24443, ID: &id, Level: level, Encryption: "none",
					Transport: transport.Config{Kind: kind}, Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ServerName: "upstream.example.test", ALPN: []string{"h2"}}}},
			}
			switch kind {
			case transport.KindRaw:
				input.VLESS.Transport.Raw = &transport.RawSettings{}
				input.VLESS.Flow = "xtls-rprx-vision"
			case transport.KindXHTTP:
				input.VLESS.Transport.XHTTP = &transport.XHTTPSettings{}
			case transport.KindWS:
				input.VLESS.Transport.WS = &transport.WSSettings{Host: "upstream.example.test", Path: "/ordinary"}
			case transport.KindGRPC:
				input.VLESS.Transport.GRPC = &transport.GRPCSettings{ServiceName: "ordinary", Authority: "upstream.example.test"}
			}
			built, err := outbound.BuildVLESSOutboundIR(input)
			if err != nil {
				t.Fatal(err)
			}
			compiled, err := compiler.CompileOutbounds([]outbound.OutboundIR{built})
			if err != nil {
				t.Fatal(err)
			}
			want := map[string]any{"address": input.VLESS.Address, "port": input.VLESS.Port, "id": id, "encryption": "none"}
			if level != nil {
				want["level"] = *level
			}
			if input.VLESS.Flow != "" {
				want["flow"] = input.VLESS.Flow
			}
			if !reflect.DeepEqual(compiled[0]["settings"], want) {
				t.Fatalf("settings = %#v, want %#v", compiled[0]["settings"], want)
			}
			stream := compiled[0]["streamSettings"].(map[string]any)
			if stream["security"] != "tls" || !reflect.DeepEqual(stream["tlsSettings"], security.TLSSettingsJSON{ServerName: "upstream.example.test", ALPN: []string{"h2"}}) {
				t.Fatal("ordinary TLS fields changed")
			}
			switch kind {
			case transport.KindWS:
				if stream["network"] != "websocket" || !reflect.DeepEqual(stream["wsSettings"], transport.WebSocketSettingsJSON{Host: "upstream.example.test", Path: "/ordinary"}) {
					t.Fatal("ordinary WS fields changed")
				}
			case transport.KindGRPC:
				if stream["network"] != "grpc" || !reflect.DeepEqual(stream["grpcSettings"], transport.GRPCSettingsJSON{ServiceName: "ordinary", Authority: "upstream.example.test"}) {
					t.Fatal("ordinary gRPC fields changed")
				}
			}
		}
	}
}
