package inbound_test

import (
	"encoding/json"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestBuildVLESSInboundIRExternalConsumer(t *testing.T) {
	in := inbound.ResolvedInbound{
		ResolvedInbound: ir.ResolvedInbound{
			InboundConfig: ir.InboundConfig{
				ID:             "inbound-external",
				Tag:            "vless-external",
				Protocol:       ir.ProtocolVLESS,
				Listen:         "0.0.0.0",
				Port:           443,
				ProtocolConfig: json.RawMessage(`{"decryption":"none","flow":"xtls-rprx-vision"}`),
			},
		},
		Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
		Security:  security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{}},
	}

	got, err := inbound.BuildVLESSInboundIR(in, []ir.GlobalClient{{
		ID:       "client-external",
		Identity: json.RawMessage(`{"uuid":"11111111-1111-4111-8111-111111111111"}`),
	}})
	if err != nil {
		t.Fatalf("BuildVLESSInboundIR() error = %v", err)
	}
	if got.ID != "inbound-external" || len(got.Clients) != 1 || got.Clients[0].ID != "client-external" {
		t.Fatalf("got = %#v", got)
	}
}
