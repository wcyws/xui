package outbound_test

import (
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestBuildHysteria2OutboundIRUsesExportedCallerShape(t *testing.T) {
	input := outbound.ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: ir.OutboundConfig{
				ID:       "outbound-hysteria2",
				Tag:      "hysteria2-out",
				Protocol: ir.ProtocolHysteria2,
			},
		},
		Hysteria2: outbound.Hysteria2Config{
			Version: 2,
			Address: "example.com",
			Port:    443,
			Transport: transport.Config{
				Kind: transport.KindHysteria,
			},
			Security: security.SecurityConfig{
				Kind: security.KindTLS,
			},
		},
	}

	got, err := outbound.BuildHysteria2OutboundIR(input)
	if err != nil {
		t.Fatalf("BuildHysteria2OutboundIR() error = %v", err)
	}
	if got.Hysteria2 == nil {
		t.Fatal("BuildHysteria2OutboundIR() returned nil Hysteria2 arm")
	}
	if got.Hysteria2.Version != input.Hysteria2.Version ||
		got.Hysteria2.Address != input.Hysteria2.Address ||
		got.Hysteria2.Port != input.Hysteria2.Port {
		t.Fatalf("Hysteria2 = %#v, want endpoint %s:%d", got.Hysteria2, input.Hysteria2.Address, input.Hysteria2.Port)
	}
}
