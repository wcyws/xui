package outbound_test

import (
	"testing"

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
