package outbound_test

import (
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
)

func TestBuildWireGuardOutboundIRUsesExportedCallerShape(t *testing.T) {
	input := outbound.ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: ir.OutboundConfig{
				ID:       "outbound-wireguard",
				Tag:      "wireguard-out",
				Protocol: ir.ProtocolWireGuard,
			},
		},
		WireGuard: outbound.WireGuardConfig{
			PrivateKey: "private-key",
			Addresses:  []string{"10.0.0.2/32"},
			Peers: []outbound.WireGuardPeerConfig{{
				Endpoint:  "peer.example:51820",
				PublicKey: "peer-public-key",
			}},
			Interface: "wg-warp",
			MTU:       1420,
			Workers:   2,
		},
	}

	got, err := outbound.BuildWireGuardOutboundIR(input)
	if err != nil {
		t.Fatalf("BuildWireGuardOutboundIR() error = %v", err)
	}
	if got.WireGuard == nil {
		t.Fatal("BuildWireGuardOutboundIR() returned nil WireGuard arm")
	}
	if got.WireGuard.PrivateKey != input.WireGuard.PrivateKey ||
		got.WireGuard.Addresses[0] != input.WireGuard.Addresses[0] ||
		got.WireGuard.Peers[0].Endpoint != input.WireGuard.Peers[0].Endpoint ||
		got.WireGuard.Peers[0].PublicKey != input.WireGuard.Peers[0].PublicKey ||
		got.WireGuard.Interface != input.WireGuard.Interface ||
		got.WireGuard.MTU != input.WireGuard.MTU ||
		got.WireGuard.Workers != input.WireGuard.Workers {
		t.Fatalf("WireGuard = %#v, want %#v", got.WireGuard, input.WireGuard)
	}
}
