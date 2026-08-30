package inbound_test

import (
	"encoding/json"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestBuildHysteria2InboundIRExternalConsumer(t *testing.T) {
	in := inbound.ResolvedInbound{
		ResolvedInbound: ir.ResolvedInbound{
			InboundConfig: ir.InboundConfig{
				ID:             "inbound-external",
				Tag:            "hysteria2-external",
				Protocol:       ir.ProtocolHysteria2,
				Listen:         "0.0.0.0",
				Port:           8443,
				ProtocolConfig: json.RawMessage(`{"version":2}`),
			},
		},
		Transport: transport.Config{Kind: transport.KindHysteria},
		Security:  security.SecurityConfig{Kind: security.KindTLS},
	}

	got, err := inbound.BuildHysteria2InboundIR(in, []ir.GlobalClient{{
		ID:       "client-external",
		Identity: json.RawMessage(`{"hy2_auth":"external-auth"}`),
	}})
	if err != nil {
		t.Fatalf("BuildHysteria2InboundIR() error = %v", err)
	}
	if got.ID != "inbound-external" || got.Hysteria2Version != 2 || len(got.Clients) != 1 {
		t.Fatalf("got = %#v", got)
	}
	if got.Clients[0].ID != "client-external" || got.Clients[0].Hysteria2Auth != "external-auth" {
		t.Fatalf("client = %#v", got.Clients[0])
	}
}
