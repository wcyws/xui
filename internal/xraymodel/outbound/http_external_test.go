package outbound_test

import (
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
)

func TestBuildHTTPOutboundIRUsesExportedCallerShape(t *testing.T) {
	input := outbound.ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: ir.OutboundConfig{
				ID:       "outbound-http",
				Tag:      "http-out",
				Protocol: ir.ProtocolHTTP,
			},
		},
		HTTP: outbound.HTTPConfig{
			Address:   "proxy.example",
			Port:      8080,
			Username:  "proxy-user",
			Password:  "proxy-password",
			UserLevel: 4,
		},
	}

	got, err := outbound.BuildHTTPOutboundIR(input)
	if err != nil {
		t.Fatalf("BuildHTTPOutboundIR() error = %v", err)
	}
	if got.HTTP == nil {
		t.Fatal("BuildHTTPOutboundIR() returned nil HTTP arm")
	}
	if got.HTTP.Address != input.HTTP.Address ||
		got.HTTP.Port != input.HTTP.Port ||
		got.HTTP.Username != input.HTTP.Username ||
		got.HTTP.Password != input.HTTP.Password ||
		got.HTTP.UserLevel != input.HTTP.UserLevel {
		t.Fatalf("HTTP = %#v, want %#v", got.HTTP, input.HTTP)
	}
}
