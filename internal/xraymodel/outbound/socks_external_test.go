package outbound_test

import (
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
)

func TestBuildSocksOutboundIRUsesExportedCallerShape(t *testing.T) {
	input := outbound.ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: ir.OutboundConfig{
				ID:       "outbound-socks",
				Tag:      "socks-out",
				Protocol: ir.ProtocolSocks,
			},
		},
		Socks: outbound.SocksConfig{
			Address:   "proxy.example",
			Port:      1080,
			Username:  "proxy-user",
			Password:  "proxy-password",
			UserLevel: 4,
		},
	}

	got, err := outbound.BuildSocksOutboundIR(input)
	if err != nil {
		t.Fatalf("BuildSocksOutboundIR() error = %v", err)
	}
	if got.Socks == nil {
		t.Fatal("BuildSocksOutboundIR() returned nil Socks arm")
	}
	if got.Socks.Address != input.Socks.Address ||
		got.Socks.Port != input.Socks.Port ||
		got.Socks.Username != input.Socks.Username ||
		got.Socks.Password != input.Socks.Password ||
		got.Socks.UserLevel != input.Socks.UserLevel {
		t.Fatalf("Socks = %#v, want %#v", got.Socks, input.Socks)
	}
}
